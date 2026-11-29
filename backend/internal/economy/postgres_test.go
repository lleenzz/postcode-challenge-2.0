package economy

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func TestOfferRulesPostgres(t *testing.T) {
	dsn := os.Getenv("AUTH_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("AUTH_TEST_DATABASE_URL must point to a migrated test database")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close(ctx) }()

	var rate, margin, incremental int64
	var assumption bool
	err = conn.QueryRow(ctx, `
SELECT r.rate_bps, e.margin_kopecks, e.incremental_bps, r.is_assumption AND e.is_assumption
FROM tariff_offer_rules AS r
JOIN tariff_versions AS t ON (t.code, t.version) = (r.tariff_code, r.tariff_version)
JOIN tariff_service_economics AS e ON (e.service_code, e.audience) = (r.service_code, t.audience)
WHERE r.tariff_code = 'business' AND r.tariff_version = 1 AND r.code = 'courier'`).Scan(
		&rate, &margin, &incremental, &assumption)
	if err != nil {
		t.Fatal(err)
	}
	if rate != 1500 || margin != 8000 || incremental != 7500 || !assumption {
		t.Fatalf("unexpected business courier rule: %d %d %d %v", rate, margin, incremental, assumption)
	}

	tests := []struct{ name, query, sqlState string }{
		{"both fixed and rate", `UPDATE tariff_offer_rules SET fixed_kopecks = 1 WHERE tariff_code = 'business' AND code = 'courier'`, "23514"},
		{"invalid coefficient", `UPDATE tariff_service_economics SET incremental_bps = 10001 WHERE service_code = 'courier'`, "23514"},
		{"missing tariff version", `UPDATE tariff_offer_rules SET tariff_version = 2147483647 WHERE tariff_code = 'business' AND tariff_version = 1 AND code = 'courier'`, "23503"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tx, err := conn.Begin(ctx)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = tx.Rollback(ctx) }()
			_, err = tx.Exec(ctx, tt.query)
			var pgErr *pgconn.PgError
			if !errors.As(err, &pgErr) || pgErr.Code != tt.sqlState {
				t.Fatalf("expected PostgreSQL error %s, got %v", tt.sqlState, err)
			}
		})
	}
}

func TestBudgetPeriodsPostgres(t *testing.T) {
	dsn := os.Getenv("AUTH_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("AUTH_TEST_DATABASE_URL must point to a migrated and seeded test database")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close(ctx) }()
	tx, err := conn.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var period int64
	err = tx.QueryRow(ctx, `
INSERT INTO tariff_budget_periods (subscription_id, tariff_code, tariff_version, starts_at, ends_at, base_limit_kopecks, extra_limit_kopecks)
SELECT id, 'start', 1, now(), now() + interval '30 days', 1500, 4500 FROM subscriptions ORDER BY id LIMIT 1
RETURNING id`).Scan(&period)
	if err != nil {
		t.Fatal(err)
	}
	const operation = `
INSERT INTO tariff_budget_operations (
    period_id, operation_key, tariff_code, tariff_version, service_code, offer_code, budget,
    price_kopecks, ordinary_discount_kopecks, premium_discount_kopecks, completed_at
) VALUES ($1, $2, $3, 1, 'shipping', 'shipping', 'base', 1000, 900, $4, now())`
	if _, err := tx.Exec(ctx, operation, period, "accepted", "start", 100); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name, query, sqlState string
		args                  []any
	}{
		{"base limit", "UPDATE tariff_budget_periods SET base_used_kopecks = 1501 WHERE id = $1", "23514", []any{period}},
		{"extra limit", "UPDATE tariff_budget_periods SET extra_used_kopecks = 4501 WHERE id = $1", "23514", []any{period}},
		{"duplicate operation", operation, "23505", []any{period, "accepted", "start", 100}},
		{"wrong tariff", operation, "23503", []any{period, "wrong-tariff", "premium", 100}},
		{"discount exceeds net price", operation, "23514", []any{period, "over-price", "start", 101}},
		{"restoration without refund", "UPDATE tariff_budget_operations SET restored_budget = true WHERE period_id = $1", "23514", []any{period}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			savepoint, err := tx.Begin(ctx)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = savepoint.Rollback(ctx) }()
			_, err = savepoint.Exec(ctx, tt.query, tt.args...)
			var pgErr *pgconn.PgError
			if !errors.As(err, &pgErr) || pgErr.Code != tt.sqlState {
				t.Fatalf("expected PostgreSQL error %s, got %v", tt.sqlState, err)
			}
		})
	}
}

func TestOpenPaidPeriodPostgres(t *testing.T) {
	dsn := os.Getenv("AUTH_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("AUTH_TEST_DATABASE_URL must point to a migrated and seeded test database")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close(ctx) }()
	tx, err := conn.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	input := PeriodOptions{
		TariffCode: "family", TariffVersion: 1, Seats: 7, ConfirmedPrice: 24700,
		StartsAt:   time.Date(2028, time.January, 31, 10, 0, 0, 123, time.UTC),
		Categories: []string{"shipping_packaging", "courier_delivery"},
	}
	err = tx.QueryRow(ctx, "SELECT id FROM subscriptions WHERE user_id IS NOT NULL ORDER BY id LIMIT 1").Scan(&input.SubscriptionID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, "SET LOCAL ROLE postpremium_api"); err != nil {
		t.Fatal(err)
	}
	for _, invalid := range []PeriodOptions{
		{SubscriptionID: input.SubscriptionID, TariffCode: "family", TariffVersion: 1, StartsAt: input.StartsAt, Seats: 7, ConfirmedPrice: 16900, Categories: input.Categories},
		{SubscriptionID: input.SubscriptionID, TariffCode: "family", TariffVersion: 1, StartsAt: input.StartsAt, Seats: 7, ConfirmedPrice: 24700, Categories: []string{"unknown"}},
		{SubscriptionID: input.SubscriptionID, TariffCode: "family", TariffVersion: 1, StartsAt: input.StartsAt, Seats: 7, ConfirmedPrice: 24700, Categories: []string{"courier_delivery", "courier_delivery"}},
	} {
		if _, err = OpenPaidPeriodInTx(ctx, tx, invalid); !errors.Is(err, ErrInvalidPeriod) {
			t.Fatalf("invalid period accepted or unexpected error: %v", err)
		}
	}
	period, err := OpenPaidPeriodInTx(ctx, tx, input)
	if err != nil {
		t.Fatal(err)
	}
	if period.ID == 0 || period.SeatQuote != (SeatQuote{24700, 13300, 35700}) ||
		period.EndsAt.Format(time.DateOnly) != "2028-03-01" {
		t.Fatalf("period = %+v", period)
	}
	input.Categories[0], input.Categories[1] = input.Categories[1], input.Categories[0]
	replay, err := OpenPaidPeriodInTx(ctx, tx, input)
	if err != nil || replay.ID != period.ID {
		t.Fatalf("replay = %+v, %v", replay, err)
	}
	input.StartsAt = period.EndsAt.Add(-time.Second)
	if _, err = OpenPaidPeriodInTx(ctx, tx, input); !errors.Is(err, ErrPeriodConflict) {
		t.Fatalf("overlap returned %v", err)
	}
	input.StartsAt = period.EndsAt
	if _, err = OpenPaidPeriodInTx(ctx, tx, input); err != nil {
		t.Fatalf("adjacent period failed: %v", err)
	}
}
