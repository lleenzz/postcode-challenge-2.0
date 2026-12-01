package subscription

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"postcode-challenge/backend/internal/economy"
	"postcode-challenge/backend/internal/payment"
)

const pendingCheckoutTimeout = 5 * time.Minute

// DueFailures reports failed transactions after the worker finishes scanning.
type DueFailures struct {
	Count int
	cause error
}

func (e *DueFailures) Error() string {
	return fmt.Sprintf("failed to process %d due subscriptions", e.Count)
}
func (e *DueFailures) Unwrap() error { return e.cause }

// ProcessDue uses a bounded scan and rechecks each row under the same user lock as HTTP.
func (s *Service) ProcessDue(ctx context.Context) error {
	var cursor int64
	var failures DueFailures
	for {
		scanCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		rows, err := s.Pool.Query(scanCtx, `SELECT id,user_id FROM subscriptions WHERE user_id IS NOT NULL AND id>$1 AND
			(awaiting_payment OR (status IN ('trial','active','cancelled') AND current_period_end<=$2) OR (status='paused' AND pause_until<=$2 AND NOT EXISTS (SELECT 1 FROM versioned_subscription_options WHERE subscription_id=subscriptions.id)))
			ORDER BY id LIMIT 100`, cursor, s.Now().UTC())
		if err != nil {
			cancel()
			return fmt.Errorf("scan due subscriptions: %w", err)
		}
		batch, err := pgx.CollectRows(rows, pgx.RowToStructByPos[struct{ ID, User int64 }])
		cancel()
		if err != nil {
			return fmt.Errorf("read due subscription batch: %w", err)
		}
		for _, item := range batch {
			cursor = item.ID
			_, err = s.run(ctx, item.User, func(ctx context.Context, tx pgx.Tx, now time.Time) (Result, error) {
				sub, err := lookup(ctx, tx, item.User, item.ID)
				if errors.Is(err, pgx.ErrNoRows) {
					return Result{}, nil
				}
				if err != nil || sub.ID != item.ID {
					return Result{}, err
				}
				switch {
				case sub.Pending:
					return Result{}, s.chargeDue(ctx, tx, item.User, &sub, now)
				case sub.Version == 0 && sub.Status == "paused" && sub.PauseUntil != nil && !sub.PauseUntil.After(now):
					resume(&sub, now)
					return Result{}, s.transition(ctx, tx, item.User, &sub, "active", "auto_resume", "system", now)
				case sub.End == nil || sub.End.After(now):
					return Result{}, nil
				case sub.Status == "active" && sub.Version > 0 && sub.PauseFrom != nil:
					return Result{}, s.applyScheduledPause(ctx, tx, item.User, &sub, now)
				case sub.Status == "cancelled":
					return Result{}, s.transition(ctx, tx, item.User, &sub, "expired", "end_of_access", "system", now)
				case sub.Status == "trial" || sub.Status == "active":
					return Result{}, s.chargeDue(ctx, tx, item.User, &sub, now)
				}
				return Result{}, nil
			})
			if err != nil {
				if ctx.Err() != nil {
					return ctx.Err()
				}
				if failures.Count == 0 {
					failures.cause = err
				}
				failures.Count++
			}
		}
		if len(batch) < 100 {
			if failures.Count > 0 {
				return &failures
			}
			return nil
		}
	}
}

func (s *Service) chargeDue(ctx context.Context, tx pgx.Tx, user int64, sub *subscription, now time.Time) error {
	var key, status string
	var attempt int
	var price int64
	var next *time.Time
	var created time.Time
	var retries []int32
	if err := tx.QueryRow(ctx, "SELECT retry_hours FROM subscription_policy").Scan(&retries); err != nil {
		return err
	}
	var options economy.PeriodOptions
	token := sub.Token
	if sub.Version > 0 {
		var err error
		options, token, err = versionedOptions(ctx, tx, *sub)
		if err != nil {
			return err
		}
	}
	if !sub.Pending {
		purpose := "renew"
		if sub.Status == "paused" {
			purpose = "resume"
		}
		key = fmt.Sprintf("%s:%d:%s", purpose, sub.ID, sub.End.UTC().Format(time.RFC3339Nano))
	}
	err := tx.QueryRow(ctx, `SELECT idempotency_key,status,attempts,price_minor_snapshot,next_attempt,created_at FROM payments_mock
		WHERE subscription_id=$1 AND user_id=$2 AND (idempotency_key=$3 OR ($4 AND status='pending')) FOR UPDATE`, sub.ID, user, key, sub.Pending).Scan(&key, &status, &attempt, &price, &next, &created)
	if errors.Is(err, pgx.ErrNoRows) && !sub.Pending {
		if sub.Version > 0 {
			price, err = sub.Price, nil
		} else {
			err = tx.QueryRow(ctx, `SELECT p.price_kopecks FROM plans p JOIN subscriptions s ON p.id=s.plan_id WHERE s.id=$1 AND s.user_id=$2`, sub.ID, user).Scan(&price)
		}
	}
	if err != nil {
		return err
	}
	deadline := created.Add(pendingCheckoutTimeout)
	timedOut := sub.Pending && status == "pending" && !now.Before(deadline)
	if status == "success" || !timedOut && next != nil && now.Before(*next) {
		return nil
	}
	result := payment.Result{Status: "fail", Decline: "payment_timeout"}
	if !timedOut {
		attempt++
		result = s.Gateway(attempt).Charge(ctx, price, "RUB", token, key)
	}
	next = nil
	if result.Status == "fail" && !sub.Pending && sub.Status != "paused" && attempt <= len(retries) {
		at := now.Add(time.Duration(retries[attempt-1]) * time.Hour)
		next = &at
	}
	if result.Status == "pending" {
		at := now.Add(time.Minute)
		if sub.Pending && deadline.Before(at) {
			at = deadline
		}
		next = &at
	}
	hash := sha256.Sum256([]byte(key))
	snapshot := reply(200, map[string]string{"status": result.Status, "decline_code": result.Decline})
	_, err = tx.Exec(ctx, `INSERT INTO payments_mock(subscription_id,user_id,idempotency_key,amount_kopecks,price_minor_snapshot,status,decline_code,attempts,next_attempt,created_at,request_hash,response_snapshot)
		VALUES($1,$2,$3,$4,$4,$5,nullif($6,''),$7,$8,$9,$10,$11) ON CONFLICT(user_id,idempotency_key) DO UPDATE SET status=excluded.status,
		decline_code=excluded.decline_code,attempts=excluded.attempts,next_attempt=excluded.next_attempt`, sub.ID, user, key, price, result.Status, result.Decline, attempt, next, now, hash[:], snapshot.Body)
	if err != nil {
		return err
	}
	if next != nil {
		return nil
	}
	if result.Status == "fail" {
		if sub.Pending {
			_, err = tx.Exec(ctx, "UPDATE subscriptions SET awaiting_payment=false WHERE id=$1 AND user_id=$2", sub.ID, user)
			return err
		}
		if sub.Status == "paused" {
			return nil
		}
		return s.transition(ctx, tx, user, sub, "expired", "payment_failed", "system", now)
	}
	event, actor := "renew", "system"
	if sub.Status == "paused" {
		event, actor = "resume", "user"
		sub.PauseFrom, sub.PauseUntil = nil, nil
	}
	if sub.Pending {
		sub.Status = ""
		event = "subscribe"
	}
	if _, err = tx.Exec(ctx, "UPDATE subscriptions SET price_minor_snapshot=$3 WHERE id=$1 AND user_id=$2", sub.ID, user, price); err != nil {
		return err
	}
	end := monthEnd(now)
	if sub.Version > 0 {
		options.StartsAt = now
		period, err := economy.OpenPaidPeriodInTx(ctx, tx, options)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE versioned_subscription_options SET categories=next_categories,next_categories=NULL
			WHERE subscription_id=$1 AND next_categories IS NOT NULL`, sub.ID); err != nil {
			return fmt.Errorf("apply scheduled tariff categories: %w", err)
		}
		now, end = period.StartsAt, period.EndsAt
	}
	sub.Start, sub.End = &now, &end
	return s.transition(ctx, tx, user, sub, "active", event, actor, now)
}
