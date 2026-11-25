package demand

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"regexp"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

const ConsentVersion = "preorder-2026-11-27-v1"

var (
	errInput     = errors.New("invalid input")
	phonePattern = regexp.MustCompile(`^\+?[0-9 ()-]{10,24}$`)
	tagPattern   = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,64}$`)
)

type Service struct{ pool *pgxpool.Pool }

type preorder struct {
	Email    string `json:"email"`
	Phone    string `json:"phone"`
	Plan     string `json:"plan_code"`
	Personal bool   `json:"personal_data_consent"`
	Feedback bool   `json:"feedback_consent"`
	Version  string `json:"consent_version"`
	Website  string `json:"website"`
}

func normalize(input *preorder) error {
	if !input.Personal || input.Version != ConsentVersion || !planCode(input.Plan) {
		return errInput
	}
	input.Email = strings.ToLower(strings.TrimSpace(input.Email))
	input.Phone = strings.TrimSpace(input.Phone)
	if (input.Email == "") == (input.Phone == "") {
		return errInput
	}
	if input.Email != "" {
		address, err := mail.ParseAddress(input.Email)
		if err != nil || address.Address != input.Email || len(input.Email) > 254 {
			return errInput
		}
		return nil
	}
	if !phonePattern.MatchString(input.Phone) {
		return errInput
	}
	input.Phone = strings.NewReplacer(" ", "", "(", "", ")", "", "-", "").Replace(input.Phone)
	digits := strings.TrimPrefix(input.Phone, "+")
	switch {
	case len(digits) == 10 && input.Phone == digits:
		digits = "7" + digits
	case len(digits) == 11 && input.Phone == digits && digits[0] == '8':
		digits = "7" + digits[1:]
	}
	if len(digits) < 11 || len(digits) > 15 || digits[0] == '0' {
		return errInput
	}
	input.Phone = "+" + digits
	return nil
}

func planCode(code string) bool {
	switch code {
	case "standard", "pro", "ultra", "business":
		return true
	}
	return false
}

func (s Service) savePreorder(ctx context.Context, visit string, input preorder) error {
	if input.Website != "" {
		return nil
	}
	if err := normalize(&input); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin preorder: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var id *int64
	var active bool
	err = tx.QueryRow(ctx, `WITH selected_plan AS (
		SELECT code FROM plans WHERE code=$3 AND is_active
	), inserted AS (
		INSERT INTO preorders(email,phone,plan_code,visit_id)
		SELECT nullif($1,''),nullif($2,''),code,(
			SELECT id FROM demand_visits WHERE id=nullif($4,'')::uuid AND created_at >= now()-interval '30 days'
		) FROM selected_plan
		ON CONFLICT DO NOTHING RETURNING id
	)
	SELECT EXISTS (SELECT 1 FROM selected_plan),(SELECT id FROM inserted)`,
		input.Email, input.Phone, input.Plan, visit).Scan(&active, &id)
	if err != nil {
		return fmt.Errorf("insert preorder: %w", err)
	}
	if !active {
		return errInput
	}
	if id == nil {
		return nil
	}
	_, err = tx.Exec(ctx, `INSERT INTO consents(preorder_id,purpose,version)
		SELECT $1,purpose,$2 FROM (VALUES ('preorder_personal_data',true),('preorder_feedback',$3)) AS choices(purpose, granted) WHERE granted`,
		*id, input.Version, input.Feedback)
	if err != nil {
		return fmt.Errorf("insert preorder consent: %w", err)
	}
	_, err = tx.Exec(ctx, `INSERT INTO funnel_events(visit_id,event_type,plan_code)
		SELECT visit_id,'preorder_submit',plan_code FROM preorders WHERE id=$1
		ON CONFLICT (visit_id,event_type) WHERE visit_id IS NOT NULL DO NOTHING`, *id)
	if err != nil {
		return fmt.Errorf("record preorder event: %w", err)
	}
	return tx.Commit(ctx)
}

type executor interface {
	Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
}

func recordVisit(ctx context.Context, db executor, visit, event, plan string) error {
	if visit == "" {
		return nil
	}
	_, err := db.Exec(ctx, `INSERT INTO funnel_events(visit_id,event_type,plan_code)
		SELECT id,$2,nullif($3,'') FROM demand_visits WHERE id=$1::uuid AND created_at >= now()-interval '30 days'
		ON CONFLICT (visit_id,event_type) WHERE visit_id IS NOT NULL DO NOTHING`, visit, event, plan)
	if err != nil {
		return fmt.Errorf("record visit event: %w", err)
	}
	return nil
}

type visitKey struct{}

func Attribute(ctx context.Context, tx pgx.Tx, user int64) error {
	visit, _ := ctx.Value(visitKey{}).(string)
	if visit != "" {
		_, err := tx.Exec(ctx, `INSERT INTO demand_user_visits(user_id,visit_id)
			SELECT $1,id FROM demand_visits WHERE id=$2::uuid AND created_at >= now()-interval '30 days'
			ON CONFLICT (user_id) DO NOTHING`, user, visit)
		if err != nil {
			return fmt.Errorf("attribute subscription: %w", err)
		}
	}
	return nil
}

func RecordSubscription(ctx context.Context, tx pgx.Tx, user int64, event string) error {
	if err := Attribute(ctx, tx, user); err != nil {
		return err
	}
	_, err := tx.Exec(ctx, `INSERT INTO funnel_events(visit_id,event_type)
		VALUES ((SELECT visit_id FROM demand_user_visits WHERE user_id=$1),$2)
		ON CONFLICT (visit_id,event_type) WHERE visit_id IS NOT NULL DO NOTHING`, user, event)
	if err != nil {
		return fmt.Errorf("record subscription event: %w", err)
	}
	return nil
}

type experiment struct {
	Variant    string `json:"variant"`
	Price      int64  `json:"standard_price_minor"`
	Consent    string `json:"consent_version"`
	Assumption bool   `json:"is_assumption"`
}

func (s Service) startVisit(ctx context.Context, visit string, tags map[string]string) (experiment, string, error) {
	ctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	info := experiment{Consent: ConsentVersion, Assumption: true}
	if visit != "" {
		err := s.pool.QueryRow(ctx, `SELECT variant,price_kopecks FROM demand_visits WHERE id=$1::uuid AND created_at >= now()-interval '30 days'`, visit).Scan(&info.Variant, &info.Price)
		if !errors.Is(err, pgx.ErrNoRows) {
			return info, visit, err
		}
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return info, "", fmt.Errorf("begin visit: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	err = tx.QueryRow(ctx, `INSERT INTO demand_visits(id,variant,price_kopecks,utm)
		SELECT gen_random_uuid(),variant,price_kopecks,$1 FROM standard_price_variants ORDER BY random() LIMIT 1
		RETURNING id::text,variant,price_kopecks`, tags).Scan(&visit, &info.Variant, &info.Price)
	if err != nil {
		return info, "", fmt.Errorf("assign experiment: %w", err)
	}
	if err = recordVisit(ctx, tx, visit, "landing_view", ""); err != nil {
		return info, "", err
	}
	return info, visit, tx.Commit(ctx)
}
