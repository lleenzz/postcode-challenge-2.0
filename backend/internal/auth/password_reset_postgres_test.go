package auth

import (
	"context"
	"crypto/rand"
	"errors"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestPasswordResetPostgres(t *testing.T) {
	dsn := os.Getenv("AUTH_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("requires migrated PostgreSQL")
	}
	ctx := t.Context()
	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatal(err)
	}
	owner, err := pgxpool.NewWithConfig(ctx, config.Copy())
	if err != nil {
		t.Fatal(err)
	}
	defer owner.Close()
	config.ConnConfig.RuntimeParams["role"] = "postpremium_api"
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	sessions := &Sessions{repository: postgresRepository{pool: pool}}
	const oldPassword = "password-reset-old-fixture"
	const newPassword = "password-reset-new-fixture"

	register := func(t *testing.T) (string, int64) {
		t.Helper()
		email := strings.ToLower(rand.Text()) + "@example.com"
		id, err := NewService(pool).Register(t.Context(), Registration{
			Email: email, Password: oldPassword,
			PersonalDataConsent: true, ConsentVersion: RegistrationConsentVersion,
		})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if _, err := owner.Exec(ctx, "DELETE FROM users WHERE id=$1", id); err != nil {
				t.Error(err)
			}
		})
		return email, id
	}
	type mail struct{ address, code string }
	outbox := make(chan mail, 2)
	reset := &PasswordReset{
		repository: postgresRepository{pool: pool},
		secret:     []byte("password-reset-fixture-test-key-only"),
		queue:      make(chan string, 4),
		send: func(_ context.Context, email, code string) error {
			outbox <- mail{email, code}
			return nil
		},
	}

	t.Run("dispatch and change password", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
		defer cancel()
		workerFailed, workerDone := make(chan struct{}, 1), make(chan struct{})
		go func() {
			defer close(workerDone)
			reset.Run(ctx, func() { workerFailed <- struct{}{} })
		}()
		defer func() { cancel(); <-workerDone }()
		email, id := register(t)
		var tokens []string
		for range 2 {
			token, err := sessions.Login(ctx, email, oldPassword, "")
			if err != nil {
				t.Fatal(err)
			}
			tokens = append(tokens, token)
		}

		router := Routes(pool, reset)
		path := "/password-reset/request"
		unknown := resetRequest(t, router, path, map[string]string{"email": "unknown-" + email}, true)
		known := resetRequest(t, router, path, map[string]string{"email": email}, true)
		if known.Code != http.StatusAccepted || unknown.Code != known.Code || unknown.Body.String() != known.Body.String() {
			t.Fatal("request response exposed account existence")
		}
		var code string
		select {
		case delivered := <-outbox:
			if delivered.address != email || !validResetCode(delivered.code) {
				t.Fatal("unexpected mail delivery")
			}
			code = delivered.code
		case <-workerFailed:
			t.Fatal("reset worker failed")
		case <-ctx.Done():
			t.Fatal("reset email was not sent")
		}
		if issued, err := reset.repository.issueResetCode(ctx, email, reset.codeDigest(email, "123456")); issued || err != nil {
			t.Fatalf("resend during cooldown: issued=%v, err=%v", issued, err)
		}
		wrong := "999999"
		if wrong == code {
			wrong = "000000"
		}
		path = "/password-reset/confirm"
		payload := map[string]string{"email": email, "code": wrong, "password": newPassword}
		if response := resetRequest(t, router, path, payload, true); response.Code != http.StatusBadRequest {
			t.Fatalf("incorrect code status %d", response.Code)
		}
		payload["code"] = code
		if response := resetRequest(t, router, path, payload, true); response.Code != http.StatusNoContent {
			t.Fatalf("valid code status %d: %s", response.Code, response.Body)
		}
		if response := resetRequest(t, router, path, payload, true); response.Code != http.StatusBadRequest {
			t.Fatalf("reused code status %d", response.Code)
		}
		for _, token := range tokens {
			if _, err := sessions.Current(ctx, token); !errors.Is(err, ErrUnauthenticated) {
				t.Fatalf("revoked session returned %v", err)
			}
		}
		if _, err := sessions.Login(ctx, email, oldPassword, ""); !errors.Is(err, ErrUnauthenticated) {
			t.Fatalf("old password returned %v", err)
		}
		if _, err := sessions.Login(ctx, email, newPassword, ""); err != nil {
			t.Fatalf("new password login failed: %v", err)
		}
		var audited bool
		if err := owner.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM audit_log WHERE actor_id=$1 AND action='password_reset')", id).Scan(&audited); err != nil || !audited {
			t.Fatalf("reset audit entry: %v, %v", audited, err)
		}
	})

	for _, test := range []struct {
		name   string
		update string
	}{
		{"expired", "UPDATE password_reset_codes SET issued_at=now()-interval '11 minutes', expires_at=now()-interval '1 minute' WHERE user_id=$1"},
		{"password changed", "UPDATE users SET password_hash=password_hash || 'test' WHERE id=$1"},
	} {
		t.Run(test.name, func(t *testing.T) {
			email, id := register(t)
			ctx := t.Context()
			const code = "000123"
			if issued, err := reset.repository.issueResetCode(ctx, email, reset.codeDigest(email, code)); !issued || err != nil {
				t.Fatalf("issue code: %v, %v", issued, err)
			}
			if _, err := owner.Exec(ctx, test.update, id); err != nil {
				t.Fatal(err)
			}
			if err := reset.confirm(ctx, email, code, newPassword); !errors.Is(err, errInvalidResetCode) {
				t.Fatalf("expected invalid code, got %v", err)
			}
		})
	}

	t.Run("attempt limit", func(t *testing.T) {
		email, _ := register(t)
		ctx := t.Context()
		const code = "000123"
		if issued, err := reset.repository.issueResetCode(ctx, email, reset.codeDigest(email, code)); !issued || err != nil {
			t.Fatalf("issue code: %v, %v", issued, err)
		}
		for range 5 {
			if err := reset.confirm(ctx, email, "000124", newPassword); !errors.Is(err, errInvalidResetCode) {
				t.Fatalf("incorrect code returned %v", err)
			}
		}
		if err := reset.confirm(ctx, email, code, newPassword); !errors.Is(err, errInvalidResetCode) {
			t.Fatalf("locked code returned %v", err)
		}
	})

	t.Run("concurrent confirmations", func(t *testing.T) {
		email, _ := register(t)
		ctx := t.Context()
		const code = "000123"
		if issued, err := reset.repository.issueResetCode(ctx, email, reset.codeDigest(email, code)); !issued || err != nil {
			t.Fatalf("issue code: %v, %v", issued, err)
		}
		results := make(chan error, 2)
		for range 2 {
			go func() { results <- reset.confirm(ctx, email, code, newPassword) }()
		}
		succeeded := 0
		for range 2 {
			if err := <-results; err == nil {
				succeeded++
			} else if !errors.Is(err, errInvalidResetCode) {
				t.Fatal(err)
			}
		}
		if succeeded != 1 {
			t.Fatalf("successful confirmations: %d, want 1", succeeded)
		}
	})
}
