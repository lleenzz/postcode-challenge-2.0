package subscription

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

type PlanChange struct {
	Plan     string `json:"plan_code"`
	Quote    string `json:"quote"`
	Accepted bool   `json:"terms_accepted"`
}

type planQuote struct {
	SubscriptionID int64     `json:"subscription_id"`
	From           string    `json:"from_plan_code"`
	To             string    `json:"plan_code"`
	Price          int64     `json:"price_minor"`
	Adjustment     int64     `json:"adjustment_minor"`
	DaysRemaining  int64     `json:"days_remaining"`
	Renewal        time.Time `json:"renews_at"`
	Terms          string    `json:"terms_version"`
}

func billingDays(d time.Duration) int64 {
	const day = 24 * time.Hour
	days := int64(d / day)
	if d%day != 0 {
		days++
	}
	return days
}

func prorate(difference, remaining, total int64) int64 {
	return difference/total*remaining + (difference%total)*remaining/total
}

func (s *Service) ChangePlan(ctx context.Context, user int64, key string, change PlanChange, preview bool) (Result, error) {
	data, err := json.Marshal(change)
	if err != nil {
		return Result{}, err
	}
	hash := sha256.Sum256(append([]byte("change-plan:"), data...))
	return s.run(ctx, user, func(ctx context.Context, tx pgx.Tx, now time.Time) (Result, error) {
		if !preview {
			var result Result
			var same bool
			err := tx.QueryRow(ctx, `SELECT request_hash=$3,http_status,response
				FROM subscription_requests WHERE user_id=$1 AND key=$2`, user, key, hash[:]).Scan(&same, &result.Code, &result.Body)
			if err == nil {
				if !same {
					return failure(409, "IDEMPOTENCY_KEY_REUSED", "Request differs from original"), nil
				}
				return result, nil
			}
			if !errors.Is(err, pgx.ErrNoRows) {
				return Result{}, err
			}
		}
		if !personalPlan(change.Plan) {
			return failure(400, "INVALID_REQUEST", "Unknown personal plan"), nil
		}
		sub, err := current(ctx, tx, user)
		if errors.Is(err, pgx.ErrNoRows) {
			return failure(404, "SUBSCRIPTION_NOT_FOUND", "No subscription"), nil
		}
		if err != nil {
			return Result{}, err
		}
		if sub.Version != 0 || sub.Status != "active" || sub.Pending || sub.Start == nil || sub.End == nil ||
			now.Before(*sub.Start) || !now.Before(*sub.End) || sub.Plan == change.Plan {
			return failure(409, "INVALID_TRANSITION", "Plan change requires an active paid period and a different plan"), nil
		}
		var target, price int64
		err = tx.QueryRow(ctx, `SELECT id,price_kopecks FROM plans
			WHERE code=$1 AND is_active AND audience='b2c' AND billing_period='month'`, change.Plan).Scan(&target, &price)
		if errors.Is(err, pgx.ErrNoRows) {
			return failure(409, "PLAN_UNAVAILABLE", "Plan is unavailable"), nil
		}
		if err != nil {
			return Result{}, err
		}
		days := billingDays(sub.End.Sub(now))
		adjustment := prorate(price-sub.Price, days, billingDays(sub.End.Sub(*sub.Start)))
		quote := planQuote{sub.ID, sub.Plan, change.Plan, price, adjustment, days, sub.End.UTC(), Terms}
		encoded := reply(200, quote).Body
		fingerprint := fmt.Sprintf("%x", sha256.Sum256(encoded))
		if preview {
			return reply(200, struct {
				planQuote
				Quote string `json:"quote"`
			}{quote, fingerprint}), nil
		}
		if !change.Accepted || change.Quote != fingerprint {
			return failure(409, "QUOTE_CHANGED", "Refresh and confirm the current quote"), nil
		}
		if _, err = tx.Exec(ctx, `INSERT INTO consents(user_id,purpose,version,granted_at)
			VALUES($1,'subscription_terms',$2,$3) ON CONFLICT (user_id,purpose,version) DO NOTHING`, user, Terms, now); err != nil {
			return Result{}, err
		}
		status, decline := "success", ""
		kind, amount := "charge", adjustment
		attempts := 1
		switch {
		case adjustment > 0:
			charge := s.Gateway(1).Charge(ctx, amount, "RUB", sub.Token, key)
			if charge.Status == "pending" {
				attempts++
				charge = s.Gateway(attempts).Charge(ctx, amount, "RUB", sub.Token, key)
			}
			status, decline = charge.Status, charge.Decline
			if status == "pending" {
				status, decline = "fail", "not_settled"
			}
		case adjustment < 0:
			kind, amount = "credit", -adjustment
		}
		result := failure(402, "PAYMENT_FAILED", decline)
		if status == "success" {
			_, err = tx.Exec(ctx, `UPDATE subscriptions SET plan_id=$3,price_minor_snapshot=$4
				WHERE id=$1 AND user_id=$2`, sub.ID, user, target, price)
			if err != nil {
				return Result{}, err
			}
			sub.Plan, sub.Price = change.Plan, price
			if err = reconcileExtraChoices(ctx, tx, sub, now); err != nil {
				return Result{}, fmt.Errorf("reconcile extra choices: %w", err)
			}
			if err = s.transition(ctx, tx, user, &sub, "active", "change_plan", "user", now); err != nil {
				return Result{}, err
			}
			result = reply(200, sub.view())
		}
		if adjustment != 0 {
			_, err = tx.Exec(ctx, `INSERT INTO payments_mock(subscription_id,user_id,idempotency_key,amount_kopecks,
				price_minor_snapshot,status,decline_code,request_hash,response_snapshot,created_at,kind,attempts)
				VALUES($1,$2,$3,$4,$5,$6,nullif($7,''),$8,$9,$10,$11,$12)`,
				sub.ID, user, key, amount, price, status, decline, hash[:], result.Body, now, kind, attempts)
			if err != nil {
				return Result{}, err
			}
		}
		_, err = tx.Exec(ctx, `INSERT INTO subscription_requests(user_id,key,request_hash,http_status,response)
			VALUES($1,$2,$3,$4,$5)`, user, key, hash[:], result.Code, result.Body)
		return result, err
	})
}
