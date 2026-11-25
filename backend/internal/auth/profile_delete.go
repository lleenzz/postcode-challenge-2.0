package auth

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func deleteProfile(pool *pgxpool.Pool) http.HandlerFunc {
	var limits limiter
	return func(w http.ResponseWriter, r *http.Request) {
		var input struct {
			Password string `json:"password"`
			Confirm  bool   `json:"confirm"`
		}
		if !readProfileBody(w, r, &input) {
			return
		}
		if !input.Confirm || !validPassword(input.Password) {
			fail(w, 400, "confirmation_required", "Confirm account deletion with your password")
			return
		}
		user := CustomerID(r.Context())
		if !limits.allowAddress(strconv.FormatInt(user, 10), time.Now(), 5, time.Minute) {
			fail(w, 429, "rate_limited", "Try again later")
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		var hash string
		if err := pool.QueryRow(ctx, "SELECT password_hash FROM users WHERE id=$1", user).Scan(&hash); err != nil {
			internalError(w)
			return
		}
		if !verifyPassword(input.Password, hash) {
			fail(w, 403, "incorrect_password", "Incorrect current password")
			return
		}
		tx, err := pool.Begin(ctx)
		if err != nil {
			internalError(w)
			return
		}
		defer func() { _ = tx.Rollback(ctx) }()
		if _, err = tx.Exec(ctx, "SELECT pg_advisory_xact_lock($1)", user); err != nil {
			internalError(w)
			return
		}
		var currentHash string
		if err = tx.QueryRow(ctx, "SELECT password_hash FROM users WHERE id=$1 FOR UPDATE", user).Scan(&currentHash); err != nil {
			internalError(w)
			return
		}
		if currentHash != hash {
			fail(w, 409, "password_changed", "Password changed concurrently")
			return
		}
		_, err = tx.Exec(ctx, `INSERT INTO erased_account_payment_totals
			(currency,kind,status,payment_count,amount_minor)
			SELECT currency,kind,CASE WHEN status='pending' THEN 'fail' ELSE status END,
				count(*),sum(amount_kopecks)::bigint
			FROM payments_mock WHERE user_id=$1 GROUP BY 1,2,3
			ON CONFLICT (currency,kind,status) DO UPDATE SET
				payment_count=erased_account_payment_totals.payment_count+excluded.payment_count,
				amount_minor=erased_account_payment_totals.amount_minor+excluded.amount_minor`, user)
		if err != nil {
			internalError(w)
			return
		}
		if _, err = tx.Exec(ctx, "DELETE FROM users WHERE id=$1", user); err != nil {
			internalError(w)
			return
		}
		if _, err = tx.Exec(ctx, "INSERT INTO audit_log(action) VALUES('account_deleted')"); err != nil {
			internalError(w)
			return
		}
		if err = tx.Commit(ctx); err != nil {
			internalError(w)
			return
		}
		setCookie(w, sessionCookie, "", -1)
		w.WriteHeader(http.StatusNoContent)
	}
}
