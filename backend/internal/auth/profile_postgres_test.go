package auth

import (
	"crypto/rand"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestProfileDeletionPostgres(t *testing.T) {
	dsn := os.Getenv("AUTH_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("requires migrated PostgreSQL")
	}
	ctx := t.Context()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	email := strings.ToLower(rand.Text()) + "@example.com"
	input := Registration{Email: email, Password: "fixture-cabinet-password", PersonalDataConsent: true, ConsentVersion: RegistrationConsentVersion}
	if _, err := NewService(pool).Register(ctx, input); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if _, err := pool.Exec(ctx, "DELETE FROM users WHERE email=$1", email); err != nil {
			t.Error(err)
		}
	}()
	sessions := Sessions{repository: postgresRepository{pool: pool}}
	token, err := sessions.Login(ctx, email, input.Password, "")
	if err != nil {
		t.Fatal(err)
	}
	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatal(err)
	}
	config.ConnConfig.RuntimeParams["role"] = "postpremium_api"
	apiPool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		t.Fatal(err)
	}
	defer apiPool.Close()
	router := ProfileRoutes(apiPool)
	export := httptest.NewRequest(http.MethodGet, "/data", nil)
	export.AddCookie(&http.Cookie{Name: sessionCookie, Value: token})
	exported := httptest.NewRecorder()
	router.ServeHTTP(exported, export)
	if exported.Code != http.StatusOK || !strings.Contains(exported.Body.String(), email) {
		t.Fatalf("export status %d: %s", exported.Code, exported.Body)
	}
	for _, choice := range []string{`{"granted":true}`, `{"granted":false}`} {
		request := httptest.NewRequest(http.MethodPut, "/consents/feedback", strings.NewReader(choice))
		request.AddCookie(&http.Cookie{Name: sessionCookie, Value: token})
		request.AddCookie(&http.Cookie{Name: csrfCookie, Value: "test-csrf"})
		request.Header.Set("X-CSRF-Token", "test-csrf")
		response := httptest.NewRecorder()
		router.ServeHTTP(response, request)
		if response.Code != http.StatusNoContent {
			t.Fatalf("feedback consent status %d: %s", response.Code, response.Body)
		}
	}
	var revoked bool
	if err := pool.QueryRow(ctx, `SELECT c.revoked_at IS NOT NULL
		FROM consents c JOIN users u ON u.id=c.user_id
		WHERE u.email=$1 AND c.purpose='cabinet_feedback' AND c.version='v1'`, email).Scan(&revoked); err != nil || !revoked {
		t.Fatalf("feedback revocation was not retained: %v", err)
	}
	secondToken, err := sessions.Login(ctx, email, input.Password, "")
	if err != nil {
		t.Fatal(err)
	}
	change := httptest.NewRequest(http.MethodPost, "/password", strings.NewReader(`{"current_password":"fixture-cabinet-password","new_password":"fixture-cabinet-new-password"}`))
	change.AddCookie(&http.Cookie{Name: sessionCookie, Value: token})
	change.AddCookie(&http.Cookie{Name: csrfCookie, Value: "test-csrf"})
	change.Header.Set("X-CSRF-Token", "test-csrf")
	changed := httptest.NewRecorder()
	router.ServeHTTP(changed, change)
	if changed.Code != 204 {
		t.Fatalf("password change: %d %s", changed.Code, changed.Body)
	}
	for _, tc := range []struct {
		token  string
		status int
	}{{token, 200}, {secondToken, 401}} {
		request := httptest.NewRequest(http.MethodGet, "/", nil)
		request.AddCookie(&http.Cookie{Name: sessionCookie, Value: tc.token})
		response := httptest.NewRecorder()
		router.ServeHTTP(response, request)
		if response.Code != tc.status {
			t.Fatalf("profile after password change: %d, want %d", response.Code, tc.status)
		}
	}
	for _, tc := range []struct {
		csrf bool
		want int
	}{{false, 403}, {true, 204}} {
		request := httptest.NewRequest(http.MethodDelete, "/", strings.NewReader(`{"password":"fixture-cabinet-new-password","confirm":true}`))
		request.AddCookie(&http.Cookie{Name: sessionCookie, Value: token})
		if tc.csrf {
			request.AddCookie(&http.Cookie{Name: csrfCookie, Value: "test-csrf"})
			request.Header.Set("X-CSRF-Token", "test-csrf")
		}
		response := httptest.NewRecorder()
		router.ServeHTTP(response, request)
		if response.Code != tc.want {
			t.Fatalf("deletion status %d, want %d: %s", response.Code, tc.want, response.Body)
		}
	}
	if _, err := sessions.Current(ctx, token); err != ErrUnauthenticated {
		t.Fatalf("deleted session: %v", err)
	}
	if _, err := NewService(pool).Register(ctx, input); err != nil {
		t.Fatalf("register again: %v", err)
	}
}
