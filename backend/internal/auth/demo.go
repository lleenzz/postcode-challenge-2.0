package auth

import (
	"context"
	"database/sql"
	"fmt"
)

// SeedDemo adds fictitious data for an explicitly requested demo environment.
func SeedDemo(ctx context.Context, db *sql.DB, password string) error {
	hash, err := hashPassword(password)
	if err != nil {
		return err
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("start demo seed: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(531047011)"); err != nil {
		return fmt.Errorf("lock demo seed: %w", err)
	}

	statements := []string{
		`INSERT INTO plans (code, name, price_kopecks) VALUES
			('premium', 'Премиум', 2900), ('business', 'Бизнес', 9900)
			ON CONFLICT (code) DO NOTHING`,
		`INSERT INTO bonuses (code, name, details) VALUES
			('shipping_discount', 'Скидка на отправления', '{"percent":10,"monthly_limit":3}'),
			('priority_service', 'Приоритетное обслуживание', '{"monthly_limit":2}'),
			('extra_storage', 'Дополнительное хранение', '{"extra_days":5,"monthly_limit":2}'),
			('partner_offer', 'Предложение партнёра', '{"monthly_limit":1}')
			ON CONFLICT (code) DO NOTHING`,
		`INSERT INTO companies (name, demo_code)
			VALUES ('Демо-компания', 'postpremium-demo') ON CONFLICT (demo_code) DO NOTHING`,
	}
	for _, statement := range statements {
		if _, err := tx.ExecContext(ctx, statement); err != nil {
			return fmt.Errorf("insert demo catalog: %w", err)
		}
	}
	const users = `
		WITH demo_users AS (
			INSERT INTO users (email, password_hash)
			VALUES ('customer@example.invalid', $1), ('manager@example.invalid', $1),
			       ('employee@example.invalid', $1)
			ON CONFLICT (email) DO NOTHING RETURNING id, email
		)
		INSERT INTO company_members (company_id, user_id, role)
		SELECT companies.id, demo_users.id, CASE demo_users.email
			WHEN 'manager@example.invalid' THEN 'company_admin' ELSE 'company_user' END
		FROM demo_users CROSS JOIN companies
		WHERE companies.demo_code = 'postpremium-demo'
			AND demo_users.email IN ('manager@example.invalid', 'employee@example.invalid')
	`
	if _, err := tx.ExecContext(ctx, users, hash); err != nil {
		return fmt.Errorf("insert demo customers: %w", err)
	}
	const usage = `
		WITH demo_subscription AS (
			INSERT INTO subscriptions (company_id, plan_id, status)
			SELECT c.id, p.id, 'active'
			FROM companies c CROSS JOIN plans p
			WHERE c.demo_code = 'postpremium-demo' AND p.code = 'business'
			AND NOT EXISTS (SELECT 1 FROM subscriptions s WHERE s.company_id = c.id)
			RETURNING id
		), demo_activation AS (
			INSERT INTO bonus_activations (subscription_id, bonus_id)
			SELECT s.id, b.id FROM demo_subscription s CROSS JOIN bonuses b
			WHERE b.code = 'shipping_discount'
			RETURNING id
		)
		INSERT INTO usage_history (activation_id, quantity, saved_kopecks)
		SELECT id, 1, 3500 FROM demo_activation
	`
	if _, err := tx.ExecContext(ctx, usage); err != nil {
		return fmt.Errorf("insert demo usage: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit demo seed: %w", err)
	}
	return nil
}
