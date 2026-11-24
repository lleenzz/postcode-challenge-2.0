package auth

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrInvalidEmail    = errors.New("invalid email address")
	ErrConsentRequired = errors.New("current personal data consent is required")
	ErrEmailInUse      = errors.New("email address already in use")
)

const RegistrationConsentVersion = "registration-v1"

type Registration struct {
	Email               string
	Password            string
	PersonalDataConsent bool
	ConsentVersion      string
}

type registrationRepository interface {
	createCustomer(ctx context.Context, email, hash, consentVersion string) (int64, error)
}

type Service struct {
	repository registrationRepository
}

func NewService(pool *pgxpool.Pool) *Service {
	return &Service{repository: postgresRepository{pool: pool}}
}

func (s *Service) Register(ctx context.Context, input Registration) (int64, error) {
	email := strings.ToLower(strings.TrimSpace(input.Email))
	if len(email) > 254 || !isEmail(email) || strings.HasSuffix(email, "@example.invalid") {
		return 0, ErrInvalidEmail
	}
	if !input.PersonalDataConsent || input.ConsentVersion != RegistrationConsentVersion {
		return 0, ErrConsentRequired
	}
	hash, err := hashPassword(input.Password)
	if err != nil {
		return 0, err
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	id, err := s.repository.createCustomer(ctx, email, hash, input.ConsentVersion)
	if err != nil {
		return 0, fmt.Errorf("register customer: %w", err)
	}
	return id, nil
}

func isEmail(email string) bool {
	parsed, err := mail.ParseAddress(email)
	return err == nil && parsed.Address == email
}

type postgresRepository struct {
	pool *pgxpool.Pool
}

func (r postgresRepository) createCustomer(ctx context.Context, email, hash, consentVersion string) (int64, error) {
	// Both writes share a statement, so a failed consent insert cannot leave an account behind.
	const query = `
		WITH customer AS (
			INSERT INTO users (email, password_hash)
			VALUES ($1, $2)
			RETURNING id
		)
		INSERT INTO consents (user_id, purpose, version)
		SELECT id, 'registration_personal_data', $3 FROM customer
		RETURNING user_id
	`
	var id int64
	err := r.pool.QueryRow(ctx, query, email, hash, consentVersion).Scan(&id)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "users_email_key" {
		return 0, ErrEmailInUse
	}
	if err != nil {
		return 0, fmt.Errorf("store customer and consent: %w", err)
	}
	return id, nil
}
