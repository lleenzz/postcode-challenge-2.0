package auth

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var errCompanyNotFound = errors.New("company not found")

type Company struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Role string `json:"role"`
}

type companyContextKey struct{}

func CompanyRoutes(pool *pgxpool.Pool) http.Handler {
	repository := postgresRepository{pool: pool}
	return companyRoutes(&Sessions{repository: repository}, repository.companyForMember)
}

type companyLookup func(context.Context, int64, int64) (Company, error)

func companyRoutes(sessions authSessions, lookup companyLookup) http.Handler {
	router := chi.NewRouter()
	router.With(requireCompanyRole(sessions, lookup, "company_admin", "company_user", "company_accountant")).Get("/{companyID}", func(w http.ResponseWriter, r *http.Request) {
		company, _ := r.Context().Value(companyContextKey{}).(Company)
		respond(w, http.StatusOK, company)
	})
	return router
}

func requireCompanyRole(sessions authSessions, lookup companyLookup, roles ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", "no-store")
			user, err := sessions.Current(r.Context(), cookieValue(r, sessionCookie))
			if !sessionOK(w, err) {
				return
			}

			companyID, err := strconv.ParseInt(chi.URLParam(r, "companyID"), 10, 64)
			if err != nil || companyID < 1 {
				fail(w, http.StatusBadRequest, "invalid_company", "Invalid company ID")
				return
			}
			company, err := lookup(r.Context(), companyID, user.ID)
			if errors.Is(err, errCompanyNotFound) {
				fail(w, http.StatusNotFound, "company_not_found", "Company not found")
				return
			}
			if err != nil {
				internalError(w)
				return
			}
			for _, role := range roles {
				if company.Role == role {
					ctx := context.WithValue(r.Context(), companyContextKey{}, company)
					next.ServeHTTP(w, r.WithContext(ctx))
					return
				}
			}
			fail(w, http.StatusForbidden, "forbidden", "Access denied")
		})
	}
}

func (r postgresRepository) companyForMember(ctx context.Context, companyID, userID int64) (Company, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	var company Company
	err := r.pool.QueryRow(ctx, `
		SELECT c.id, c.name, m.role
		FROM companies c JOIN company_members m ON c.id = m.company_id
		WHERE m.company_id = $1 AND m.user_id = $2
	`, companyID, userID).Scan(&company.ID, &company.Name, &company.Role)
	if errors.Is(err, pgx.ErrNoRows) {
		return Company{}, errCompanyNotFound
	}
	if err != nil {
		return Company{}, fmt.Errorf("load company membership: %w", err)
	}
	return company, nil
}
