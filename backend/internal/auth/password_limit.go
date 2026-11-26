package auth

import "net/http"

// Each Argon2id operation uses 19 MiB. Share the budget across auth and profile routes.
var passwordSlots = make(chan struct{}, 4)

func limitPasswordWork(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case passwordSlots <- struct{}{}:
			defer func() { <-passwordSlots }()
			next.ServeHTTP(w, r)
		default:
			w.Header().Set("Retry-After", "1")
			fail(w, http.StatusTooManyRequests, "rate_limited", "Try again later")
		}
	})
}
