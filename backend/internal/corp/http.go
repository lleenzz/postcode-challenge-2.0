package corp

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"postcode-challenge/backend/internal/auth"
)

func Routes(pool *pgxpool.Pool) http.Handler {
	router := chi.NewRouter()
	repo := repository{pool: pool}
	partnerRoutes(router, repo)
	router.Group(func(router chi.Router) {
		router.Use(auth.RequireCustomer(pool))
		staffRoutes(router, repo)
		router.Get("/plan", func(w http.ResponseWriter, r *http.Request) {
			ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
			defer cancel()
			plan, err := repo.businessPlan(ctx)
			if err != nil {
				fail(w, 500, "internal_error", "Internal server error")
				return
			}
			respond(w, 200, plan)
		})
		router.Get("/companies", func(w http.ResponseWriter, r *http.Request) {
			var after int64
			if value := r.URL.Query().Get("after"); value != "" {
				var err error
				after, err = strconv.ParseInt(value, 10, 64)
				if err != nil || after < 0 {
					fail(w, 400, "invalid_cursor", "Invalid cursor")
					return
				}
			}
			ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
			defer cancel()
			companies, err := repo.list(ctx, auth.CustomerID(ctx), after)
			if err != nil {
				fail(w, 500, "internal_error", "Internal server error")
				return
			}
			respond(w, 200, companies)
		})
		router.Post("/companies", func(w http.ResponseWriter, r *http.Request) {
			var input registration
			decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
			decoder.DisallowUnknownFields()
			if decoder.Decode(&input) != nil || decoder.Decode(new(any)) != io.EOF || input.validate() != nil {
				fail(w, 400, "invalid_details", "Invalid company details")
				return
			}
			ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
			defer cancel()
			company, err := repo.create(ctx, auth.CustomerID(ctx), input)
			switch {
			case errors.Is(err, errCompanyExists):
				fail(w, 409, "company_exists", "Company already registered")
			case err != nil:
				fail(w, 500, "internal_error", "Internal server error")
			default:
				respond(w, 201, company)
			}
		})
	})
	return router
}

func respond(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func fail(w http.ResponseWriter, status int, code, message string) {
	respond(w, status, map[string]any{"error": map[string]string{"code": code, "message": message}})
}
