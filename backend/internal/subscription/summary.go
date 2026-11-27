package subscription

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

func (s *Service) summary(ctx context.Context, user int64) (Result, error) {
	return s.run(ctx, user, func(ctx context.Context, tx pgx.Tx, now time.Time) (Result, error) {
		sub, err := current(ctx, tx, user)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return Result{}, err
		}
		var savings, familySavings int64
		err = tx.QueryRow(ctx, `SELECT
			(SELECT coalesce(sum(u.saved_kopecks),0) FROM usage_history u JOIN bonus_activations a ON a.id=u.activation_id
			 WHERE a.subscription_id=$1 AND a.period_start=$2)::bigint +
			(SELECT coalesce(sum(saved_minor),0) FROM subscription_extra_usage
			 WHERE subscription_id=$1 AND period_start=$2 AND user_id=$3)::bigint,
			(SELECT coalesce(sum(u.saved_minor),0) FROM subscription_extra_usage u
			 JOIN subscriptions source ON source.id=u.subscription_id
			 WHERE u.user_id=$3 AND source.user_id<>$3
			   AND u.period_start=source.period_start AND u.period_start<=$4 AND source.current_period_end>$4)::bigint +
			(SELECT coalesce(sum(o.premium_discount_kopecks),0) FROM cashback_orders o
			 JOIN tariff_budget_periods p ON p.id=o.budget_period_id
			 JOIN subscriptions source ON source.id=p.subscription_id
			 WHERE o.user_id=$3 AND source.user_id<>$3 AND p.tariff_code='family'
			   AND o.refunded_at IS NULL AND p.starts_at<=$4 AND p.ends_at>$4)::bigint`,
			sub.ID, sub.Start, user, now).Scan(&savings, &familySavings)
		if err != nil {
			return Result{}, err
		}
		budget, err := activeCashbackBudget(ctx, tx, user, now)
		if err != nil {
			return Result{}, fmt.Errorf("find current tariff budget: %w", err)
		}
		if sub.ID == 0 && familySavings == 0 && budget.period == 0 {
			return reply(200, map[string]any{"subscription": nil}), nil
		}
		savings += familySavings
		var spent, premiumDiscount int64
		err = tx.QueryRow(ctx, `SELECT coalesce(sum(o.spent), 0)::bigint,
			coalesce(sum(o.premium_discount_kopecks) FILTER (WHERE source.user_id IS NULL OR source.user_id=$1), 0)::bigint
			FROM cashback_orders o LEFT JOIN tariff_budget_periods p ON p.id=o.budget_period_id
			LEFT JOIN subscriptions source ON source.id=p.subscription_id
			WHERE o.user_id=$1 AND o.paid_at >= $2 AND o.paid_at < $3 AND o.refunded_at IS NULL`,
			user, sub.Start, sub.End).Scan(&spent, &premiumDiscount)
		if err != nil {
			return Result{}, err
		}
		savings += premiumDiscount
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
		var ownSubscription map[string]any
		var baseRemaining, extraRemaining *int64
		var autoPauseEligible bool
		if sub.ID != 0 {
			ownSubscription = sub.view()
		}
		if budget.period != 0 {
			err := tx.QueryRow(ctx, `SELECT base_limit_kopecks - base_used_kopecks, extra_limit_kopecks - extra_used_kopecks
				FROM tariff_budget_periods WHERE id=$1`, budget.period).Scan(&baseRemaining, &extraRemaining)
			if err != nil {
				return Result{}, fmt.Errorf("read current tariff budget balances: %w", err)
			}
			if budget.owner == user && sub.Status == "active" && sub.PauseFrom == nil {
				autoPauseEligible, err = unusedBudgetEligible(ctx, tx, user, budget.period, now)
				if err != nil {
					return Result{}, fmt.Errorf("check unused tariff budget: %w", err)
				}
			}
		}
		return reply(200, map[string]any{
			"subscription": ownSubscription, "family_saved_minor": familySavings, "saved_minor": savings, "net_minor": savings - cost,
			"spent_points_minor": spent, "points_balance_minor": balance, "points_next_expiry": expiry,
			"period_tariff_minor": cost, "total_savings_minor": savings + spent,
			"net_savings_minor":           savings + spent - cost,
			"base_budget_remaining_minor": baseRemaining, "extra_budget_remaining_minor": extraRemaining,
			"auto_pause_eligible": autoPauseEligible, "shared_budget": budget.period != 0 && budget.owner != user,
		}), nil
	})
}
