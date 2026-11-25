package subscription

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

func (s *Service) summary(ctx context.Context, user int64) (Result, error) {
	return s.run(ctx, user, func(ctx context.Context, tx pgx.Tx, _ time.Time) (Result, error) {
		sub, err := current(ctx, tx, user)
		if errors.Is(err, pgx.ErrNoRows) {
			return reply(200, map[string]any{"subscription": nil}), nil
		}
		if err != nil {
			return Result{}, err
		}
		var savings int64
		err = tx.QueryRow(ctx, `SELECT coalesce(sum(u.saved_kopecks), 0)::bigint
			FROM usage_history u JOIN bonus_activations a ON a.id=u.activation_id
			WHERE a.subscription_id=$1 AND a.period_start=$2`, sub.ID, sub.Start).Scan(&savings)
		if err != nil {
			return Result{}, err
		}
		cost := sub.Price
		if sub.Status == "trial" || sub.Pending {
			cost = 0
		}
		return reply(200, map[string]any{
			"subscription": sub.view(), "saved_minor": savings, "net_minor": savings - cost,
		}), nil
	})
}
