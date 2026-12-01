package auth

import (
	"context"
	"net/http"
	"slices"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type customerKey struct{}

func CustomerID(ctx context.Context) int64 {
	id, _ := ctx.Value(customerKey{}).(int64)
	return id
}

func RequireCustomer(pool *pgxpool.Pool) func(http.Handler) http.Handler {
	return RequireRoles(pool, "customer")
}

func RequireRoles(pool *pgxpool.Pool, roles ...string) func(http.Handler) http.Handler {
	sessions := Sessions{repository: postgresRepository{pool: pool}}
	var limits limiter
	return func(next http.Handler) http.Handler {
		protected := (&authHandler{}).protect(next)
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", "no-store")
			user, err := sessions.Current(r.Context(), cookieValue(r, sessionCookie))
			if !sessionOK(w, err) {
				return
			}
			if !slices.Contains(roles, user.Role) {
				fail(w, 403, "forbidden", "Access denied")
				return
			}
			key := strconv.FormatInt(user.ID, 10)
			if !limits.allowCustomer(key, time.Now()) {
				fail(w, 429, "rate_limited", "Try again later")
				return
			}
			if len(roles) == 1 && roles[0] == "platform_admin" {
				ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
				defer cancel()
				action := "admin_access " + r.Method + " " + chi.RouteContext(ctx).RoutePattern()
				if _, err := pool.Exec(ctx, "INSERT INTO audit_log(actor_id,action) VALUES($1,$2)", user.ID, action); err != nil {
					internalError(w)
					return
				}
			}
			r = r.WithContext(context.WithValue(r.Context(), customerKey{}, user.ID))
			if r.Method == http.MethodGet {
				next.ServeHTTP(w, r)
				return
			}
			protected.ServeHTTP(w, r)
		})
	}
}

func (l *limiter) allowCustomer(key string, now time.Time) bool {
	return l.allowAddress(key, now, 120, time.Minute)
}

func (l *limiter) allowAddress(key string, now time.Time, max int, window time.Duration) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if now.Sub(l.start) >= window {
		l.start = now
		l.ips = make(map[string]int)
	}
	count, known := l.ips[key]
	if count >= max || (!known && len(l.ips) >= maxRateLimitKeys) {
		return false
	}
	l.ips[key]++
	return true
}

func MountAdmin(r chi.Router, pool *pgxpool.Pool) chi.Router {
	admin := chi.NewRouter()
	admin.Use(RequireRoles(pool, "platform_admin"))
	r.Mount("/admin", admin)
	return admin
}
