package auth

import (
	"context"
	"crypto/rand"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestRegisterPostgres(t *testing.T) {
	databaseURL := os.Getenv("AUTH_TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("AUTH_TEST_DATABASE_URL must point to a migrated test database")
	}

	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		t.Fatal("invalid test database configuration")
	}
	t.Cleanup(pool.Close)

	email := rand.Text() + "@example.com"
	input := Registration{
		Email: email, Password: "example пароль",
		PersonalDataConsent: true, ConsentVersion: RegistrationConsentVersion,
	}
	id, err := NewService(pool).Register(ctx, input)
	if err != nil {
		t.Fatalf("registration failed: %v", err)
	}
	t.Cleanup(func() {
		cleanup, stop := context.WithTimeout(context.Background(), 3*time.Second)
		defer stop()
		if _, err := pool.Exec(cleanup, "DELETE FROM users WHERE id = $1", id); err != nil {
			t.Errorf("remove test customer: %v", err)
		}
	})

	var role, hash, version string
	err = pool.QueryRow(ctx, `
		SELECT users.role, users.password_hash, consents.version
		FROM users JOIN consents ON consents.user_id = users.id
		WHERE users.id = $1 AND consents.purpose = 'registration_personal_data'
	`, id).Scan(&role, &hash, &version)
	if err != nil {
		t.Fatalf("read registration: %v", err)
	}
	if role != "customer" || version != RegistrationConsentVersion || !verifyPassword(input.Password, hash) {
		t.Fatal("stored registration has incorrect role, consent or password hash")
	}
	if _, err := NewService(pool).Register(ctx, input); !errors.Is(err, ErrEmailInUse) {
		t.Fatalf("duplicate registration returned %v", err)
	}
}
