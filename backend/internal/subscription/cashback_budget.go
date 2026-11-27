package subscription

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"postcode-challenge/backend/internal/economy"
)

type cashbackBudget struct {
	period, subscription int64
	categories           []string
}

func activeCashbackBudget(ctx context.Context, tx pgx.Tx, user int64, now time.Time) (cashbackBudget, error) {
	var budget cashbackBudget
	err := tx.QueryRow(ctx, `
SELECT p.id, p.subscription_id, p.selected_categories
FROM tariff_budget_periods p JOIN subscriptions s ON s.id = p.subscription_id
WHERE s.user_id = $1 AND s.status IN ('active', 'trial', 'cancelled')
  AND p.starts_at <= $2 AND p.ends_at > $2
ORDER BY p.starts_at DESC, p.id DESC LIMIT 1`, user, now).Scan(&budget.period, &budget.subscription, &budget.categories)
	if errors.Is(err, pgx.ErrNoRows) {
		return budget, nil
	}
	return budget, err
}

func cashbackOperationKey(key string, unit int) string {
	return fmt.Sprintf("cashback:%x:%d", sha256.Sum256([]byte(key)), unit)
}

func cashbackServiceCode(service string) string {
	switch service {
	case "shipping", "packaging", "courier":
		return service
	case "storage":
		return "storage_extension"
	default:
		return ""
	}
}

// cashbackDiscount journals one budget operation per service unit. The caller
// rolls back the savepoint for quotes and rejected orders.
func cashbackDiscount(ctx context.Context, tx pgx.Tx, user int64, now time.Time, input cashbackInput, price int64, key string) (int64, *int64, error) {
	service := cashbackServiceCode(input.Service)
	if service == "" {
		return 0, nil, nil
	}
	budget, err := activeCashbackBudget(ctx, tx, user, now)
	if err != nil || budget.period == 0 {
		return 0, nil, err
	}
	var discount int64
	for unit := range input.Quantity {
		op, err := economy.CompleteInTx(ctx, tx, economy.Charge{
			OperationScope: economy.OperationScope{SubscriptionID: budget.subscription, PeriodID: budget.period, Key: cashbackOperationKey(key, unit)},
			Service:        service, Price: price, Categories: budget.categories,
		})
		if err != nil {
			return 0, nil, err
		}
		discount += op.Discount.Kopecks
	}
	return discount, &budget.period, nil
}

func refundCashbackBudget(ctx context.Context, tx pgx.Tx, user, order int64) error {
	var subscription, period int64
	var key string
	var quantity int
	err := tx.QueryRow(ctx, `
SELECT s.id, p.id, o.request_key, o.quantity
FROM cashback_orders o
JOIN tariff_budget_periods p ON p.id = o.budget_period_id
JOIN subscriptions s ON s.id = p.subscription_id AND s.user_id = o.user_id
WHERE o.user_id = $1 AND o.id = $2`, user, order).Scan(&subscription, &period, &key, &quantity)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	for unit := range quantity {
		if _, err := economy.RefundInTx(ctx, tx, economy.OperationScope{
			SubscriptionID: subscription, PeriodID: period, Key: cashbackOperationKey(key, unit),
		}); err != nil {
			return err
		}
	}
	return nil
}
