package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

const sessionTTL = 24 * time.Hour

var ErrUnauthenticated = errors.New("authentication required")

type User struct {
	ID   int64  `json:"id"`
	Role string `json:"role"`
}

type Sessions struct {
	repository postgresRepository
}

func (s *Sessions) Login(ctx context.Context, email, password, previousToken string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	email = strings.ToLower(strings.TrimSpace(email))
	if len(email) > 254 || !isEmail(email) || !validPassword(password) {
		return "", ErrUnauthenticated
	}

	var userID int64
	var hash string
	err := s.repository.pool.QueryRow(ctx, "SELECT id, password_hash FROM users WHERE email = $1", email).Scan(&userID, &hash)
	missing := errors.Is(err, pgx.ErrNoRows)
	if missing {
		// Match the cost of password verification for an email that does not exist.
		hash = passwordPrefix + base64.RawStdEncoding.EncodeToString(make([]byte, passwordSaltBytes)) +
			"$" + base64.RawStdEncoding.EncodeToString(make([]byte, passwordHashBytes))
	} else if err != nil {
		return "", fmt.Errorf("load credentials: %w", err)
	}
	if !verifyPassword(password, hash) || missing {
		return "", ErrUnauthenticated
	}

	token := rand.Text()
	digest := tokenDigest(token)
	previous := tokenDigest(previousToken)
	// Recheck credentials under the same user lock used by password reset.
	tag, err := s.repository.pool.Exec(ctx, `
		WITH authenticated AS (
			SELECT id FROM users WHERE id = $3 AND password_hash = $5 FOR UPDATE
		), logged AS (
			INSERT INTO audit_log(actor_id,action) SELECT id,'login' FROM authenticated
		), retired AS (
			DELETE FROM sessions WHERE token_hash = $1 AND EXISTS (SELECT 1 FROM authenticated)
		)
		INSERT INTO sessions (token_hash, user_id, expires_at)
		SELECT $2, id, now() + ($4 * interval '1 second') FROM authenticated
	`, previous[:], digest[:], userID, int32(sessionTTL/time.Second), hash)
	if err != nil {
		return "", fmt.Errorf("rotate session: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return "", ErrUnauthenticated
	}
	return token, nil
}

func (s *Sessions) Current(ctx context.Context, token string) (User, error) {
	if token == "" {
		return User{}, ErrUnauthenticated
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	digest := tokenDigest(token)
	var user User
	err := s.repository.pool.QueryRow(ctx, `
		UPDATE sessions SET last_seen_at = GREATEST(sessions.last_seen_at, now())
		FROM users
		WHERE sessions.token_hash = $1 AND sessions.expires_at > now()
		AND sessions.last_seen_at > now() - interval '30 minutes' AND users.id = sessions.user_id
		RETURNING users.id, users.role
	`, digest[:]).Scan(&user.ID, &user.Role)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, ErrUnauthenticated
	}
	if err != nil {
		return User{}, fmt.Errorf("load session: %w", err)
	}
	return user, nil
}

func (s *Sessions) LogoutAll(ctx context.Context, token string) error {
	if token == "" {
		return ErrUnauthenticated
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	digest := tokenDigest(token)
	result, err := s.repository.pool.Exec(ctx, `
		DELETE FROM sessions WHERE user_id = (
			SELECT user_id FROM sessions WHERE token_hash = $1 AND expires_at > now()
			AND last_seen_at > now() - interval '30 minutes'
		)
	`, digest[:])
	if err != nil {
		return fmt.Errorf("delete sessions: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrUnauthenticated
	}
	return nil
}

func tokenDigest(token string) [32]byte {
	return sha256.Sum256([]byte(token))
}
