package subscription

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"postcode-challenge/backend/internal/economy"
)

func unusedBudgetEligible(ctx context.Context, tx pgx.Tx, user, period int64, now time.Time) (bool, error) {
	var eligible bool
	err := tx.QueryRow(ctx, `SELECT $3::timestamptz >= starts_at + interval '24 days'
		AND $3 < ends_at AND base_used_kopecks + extra_used_kopecks < base_limit_kopecks + extra_limit_kopecks
		AND NOT EXISTS (SELECT 1 FROM cashback_orders WHERE user_id=$1 AND paid_at>=p.starts_at AND paid_at<p.ends_at AND total>spent)
		AND NOT EXISTS (SELECT 1 FROM tariff_budget_operations WHERE period_id=p.id AND price_kopecks>ordinary_discount_kopecks+premium_discount_kopecks)
		AND NOT EXISTS (SELECT 1 FROM tariff_storage_vouchers WHERE period_id=p.id)
		FROM tariff_budget_periods p WHERE id=$2`, user, period, now).Scan(&eligible)
	return eligible, err
}

func (s *Service) exchangeUnusedBudget(ctx context.Context, user int64) (Result, error) {
	return s.run(ctx, user, func(ctx context.Context, tx pgx.Tx, now time.Time) (Result, error) {
		sub, err := current(ctx, tx, user)
		if errors.Is(err, pgx.ErrNoRows) || err == nil && (sub.Version == 0 || sub.Status != "active" || sub.PauseFrom != nil) {
			return failure(409, "EXCHANGE_UNAVAILABLE", "No eligible paid tariff period"), nil
		}
		if err != nil {
			return Result{}, err
		}
		var period, remaining int64
		err = tx.QueryRow(ctx, `SELECT id, base_limit_kopecks-base_used_kopecks+extra_limit_kopecks-extra_used_kopecks
			FROM tariff_budget_periods WHERE subscription_id=$1 AND starts_at <= $2 AND ends_at>$2 FOR NO KEY UPDATE`,
			sub.ID, now).Scan(&period, &remaining)
		if errors.Is(err, pgx.ErrNoRows) {
			return failure(409, "EXCHANGE_UNAVAILABLE", "No eligible paid tariff period"), nil
		}
		if err != nil {
			return Result{}, err
		}
		eligible, err := unusedBudgetEligible(ctx, tx, user, period, now)
		if err != nil {
			return Result{}, err
		}
		if !eligible {
			return failure(409, "EXCHANGE_UNAVAILABLE", "No eligible paid tariff period"), nil
		}
		var storagePrice int64
		for _, item := range cashbackCatalog {
			if item.Code == "storage" {
				storagePrice = item.Price
			}
		}
		amount, expiry := min(remaining, storagePrice), now.Add(economy.PaidPeriodDuration)
		if _, err := tx.Exec(ctx, `INSERT INTO tariff_storage_vouchers(period_id,user_id,amount_kopecks,expires_at)
			VALUES($1,$2,$3,$4)`, period, user, amount, expiry); err != nil {
			return Result{}, fmt.Errorf("issue storage voucher: %w", err)
		}
		if _, err := tx.Exec(ctx, `UPDATE tariff_budget_periods SET base_used_kopecks=base_limit_kopecks,
			extra_used_kopecks=extra_limit_kopecks WHERE id=$1`, period); err != nil {
			return Result{}, fmt.Errorf("convert tariff balances: %w", err)
		}
		return reply(200, map[string]any{"amount_minor": amount, "expires_at": expiry}), nil
	})
}
