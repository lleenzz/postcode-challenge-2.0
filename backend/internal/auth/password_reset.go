package auth

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

var errInvalidResetCode = errors.New("invalid or expired password reset code")

type PasswordReset struct {
	repository postgresRepository
	secret     []byte
	queue      chan string
	send       func(context.Context, string, string) error
}

func NewPasswordReset(pool *pgxpool.Pool, secret string, sender *ResetMailer) (*PasswordReset, error) {
	if sender == nil {
		return nil, nil
	}
	if len(secret) < 32 {
		return nil, errors.New("PASSWORD_RESET_SECRET must be at least 32 bytes")
	}
	return &PasswordReset{
		repository: postgresRepository{pool: pool},
		secret:     []byte(secret),
		queue:      make(chan string, 32),
		send:       sender.sendCode,
	}, nil
}

// Run delivers queued requests independently of the HTTP response.
func (s *PasswordReset) Run(ctx context.Context, onError func()) {
	for ctx.Err() == nil {
		select {
		case <-ctx.Done():
			return
		case email := <-s.queue:
			if err := s.issue(ctx, email); err != nil && ctx.Err() == nil {
				onError()
			}
		}
	}
}

func (s *PasswordReset) issue(ctx context.Context, email string) error {
	if strings.HasSuffix(email, ".invalid") {
		return nil
	}
	number, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		return fmt.Errorf("generate password reset code: %w", err)
	}
	code := fmt.Sprintf("%06d", number.Int64())
	dbCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	issued, err := s.repository.issueResetCode(dbCtx, email, s.codeDigest(email, code))
	cancel()
	if err != nil || !issued {
		return err
	}
	return s.send(ctx, email, code)
}

func (s *PasswordReset) confirm(ctx context.Context, email, code, password string) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	stored, err := s.repository.loadResetCode(ctx, email)
	if err != nil {
		return err
	}
	if !hmac.Equal(stored, s.codeDigest(email, code)) {
		if err := s.repository.recordResetFailure(ctx, email, stored); err != nil {
			return err
		}
		return errInvalidResetCode
	}
	hash, err := hashPassword(password)
	if err != nil {
		return err
	}
	return s.repository.completeReset(ctx, email, stored, hash)
}

func (s *PasswordReset) codeDigest(email, code string) []byte {
	mac := hmac.New(sha256.New, s.secret)
	mac.Write([]byte(email + "\x00" + code))
	return mac.Sum(nil)
}

func validResetCode(code string) bool {
	if len(code) != 6 {
		return false
	}
	for _, digit := range code {
		if digit < '0' || digit > '9' {
			return false
		}
	}
	return true
}
