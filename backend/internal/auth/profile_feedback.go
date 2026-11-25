package auth

import (
	"context"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func getFeedbackConsent(pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()
		var state string
		err := pool.QueryRow(ctx, `SELECT coalesce((
			SELECT CASE WHEN revoked_at IS NULL THEN 'granted' ELSE 'revoked' END
			FROM consents WHERE user_id=$1 AND purpose='cabinet_feedback' AND version='v1'
		),'unset')`, CustomerID(ctx)).Scan(&state)
		if err != nil {
			internalError(w)
			return
		}
		respond(w, 200, map[string]string{"state": state})
	}
}

func updateFeedbackConsent(pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var input struct {
			Granted *bool `json:"granted"`
		}
		if !readProfileBody(w, r, &input) {
			return
		}
		if input.Granted == nil {
			fail(w, 400, "invalid_request", "Specify consent choice")
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()
		user := CustomerID(ctx)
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
		if *input.Granted {
			_, err = tx.Exec(ctx, `WITH granted AS (
				INSERT INTO consents(user_id,purpose,version)
				SELECT $1,'cabinet_feedback','v1' WHERE NOT EXISTS (
					SELECT 1 FROM consents WHERE user_id=$1 AND purpose='cabinet_feedback'
				) RETURNING user_id
			) INSERT INTO audit_log(actor_id,action) SELECT user_id,'feedback_granted' FROM granted`, user)
		} else {
			_, err = tx.Exec(ctx, `WITH revoked AS (
				UPDATE consents SET revoked_at=now()
				WHERE user_id=$1 AND purpose='cabinet_feedback' AND revoked_at IS NULL RETURNING user_id
			) INSERT INTO audit_log(actor_id,action) SELECT user_id,'feedback_revoked' FROM revoked`, user)
		}
		if err != nil || tx.Commit(ctx) != nil {
			internalError(w)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}
