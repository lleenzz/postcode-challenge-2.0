package auth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestCompanyAccessPostgres(t *testing.T) {
	databaseURL := os.Getenv("AUTH_TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("AUTH_TEST_DATABASE_URL must point to a seeded test database")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		t.Fatal("invalid test database configuration")
	}
	t.Cleanup(pool.Close)
	var ownID, otherID int64
	if err := pool.QueryRow(ctx, "SELECT id FROM companies WHERE demo_code = 'postpremium-demo'").Scan(&ownID); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, "INSERT INTO companies (name) VALUES ('Other demo company') RETURNING id").Scan(&otherID); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cleanup, stop := context.WithTimeout(context.Background(), 3*time.Second)
		defer stop()
		if _, err := pool.Exec(cleanup, "DELETE FROM companies WHERE id = $1", otherID); err != nil {
			t.Error(err)
		}
	})

	sessions := Sessions{repository: postgresRepository{pool: pool}}
	password := os.Getenv("DEMO_PASSWORD")
	adminRoute := chi.NewRouter()
	adminRoute.With(requireCompanyRole(&sessions, sessions.repository.companyForMember, "company_admin")).
		Get("/{companyID}", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })
	for _, tc := range []struct {
		email string
		id    int64
		want  int
	}{
		{"", ownID, http.StatusUnauthorized},
		{"manager@example.invalid", ownID, http.StatusOK},
		{"employee@example.invalid", ownID, http.StatusOK},
		{"customer@example.invalid", ownID, http.StatusNotFound},
		{"manager@example.invalid", otherID, http.StatusNotFound},
		{"employee@example.invalid", otherID, http.StatusNotFound},
		{"employee@example.invalid", 0, http.StatusBadRequest},
	} {
		request := httptest.NewRequest(http.MethodGet, "/"+strconv.FormatInt(tc.id, 10), nil).WithContext(ctx)
		if tc.email != "" {
			token, err := sessions.Login(ctx, tc.email, password, "")
			if err != nil {
				t.Fatal(err)
			}
			request.AddCookie(&http.Cookie{Name: sessionCookie, Value: token})
			t.Cleanup(func() {
				cleanup, stop := context.WithTimeout(context.Background(), 3*time.Second)
				defer stop()
				digest := tokenDigest(token)
				if _, err := pool.Exec(cleanup, "DELETE FROM sessions WHERE token_hash = $1", digest[:]); err != nil {
					t.Error(err)
				}
			})
		}
		response := httptest.NewRecorder()
		CompanyRoutes(pool).ServeHTTP(response, request)
		if response.Code != tc.want {
			t.Errorf("email %q, path %q returned %d, want %d", tc.email, request.URL.Path, response.Code, tc.want)
		}
		if tc.want == http.StatusOK {
			want := http.StatusForbidden
			if tc.email == "manager@example.invalid" {
				want = http.StatusNoContent
			}
			adminResponse := httptest.NewRecorder()
			adminRoute.ServeHTTP(adminResponse, request)
			if adminResponse.Code != want {
				t.Errorf("admin-only route returned %d for %s, want %d", adminResponse.Code, tc.email, want)
			}
		}

	}
}
