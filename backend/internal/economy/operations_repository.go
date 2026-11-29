package economy

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

type budgetPeriod struct {
	tariff                                     string
	version, seats                             int
	starts, ends                               time.Time
	baseLimit, extraLimit, baseUsed, extraUsed int64
}

func (p budgetPeriod) open(now time.Time) bool {
	return !now.Before(p.starts) && now.Before(p.ends)
}

func lockPeriod(ctx context.Context, tx pgx.Tx, scope OperationScope) (budgetPeriod, time.Time, error) {
	var p budgetPeriod
	var now time.Time
	err := tx.QueryRow(ctx, `
SELECT tariff_code, tariff_version, starts_at, ends_at, base_limit_kopecks, extra_limit_kopecks,
       base_used_kopecks, extra_used_kopecks, seats
FROM tariff_budget_periods WHERE id = $1 AND subscription_id = $2 FOR NO KEY UPDATE`, scope.PeriodID, scope.SubscriptionID).
		Scan(&p.tariff, &p.version, &p.starts, &p.ends, &p.baseLimit, &p.extraLimit, &p.baseUsed, &p.extraUsed, &p.seats)
	if errors.Is(err, pgx.ErrNoRows) {
		return p, now, ErrBudgetNotFound
	}
	if err != nil {
		return p, now, fmt.Errorf("lock budget period: %w", err)
	}
	if err := tx.QueryRow(ctx, "SELECT clock_timestamp()").Scan(&now); err != nil {
		return p, now, fmt.Errorf("read budget operation time: %w", err)
	}
	return p, now.UTC(), nil
}

func readOperation(ctx context.Context, tx pgx.Tx, scope OperationScope) (Operation, error) {
	var op Operation
	err := tx.QueryRow(ctx, `
SELECT service_code, price_kopecks, ordinary_discount_kopecks, COALESCE(offer_code, ''),
       COALESCE(budget, ''), premium_discount_kopecks, completed_at, refunded_at, restored_budget
FROM tariff_budget_operations WHERE period_id = $1 AND operation_key = $2`, scope.PeriodID, scope.Key).
		Scan(&op.Service, &op.Price, &op.OrdinaryDiscount, &op.Discount.OfferCode, &op.Discount.Budget,
			&op.Discount.Kopecks, &op.CompletedAt, &op.RefundedAt, &op.RestoredBudget)
	if errors.Is(err, pgx.ErrNoRows) {
		return op, ErrOperationNotFound
	}
	if err != nil {
		return op, fmt.Errorf("read budget operation: %w", err)
	}
	op.CompletedAt = op.CompletedAt.UTC()
	if op.RefundedAt != nil {
		refunded := op.RefundedAt.UTC()
		op.RefundedAt = &refunded
	}
	return op, nil
}

func insertOperation(ctx context.Context, tx pgx.Tx, scope OperationScope, p budgetPeriod, op Operation) error {
	_, err := tx.Exec(ctx, `
INSERT INTO tariff_budget_operations
    (period_id, operation_key, tariff_code, tariff_version, service_code, offer_code, budget,
     price_kopecks, ordinary_discount_kopecks, premium_discount_kopecks, completed_at)
VALUES ($1,$2,$3,$4,$5,NULLIF($6,''),NULLIF($7,''),$8,$9,$10,$11)`,
		scope.PeriodID, scope.Key, p.tariff, p.version, op.Service, op.Discount.OfferCode, op.Discount.Budget,
		op.Price, op.OrdinaryDiscount, op.Discount.Kopecks, op.CompletedAt)
	if err != nil {
		return fmt.Errorf("insert budget operation: %w", err)
	}
	return nil
}

func recordRefund(ctx context.Context, tx pgx.Tx, scope OperationScope, op Operation) error {
	_, err := tx.Exec(ctx, `
UPDATE tariff_budget_operations SET refunded_at = $3, restored_budget = $4
WHERE period_id = $1 AND operation_key = $2`, scope.PeriodID, scope.Key, op.RefundedAt, op.RestoredBudget)
	if err != nil {
		return fmt.Errorf("record budget refund: %w", err)
	}
	return nil
}

func changeUsed(ctx context.Context, tx pgx.Tx, period int64, discount Discount, direction int64) error {
	if discount.Kopecks == 0 {
		return nil
	}
	amount := direction * discount.Kopecks
	_, err := tx.Exec(ctx, `
UPDATE tariff_budget_periods
SET base_used_kopecks = base_used_kopecks + CASE WHEN $2 = 'base' THEN $3::bigint ELSE 0 END,
    extra_used_kopecks = extra_used_kopecks + CASE WHEN $2 = 'extra' THEN $3::bigint ELSE 0 END
WHERE id = $1`, period, discount.Budget, amount)
	if err != nil {
		return fmt.Errorf("update consumed budget: %w", err)
	}
	return nil
}

func eligiblePeriodOffers(ctx context.Context, tx pgx.Tx, input Charge, p budgetPeriod, offers []Offer, selected bool) ([]Offer, error) {
	if input.OrdinaryDiscount > 0 {
		return nil, nil
	}
	eligible := make([]Offer, 0, len(offers))
	for _, offer := range offers {
		if offer.Budget == Base {
			if selected {
				eligible = append(eligible, offer)
			}
			continue
		}
		var operations, used int
		err := tx.QueryRow(ctx, `
SELECT count(*) FILTER (WHERE service_code = $2), count(*) FILTER (WHERE offer_code = $3)
FROM tariff_budget_operations WHERE period_id = $1 AND refunded_at IS NULL
`, input.PeriodID, input.Service, offer.Code).Scan(&operations, &used)
		if err != nil {
			return nil, fmt.Errorf("read period promotion usage: %w", err)
		}
		if offer.Eligible(operations+1, used, max(0, p.seats-5), selected, input.WithShipment) {
			eligible = append(eligible, offer)
		}
	}
	return eligible, nil
}
