package auth

import (
	"net"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
)

func ProtectMutation(next http.Handler) http.Handler {
	return (&authHandler{}).protect(next)
}

func LimitPublic(max int, window time.Duration) func(http.Handler) http.Handler {
	var limits limiter
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", "no-store")
			if !limits.allowAddress(clientIP(r), time.Now(), max, window) {
				fail(w, http.StatusTooManyRequests, "rate_limited", "Try again later")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func clientIP(r *http.Request) string {
	// Caddy replaces X-Forwarded-For. The backend port is private.
	if ip := net.ParseIP(r.Header.Get("X-Forwarded-For")); ip != nil {
		return ip.String()
	}
	addr, _, _ := net.SplitHostPort(r.RemoteAddr)
	return addr
}

// NewKeyQuota shares a quota across all endpoints accepting the same verified key.
func NewKeyQuota(max int, window time.Duration) func([32]byte) bool {
	var limits limiter
	return func(digest [32]byte) bool {
		return limits.allowAddress(string(digest[:]), time.Now(), max, window)
	}
}

func SetAPIRouteErrors(r chi.Router) {
	r.NotFound(func(w http.ResponseWriter, _ *http.Request) {
		fail(w, http.StatusNotFound, "not_found", "API route not found")
	})
	r.MethodNotAllowed(func(w http.ResponseWriter, _ *http.Request) {
		fail(w, http.StatusMethodNotAllowed, "method_not_allowed", "Method not allowed")
	})
}
