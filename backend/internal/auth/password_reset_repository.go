package auth

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
)

func (r postgresRepository) issueResetCode(ctx context.Context, email string, digest []byte) (bool, error) {
	tag, err := r.pool.Exec(ctx, `
		WITH account AS (
			SELECT id, password_hash FROM users WHERE email = $1 FOR UPDATE
		)
		INSERT INTO password_reset_codes (user_id, code_hash, password_fingerprint, issued_at, expires_at)
		SELECT id, $2, sha256(convert_to(password_hash, 'UTF8')), now(), now() + interval '10 minutes'
		FROM account
		ON CONFLICT (user_id) DO UPDATE
		SET code_hash = EXCLUDED.code_hash, password_fingerprint = EXCLUDED.password_fingerprint,
			issued_at = EXCLUDED.issued_at, expires_at = EXCLUDED.expires_at, attempts = 0
		WHERE password_reset_codes.issued_at <= now() - interval '1 minute'
	`, email, digest)
	if err != nil {
		return false, fmt.Errorf("store password reset code: %w", err)
	}
	return tag.RowsAffected() == 1, nil
}

func (r postgresRepository) loadResetCode(ctx context.Context, email string) ([]byte, error) {
	var hash []byte
	err := r.pool.QueryRow(ctx, `
		SELECT c.code_hash FROM password_reset_codes c JOIN users u ON u.id = c.user_id
		WHERE u.email = $1 AND c.expires_at > now() AND c.attempts < 5
			AND c.password_fingerprint = sha256(convert_to(u.password_hash, 'UTF8'))
	`, email).Scan(&hash)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, errInvalidResetCode
	}
	if err != nil {
		return nil, fmt.Errorf("load password reset code: %w", err)
	}
	return hash, nil
}

func (r postgresRepository) recordResetFailure(ctx context.Context, email string, digest []byte) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE password_reset_codes c SET attempts = c.attempts + 1
		FROM users u WHERE u.email = $1 AND c.user_id = u.id AND c.code_hash = $2
			AND c.expires_at > now() AND c.attempts < 5
			AND c.password_fingerprint = sha256(convert_to(u.password_hash, 'UTF8'))
	`, email, digest)
	if err != nil {
		return fmt.Errorf("count invalid password reset attempt: %w", err)
	}
	return nil
}

func (r postgresRepository) completeReset(ctx context.Context, email string, digest []byte, hash string) error {
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		// Acquire the account lock before taking the snapshot for session revocation.
		var userID int64
		var current string
		if err := tx.QueryRow(ctx, "SELECT id, password_hash FROM users WHERE email = $1 FOR UPDATE", email).Scan(&userID, &current); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return errInvalidResetCode
			}
			return err
		}
		fingerprint := tokenDigest(current)
		tag, err := tx.Exec(ctx, `
			WITH consumed AS (
				DELETE FROM password_reset_codes
				WHERE user_id = $1 AND code_hash = $2 AND password_fingerprint = $3
					AND expires_at > statement_timestamp() AND attempts < 5
				RETURNING user_id
			), updated AS (
				UPDATE users SET password_hash = $4 WHERE id IN (SELECT user_id FROM consumed) RETURNING id
			), retired AS (
				DELETE FROM sessions WHERE user_id IN (SELECT id FROM updated)
			)
			INSERT INTO audit_log (actor_id, action) SELECT id, 'password_reset' FROM updated
		`, userID, digest, fingerprint[:], hash)
		if err != nil {
			return err
		}
		if tag.RowsAffected() != 1 {
			return errInvalidResetCode
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("complete password reset: %w", err)
	}
	return nil
}
