package auth

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func ProfileRoutes(pool *pgxpool.Pool) http.Handler {
	router := chi.NewRouter()
	router.Use(RequireCustomer(pool))
	router.Get("/data", exportProfileData(pool))
	router.Get("/consents", listProfileConsents(pool))
	router.Put("/consents/feedback", updateFeedbackConsent(pool))
	router.Get("/consents/feedback", getFeedbackConsent(pool))
	router.With(limitPasswordWork).Delete("/", deleteProfile(pool))
	router.Get("/", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()
		var name, email string
		if err := pool.QueryRow(ctx, "SELECT display_name,email FROM users WHERE id=$1", CustomerID(ctx)).Scan(&name, &email); err != nil {
			internalError(w)
			return
		}
		respond(w, 200, map[string]string{"display_name": name, "email": email})
	})
	router.Patch("/", func(w http.ResponseWriter, r *http.Request) {
		var input struct {
			Name string `json:"display_name"`
		}
		if !readProfileBody(w, r, &input) {
			return
		}
		name := strings.TrimSpace(input.Name)
		if utf8.RuneCountInString(name) > 80 || strings.ContainsFunc(name, unicode.IsControl) {
			fail(w, 400, "invalid_name", "Invalid display name")
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()
		_, err := pool.Exec(ctx, `WITH updated AS (
			UPDATE users SET display_name=$2 WHERE id=$1 RETURNING id
		) INSERT INTO audit_log(actor_id,action) SELECT id,'profile_update' FROM updated`, CustomerID(ctx), name)
		if err != nil {
			internalError(w)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	var passwordLimits limiter
	router.With(limitPasswordWork).Post("/password", func(w http.ResponseWriter, r *http.Request) {
		var input struct {
			Current string `json:"current_password"`
			Next    string `json:"new_password"`
		}
		if !readProfileBody(w, r, &input) {
			return
		}
		user := CustomerID(r.Context())
		if !passwordLimits.allowAddress(strconv.FormatInt(user, 10), time.Now(), 5, time.Minute) {
			fail(w, 429, "rate_limited", "Try again later")
			return
		}
		if !validNewPassword(input.Next) {
			fail(w, 400, "invalid_password", "Invalid new password")
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		var old string
		if err := pool.QueryRow(ctx, "SELECT password_hash FROM users WHERE id=$1", user).Scan(&old); err != nil {
			internalError(w)
			return
		}
		if !validPassword(input.Current) || !verifyPassword(input.Current, old) {
			fail(w, 403, "incorrect_password", "Incorrect current password")
			return
		}
		next, err := hashPassword(input.Next)
		if err != nil {
			internalError(w)
			return
		}
		digest := tokenDigest(cookieValue(r, sessionCookie))
		tag, err := pool.Exec(ctx, `WITH updated AS (
			UPDATE users SET password_hash=$3 WHERE id=$1 AND password_hash=$2 RETURNING id
		), retired AS (
			DELETE FROM sessions WHERE user_id IN (SELECT id FROM updated) AND token_hash<>$4
		) INSERT INTO audit_log(actor_id,action) SELECT id,'password_change' FROM updated`, user, old, next, digest[:])
		if err != nil {
			internalError(w)
			return
		}
		if tag.RowsAffected() == 0 {
			fail(w, 409, "password_changed", "Password changed concurrently")
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	return router
}

func readProfileBody(w http.ResponseWriter, r *http.Request, dst any) bool {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
	decoder.DisallowUnknownFields()
	if decoder.Decode(dst) != nil || decoder.Decode(new(any)) != io.EOF {
		fail(w, 400, "invalid_request", "Invalid JSON")
		return false
	}
	return true
}
