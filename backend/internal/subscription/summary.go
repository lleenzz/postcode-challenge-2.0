package subscription

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

func (s *Service) summary(ctx context.Context, user int64) (Result, error) {
	return s.run(ctx, user, func(ctx context.Context, tx pgx.Tx, now time.Time) (Result, error) {
		sub, err := current(ctx, tx, user)
		if errors.Is(err, pgx.ErrNoRows) {
			return reply(200, map[string]any{"subscription": nil}), nil
		}
		if err != nil {
			return Result{}, err
		}
		var savings int64
		err = tx.QueryRow(ctx, `SELECT
			(SELECT coalesce(sum(u.saved_kopecks),0) FROM usage_history u JOIN bonus_activations a ON a.id=u.activation_id
			 WHERE a.subscription_id=$1 AND a.period_start=$2)::bigint +
			(SELECT coalesce(sum(saved_minor),0) FROM subscription_extra_usage
			 WHERE subscription_id=$1 AND period_start=$2 AND user_id=$3)::bigint`, sub.ID, sub.Start, user).Scan(&savings)
		if err != nil {
			return Result{}, err
		}
		var spent int64
		err = tx.QueryRow(ctx, `SELECT coalesce(sum(spent), 0)::bigint FROM cashback_orders
			WHERE user_id=$1 AND paid_at >= $2 AND paid_at < $3 AND refunded_at IS NULL`,
			user, sub.Start, sub.End).Scan(&spent)
		if err != nil {
			return Result{}, err
		}
		_, balance, _, expiry, err := cashbackLots(ctx, tx, user, now)
		if err != nil {
			return Result{}, err
		}
		cost := sub.Price
		if sub.Status == "trial" || sub.Pending || sub.Start == nil {
			cost = 0
		} else if sub.Status == "cancelled" || sub.Status == "expired" {
			var paid bool
			err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM payments_mock
				WHERE user_id=$1 AND subscription_id=$2 AND status='success' AND kind='charge')`,
				user, sub.ID).Scan(&paid)
			if err != nil {
				return Result{}, err
			}
			if !paid {
				cost = 0
			}
		}
		return reply(200, map[string]any{
			"subscription": sub.view(), "saved_minor": savings, "net_minor": savings - cost,
			"spent_points_minor": spent, "points_balance_minor": balance, "points_next_expiry": expiry,
			"period_tariff_minor": cost, "total_savings_minor": savings + spent,
			"net_savings_minor": savings + spent - cost,
		}), nil
	})
}
