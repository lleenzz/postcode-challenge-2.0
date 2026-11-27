package subscription

import (
	"context"
	"crypto/sha256"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

func (s *Service) applyScheduledPause(ctx context.Context, tx pgx.Tx, user int64, sub *subscription, now time.Time) error {
	sub.PauseFrom, sub.PauseUntil = nil, nil
	return s.transition(ctx, tx, user, sub, "paused", "pause_effective", "system", now)
}

func (s *Service) versionedAction(ctx context.Context, tx pgx.Tx, user int64, sub *subscription, action, key string, now time.Time) (Result, error) {
	resumeHash := sha256.Sum256([]byte("versioned-resume"))
	if action == "resume" && validKey.MatchString(key) {
		var stored Result
		var same bool
		err := tx.QueryRow(ctx, `SELECT request_hash=$3,http_status,response FROM subscription_requests
WHERE user_id=$1 AND key=$2`, user, key, resumeHash[:]).Scan(&same, &stored.Code, &stored.Body)
		if err == nil {
			if !same {
				return failure(409, "IDEMPOTENCY_KEY_REUSED", "Request differs from original"), nil
			}
			return stored, nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return Result{}, err
		}
	}
	paidAccess := sub.End != nil && now.Before(*sub.End)
	if sub.Status == "active" && sub.PauseFrom != nil && !paidAccess {
		if action == "get" {
			sub.Status, sub.PauseFrom = "paused", nil
			return reply(200, sub.view()), nil
		}
		if err := s.applyScheduledPause(ctx, tx, user, sub, now); err != nil {
			return Result{}, err
		}
	}

	switch {
	case action == "get", action == "cancel" && sub.Status == "cancelled":
		return reply(200, sub.view()), nil
	case action == "pause" && sub.Status == "active" && paidAccess:
		if sub.PauseFrom == nil {
			// While active, pause_from marks a pause at the paid period boundary.
			sub.PauseFrom = sub.End
			if err := s.transition(ctx, tx, user, sub, "active", "pause_scheduled", "user", now); err != nil {
				return Result{}, err
			}
		}
	case action == "resume" && (sub.Status == "paused" || sub.Status == "active" && sub.PauseFrom != nil):
		if !paidAccess {
			if !validKey.MatchString(key) {
				return failure(400, "INVALID_IDEMPOTENCY_KEY", "Send a valid Idempotency-Key"), nil
			}
			if err := s.chargeDue(ctx, tx, user, sub, now); err != nil {
				return Result{}, err
			}
			if sub.Status != "active" {
				return failure(402, "PAYMENT_REQUIRED", "The test payment has not succeeded. Try again to check the result."), nil
			}
			result := reply(200, sub.view())
			_, err := tx.Exec(ctx, `INSERT INTO subscription_requests(user_id,key,request_hash,http_status,response)
VALUES($1,$2,$3,$4,$5)`, user, key, resumeHash[:], result.Code, result.Body)
			return result, err
		} else {
			sub.PauseFrom, sub.PauseUntil = nil, nil
			if err := s.transition(ctx, tx, user, sub, "active", "resume", "user", now); err != nil {
				return Result{}, err
			}
		}
	case action == "cancel" && (sub.Status == "active" || sub.Status == "paused"):
		sub.PauseFrom, sub.PauseUntil = nil, nil
		if err := s.transition(ctx, tx, user, sub, "cancelled", "cancel", "user", now); err != nil {
			return Result{}, err
		}
	default:
		return failure(409, "INVALID_TRANSITION", "Action unavailable in current state"), nil
	}
	return reply(200, sub.view()), nil
}
