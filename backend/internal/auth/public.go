package auth

import (
	"net"
	"net/http"
	"time"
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
