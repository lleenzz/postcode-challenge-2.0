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
		{"missing tariff version", `UPDATE tariff_offer_rules SET tariff_version = 2147483647 WHERE tariff_code = 'business' AND code = 'courier'`, "23503"},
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
