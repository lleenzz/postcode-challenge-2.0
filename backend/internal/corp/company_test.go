package corp

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestRegistrationDetails(t *testing.T) {
	for _, tc := range []struct {
		name string
		inn  string
		kpp  string
		ok   bool
	}{
		{"legal entity", "7707083893", "773601001", true},
		{"invalid checksum", "7707083894", "773601001", false},
		{"entrepreneur", "500100732259", "", true},
		{"entrepreneur checksum", "500100732258", "", false},
		{"entrepreneur with KPP", "500100732259", "773601001", false},
		{"invalid region", "0000000000", "773601001", false},
		{"short KPP", "7707083893", "77360100", false},
		{"invalid KPP reason", "7707083893", "773600001", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			input := registration{Name: " Компания ", INN: tc.inn, KPP: tc.kpp}
			if (input.validate() == nil) != tc.ok {
				t.Fatal("unexpected validation result")
			}
			if input.Name != "Компания" {
				t.Fatal("expected surrounding whitespace to be removed")
			}
		})
	}
}

func TestCompanyRegistrationPostgres(t *testing.T) {
	dsn := os.Getenv("AUTH_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("AUTH_TEST_DATABASE_URL must point to a migrated test database")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	addUser := func() int64 {
		t.Helper()
		var id int64
		err := pool.QueryRow(ctx, `INSERT INTO users(email,password_hash)
			VALUES (gen_random_uuid()::text || '@example.test','$argon2id$fixture') RETURNING id`).Scan(&id)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			cleanup, stop := context.WithTimeout(context.Background(), 3*time.Second)
			defer stop()
			// Cleanup runs before the test's database pool is closed.
			_, _ = pool.Exec(cleanup, "DELETE FROM users WHERE id=$1", id)
		})
		return id
	}
	founder, outsider := addUser(), addUser()
	repo := repository{pool: pool}
	plan, err := repo.businessPlan(ctx)
	if err != nil || plan.Price < 1 || plan.Included < 1 || len(plan.Limits) == 0 {
		t.Fatalf("business plan: %v, %v", plan, err)
	}
	input := registration{Name: "Test corporate customer", INN: "500100732259"}
	company, err := repo.create(ctx, founder, input)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _, _ = pool.Exec(ctx, "DELETE FROM companies WHERE id=$1", company.ID) }()
	if _, err := repo.create(ctx, outsider, input); !errors.Is(err, errCompanyExists) {
		t.Fatalf("duplicate registration: %v", err)
	}
	owned, err := repo.list(ctx, founder, 0)
	if err != nil || len(owned) != 1 || owned[0] != company || company.Role != "company_admin" {
		t.Fatalf("founder memberships: %v, %v", owned, err)
	}
	foreign, err := repo.list(ctx, outsider, 0)
	if err != nil || len(foreign) != 0 {
		t.Fatalf("outsider memberships: %v, %v", foreign, err)
	}
}
