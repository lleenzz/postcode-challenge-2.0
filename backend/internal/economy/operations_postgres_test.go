package economy

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestOperationsPostgres(t *testing.T) {
	dsn := os.Getenv("AUTH_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("AUTH_TEST_DATABASE_URL must point to a migrated and seeded test database")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()

	var subscription, period int64
	err = pool.QueryRow(ctx, `
INSERT INTO subscriptions (user_id, company_id, plan_id, status)
SELECT user_id, company_id, plan_id, 'expired' FROM subscriptions ORDER BY id LIMIT 1
RETURNING id`).Scan(&subscription)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		cleanup, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		if _, err := pool.Exec(cleanup, "DELETE FROM subscriptions WHERE id = $1", subscription); err != nil {
			t.Error(err)
		}
	}()
	err = pool.QueryRow(ctx, `
INSERT INTO tariff_budget_periods (subscription_id, tariff_code, tariff_version, starts_at, ends_at, base_limit_kopecks, extra_limit_kopecks)
VALUES ($1, 'start', 1, now() - interval '1 hour', now() + interval '1 hour', 1500, 4500)
RETURNING id`, subscription).Scan(&period)
	if err != nil {
		t.Fatal(err)
	}

	scope := func(key string) OperationScope { return OperationScope{subscription, period, key} }
	service := NewOperations(pool)
	charge := func(key string) Charge {
		return Charge{OperationScope: scope(key), Service: "shipping", Price: 31000, OrdinaryDiscount: 1000,
			Categories: []string{"shipping_packaging"}}
	}
	type result struct {
		op  Operation
		err error
	}
	done := make(chan result, 2)
	for _, key := range []string{"first", "second"} {
		go func() {
			op, err := service.Complete(ctx, charge(key))
			done <- result{op, err}
		}()
	}
	var total int64
	for range 2 {
		result := <-done
		if result.err != nil {
			t.Fatal(result.err)
		}
		total += result.op.Discount.Kopecks
	}
	if total != 1500 {
		t.Fatalf("concurrent debits = %d, want 1500", total)
	}

	first, err := service.Complete(ctx, charge("first"))
	if err != nil {
		t.Fatal(err)
	}
	winner := "first"
	if first.Discount.Kopecks == 0 {
		winner = "second"
	}
	conflict := charge(winner)
	conflict.Price++
	if _, err := service.Complete(ctx, conflict); !errors.Is(err, ErrOperationConflict) {
		t.Fatalf("changed replay returned %v", err)
	}
	wrong := scope(winner)
	wrong.SubscriptionID++
	if _, err := service.Refund(ctx, wrong); !errors.Is(err, ErrBudgetNotFound) {
		t.Fatalf("wrong subscription refund returned %v", err)
	}
	var refundedAt time.Time
	for range 2 {
		refund, err := service.Refund(ctx, scope(winner))
		if err != nil || refund.RefundedAt == nil || !refund.RestoredBudget {
			t.Fatalf("refund = %+v, %v", refund, err)
		}
		if !refundedAt.IsZero() && !refundedAt.Equal(*refund.RefundedAt) {
			t.Fatal("repeated refund changed timestamp")
		}
		refundedAt = *refund.RefundedAt
	}

	extra, err := service.Complete(ctx, Charge{OperationScope: scope("courier"), Service: "courier", Price: 20000,
		Categories: []string{"courier_delivery"}})
	if err != nil || extra.Discount != (Discount{"courier", Extra, 4000}) {
		t.Fatalf("extra debit = %+v, %v", extra, err)
	}
	if _, err := pool.Exec(ctx, "UPDATE tariff_budget_periods SET ends_at = now() WHERE id = $1", period); err != nil {
		t.Fatal(err)
	}
	late, err := service.Refund(ctx, scope("courier"))
	if err != nil || late.RefundedAt == nil || late.RestoredBudget {
		t.Fatalf("late refund = %+v, %v", late, err)
	}
	if _, err := service.Complete(ctx, charge("late")); !errors.Is(err, ErrBudgetClosed) {
		t.Fatalf("closed period completion returned %v", err)
	}
	var baseUsed, extraUsed int64
	err = pool.QueryRow(ctx, "SELECT base_used_kopecks, extra_used_kopecks FROM tariff_budget_periods WHERE id = $1", period).
		Scan(&baseUsed, &extraUsed)
	if err != nil || baseUsed != 0 || extraUsed != 4000 {
		t.Fatalf("budget balances used = %d, %d, %v", baseUsed, extraUsed, err)
	}
}
