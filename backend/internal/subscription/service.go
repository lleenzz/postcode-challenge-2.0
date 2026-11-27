package subscription

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"postcode-challenge/backend/internal/payment"
)

const Terms = "lineup-v2"

type Service struct {
	Pool      *pgxpool.Pool
	Now       func() time.Time
	Gateway   func(int) payment.PaymentGateway
	Attribute func(context.Context, pgx.Tx, int64) error
	Events    func(context.Context, pgx.Tx, int64, string) error
}

func New(pool *pgxpool.Pool) *Service {
	return &Service{Pool: pool, Now: time.Now, Gateway: func(n int) payment.PaymentGateway { return payment.Mock{Attempt: n} }, Events: func(context.Context, pgx.Tx, int64, string) error { return nil }}
}

type Result struct {
	Code int
	Body json.RawMessage
}

func reply(code int, body any) Result {
	data, err := json.Marshal(body)
	if err != nil {
		panic(err)
	}
	return Result{code, data}
}
func failure(code int, name, message string) Result {
	return reply(code, map[string]any{"error": map[string]string{"code": name, "message": message}})
}

type Purchase struct {
	Plan     string `json:"plan_code"`
	Token    string `json:"payment_token"`
	Trial    bool   `json:"trial"`
	Accepted bool   `json:"terms_accepted"`
	Version  string `json:"terms_version"`
	Price    *int64 `json:"confirmed_price_minor"`
}
type subscription struct {
	ID, PlanID                        int64
	Plan, TariffName                  string
	Status                            string
	Start, End, PauseFrom, PauseUntil *time.Time
	Price                             int64
	Token                             string
	Pending                           bool
	Version                           int
}

func current(ctx context.Context, tx pgx.Tx, user int64) (subscription, error) {
	return lookup(ctx, tx, user, 0)
}

func lookup(ctx context.Context, tx pgx.Tx, user, id int64) (subscription, error) {
	return lookupSubscription(ctx, tx, user, id, true)
}

func currentEntitlement(ctx context.Context, tx pgx.Tx, user int64) (subscription, error) {
	return lookupSubscription(ctx, tx, user, 0, false)
}

func lookupSubscription(ctx context.Context, tx pgx.Tx, user, id int64, includePending bool) (subscription, error) {
	var s subscription
	err := tx.QueryRow(ctx, `SELECT id,status,period_start,current_period_end,pause_from,pause_until,
		coalesce(price_minor_snapshot,0),coalesce(mock_token,''),awaiting_payment,plan_id,
		coalesce((SELECT tariff_code FROM versioned_subscription_options v WHERE v.subscription_id=subscriptions.id),
		         (SELECT code FROM plans WHERE plans.id=subscriptions.plan_id)),
		coalesce((SELECT tariff_version FROM versioned_subscription_options v WHERE v.subscription_id=subscriptions.id),0),
		coalesce((SELECT t.name FROM versioned_subscription_options v
		          JOIN tariff_versions t ON (t.code,t.version)=(v.tariff_code,v.tariff_version)
		          WHERE v.subscription_id=subscriptions.id),'')
		FROM subscriptions
		WHERE user_id=$1 AND ($2::bigint=0 OR id=$2) AND ($3 OR NOT awaiting_payment)
		ORDER BY (status IN ('trial','active','paused') OR awaiting_payment) DESC,
		current_period_end DESC NULLS LAST,id DESC LIMIT 1 FOR UPDATE`, user, id, includePending).Scan(&s.ID, &s.Status, &s.Start, &s.End, &s.PauseFrom, &s.PauseUntil, &s.Price, &s.Token, &s.Pending, &s.PlanID, &s.Plan, &s.Version, &s.TariffName)
	return s, err
}

func (s subscription) view() map[string]any {
	actions := map[string][]string{"trial": {"cancel"}, "active": {"pause", "cancel"}, "paused": {"resume", "cancel"}}
	status := s.Status
	if s.Pending {
		status = "pending"
	}
	allowed := actions[status]
	if allowed == nil {
		allowed = []string{}
	}
	view := map[string]any{"id": s.ID, "plan_code": s.Plan, "status": status, "period_start": s.Start, "current_period_end": s.End, "access_until": s.End, "pause_until": s.PauseUntil, "auto_resume_at": s.PauseUntil, "price_minor_snapshot": s.Price, "auto_renew": status == "active" || status == "trial", "available_actions": allowed}
	if s.Version > 0 {
		view["tariff_version"] = s.Version
		view["tariff_name"] = s.TariffName
		view["pause_until"], view["auto_resume_at"] = nil, nil
		if s.Status == "active" && s.PauseFrom != nil {
			view["pause_effective_at"] = s.PauseFrom
			view["auto_renew"] = false
			view["available_actions"] = []string{"resume", "cancel"}
		}
		if s.Status == "paused" {
			view["access_until"] = nil
		}
	}
	return view
}

type operation func(context.Context, pgx.Tx, time.Time) (Result, error)

func (s *Service) run(ctx context.Context, user int64, fn operation) (Result, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return Result{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err = tx.Exec(ctx, "SELECT pg_advisory_xact_lock($1)", user); err != nil {
		return Result{}, err
	}
	result, err := fn(ctx, tx, s.Now().UTC())
	if err != nil {
		return Result{}, fmt.Errorf("subscription transaction: %w", err)
	}
	return result, tx.Commit(ctx)
}

var transitions = map[string]map[string]bool{
	"":          {"trial": true, "active": true},
	"trial":     {"active": true, "cancelled": true, "expired": true},
	"active":    {"active": true, "paused": true, "cancelled": true, "expired": true},
	"paused":    {"active": true, "cancelled": true, "expired": true},
	"cancelled": {"expired": true},
}
var errInvalidTransition = errors.New("invalid transition")

func (s *Service) transition(ctx context.Context, tx pgx.Tx, user int64, sub *subscription, to, reason, actor string, now time.Time) error {
	from := sub.Status
	if !transitions[from][to] {
		return errInvalidTransition
	}
	if from == "" && (to == "active" || to == "trial") {
		if _, err := tx.Exec(ctx, `WITH replaced AS (
			UPDATE subscriptions SET status='expired',current_period_end=$2
			WHERE user_id=$1 AND status='cancelled' AND current_period_end>$2 RETURNING id
		) INSERT INTO subscription_events(subscription_id,event_type,from_status,to_status,initiator,occurred_at)
		SELECT id,'end_of_access','cancelled','expired','system',$2 FROM replaced`, user, now); err != nil {
			return fmt.Errorf("end replaced subscription access: %w", err)
		}
	}
	_, err := tx.Exec(ctx, `UPDATE subscriptions SET status=$3,period_start=$4,current_period_end=$5,pause_from=$6,pause_until=$7,awaiting_payment=false WHERE id=$1 AND user_id=$2`, sub.ID, user, to, sub.Start, sub.End, sub.PauseFrom, sub.PauseUntil)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `INSERT INTO subscription_events(subscription_id,event_type,from_status,to_status,initiator,occurred_at) VALUES($1,$2,nullif($3,''),$4,$5,$6)`, sub.ID, reason, from, to, actor, now)
	if err != nil {
		return err
	}
	if actor == "user" {
		if _, err = tx.Exec(ctx, `INSERT INTO audit_log(actor_id,action,occurred_at) VALUES($1,$2,$3)`, user, reason, now); err != nil {
			return err
		}
	}
	sub.Status = to
	sub.Pending = false
	switch reason {
	case "subscribe", "trial_start", "pause", "cancel":
		return s.Events(ctx, tx, user, reason)
	case "pause_scheduled":
		return s.Events(ctx, tx, user, "pause")
	case "renew":
		if from == "trial" {
			return s.Events(ctx, tx, user, "subscribe")
		}
	}
	return nil
}

func personalPlan(code string) bool {
	return code == "standard" || code == "pro" || code == "ultra"
}

func monthEnd(start time.Time) time.Time {
	first := start.AddDate(0, 0, 1-start.Day())
	last := first.AddDate(0, 2, -1).Day()
	return first.AddDate(0, 1, min(start.Day(), last)-1)
}
func (s *Service) Create(ctx context.Context, user int64, key string, p Purchase) (Result, error) {
	data, err := json.Marshal(p)
	if err != nil {
		return Result{}, err
	}
	hash := sha256.Sum256(data)
	return s.run(ctx, user, func(ctx context.Context, tx pgx.Tx, now time.Time) (Result, error) {
		var stored Result
		var same bool
		err := tx.QueryRow(ctx, `SELECT request_hash=$3,http_status,response FROM subscription_requests WHERE user_id=$1 AND key=$2`, user, key, hash[:]).Scan(&same, &stored.Code, &stored.Body)
		if err == nil {
			if !same {
				return failure(409, "IDEMPOTENCY_KEY_REUSED", "Request differs from original"), nil
			}
			return stored, nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return Result{}, err
		}
		if !p.Accepted || p.Version != Terms || p.Price == nil {
			return failure(400, "TERMS_NOT_ACCEPTED", "Confirm the current terms and price"), nil
		}
		code := p.Plan
		if code == "premium" {
			code = "standard"
		}
		if !personalPlan(code) || !payment.ValidToken(p.Token) {
			return failure(400, "INVALID_REQUEST", "Unknown plan or mock token"), nil
		}
		var plan, price int64
		var days int
		err = tx.QueryRow(ctx, `SELECT p.id,p.price_kopecks,coalesce(p.trial_days,c.trial_days) FROM plans p CROSS JOIN subscription_policy c WHERE p.code=$1 AND p.is_active AND p.audience='b2c' AND p.billing_period='month'`, code).Scan(&plan, &price, &days)
		if errors.Is(err, pgx.ErrNoRows) || err == nil && *p.Price != price {
			return failure(409, "TERMS_NOT_ACCEPTED", "Refresh the offer and confirm the price"), nil
		}
		if err != nil {
			return Result{}, err
		}
		var live, used bool
		err = tx.QueryRow(ctx, `SELECT coalesce(bool_or(status IN ('active','trial','paused') OR awaiting_payment),false),coalesce(bool_or(used_trial),false) FROM subscriptions WHERE user_id=$1`, user).Scan(&live, &used)
		if err != nil {
			return Result{}, err
		}
		if live {
			return failure(409, "SUBSCRIPTION_ALREADY_EXISTS", "Subscription already exists"), nil
		}
		if p.Trial && (used || days == 0) {
			return failure(409, "TRIAL_ALREADY_USED", "Trial has already been used"), nil
		}
		sub := subscription{PlanID: plan, Plan: code, Price: price, Token: p.Token}
		err = tx.QueryRow(ctx, `INSERT INTO subscriptions(user_id,plan_id,status,price_minor_snapshot,mock_token,used_trial,created_at) VALUES($1,$2,'expired',$3,$4,$5,$6) RETURNING id`, user, plan, price, p.Token, p.Trial, now).Scan(&sub.ID)
		if err != nil {
			return Result{}, err
		}
		_, err = tx.Exec(ctx, `INSERT INTO consents(user_id,purpose,version,granted_at) VALUES($1,'subscription_terms',$2,$3) ON CONFLICT (user_id,purpose,version) DO NOTHING`, user, Terms, now)
		if err != nil {
			return Result{}, err
		}
		res := payment.Result{Status: "success"}
		if !p.Trial {
			res = s.Gateway(1).Charge(ctx, price, "RUB", p.Token, key)
		}
		var result Result
		switch res.Status {
		case "success":
			end := monthEnd(now)
			status, event := "active", "subscribe"
			if p.Trial {
				end = now.AddDate(0, 0, days)
				status, event = "trial", "trial_start"
			}
			sub.Start, sub.End = &now, &end
			if err = s.transition(ctx, tx, user, &sub, status, event, "user", now); err != nil {
				return Result{}, err
			}
			result = reply(http.StatusCreated, sub.view())
		case "pending":
			if s.Attribute != nil {
				if err := s.Attribute(ctx, tx, user); err != nil {
					return Result{}, err
				}
			}
			sub.Pending = true
			if _, err = tx.Exec(ctx, "UPDATE subscriptions SET awaiting_payment=true WHERE id=$1 AND user_id=$2", sub.ID, user); err != nil {
				return Result{}, err
			}
			result = reply(202, sub.view())
		default:
			result = failure(402, "PAYMENT_FAILED", res.Decline)
		}
		if !p.Trial {
			_, err = tx.Exec(ctx, `INSERT INTO payments_mock(subscription_id,user_id,idempotency_key,amount_kopecks,price_minor_snapshot,status,decline_code,request_hash,response_snapshot,created_at) VALUES($1,$2,$3,$4,$4,$5,nullif($6,''),$7,$8,$9)`, sub.ID, user, key, price, res.Status, res.Decline, hash[:], result.Body, now)
			if err != nil {
				return Result{}, err
			}
		}
		_, err = tx.Exec(ctx, `INSERT INTO subscription_requests(user_id,key,request_hash,http_status,response) VALUES($1,$2,$3,$4,$5)`, user, key, hash[:], result.Code, result.Body)
		return result, err
	})
}

func (s *Service) Action(ctx context.Context, user int64, action string, days int, key string) (Result, error) {
	return s.run(ctx, user, func(ctx context.Context, tx pgx.Tx, now time.Time) (Result, error) {
		sub, err := current(ctx, tx, user)
		if errors.Is(err, pgx.ErrNoRows) {
			return failure(404, "SUBSCRIPTION_NOT_FOUND", "No subscription"), nil
		}
		if err != nil {
			return Result{}, err
		}
		if sub.Version > 0 {
			return s.versionedAction(ctx, tx, user, &sub, action, key, now)
		}
		if action == "get" || action == "cancel" && sub.Status == "cancelled" {
			return reply(200, sub.view()), nil
		}
		to := map[string]string{"pause": "paused", "resume": "active", "cancel": "cancelled"}[action]
		if !transitions[sub.Status][to] || action == "resume" && sub.Status != "paused" {
			return failure(409, "INVALID_TRANSITION", "Action unavailable in current state"), nil
		}
		switch action {
		case "pause":
			var maxDays int
			var recent bool
			err = tx.QueryRow(ctx, `SELECT pause_days,EXISTS(SELECT 1 FROM subscription_events e JOIN subscriptions s ON s.id=e.subscription_id WHERE s.user_id=$1 AND e.event_type='pause' AND e.occurred_at>$2::timestamptz-make_interval(months=>p.pause_window_months)) FROM subscription_policy p`, user, now).Scan(&maxDays, &recent)
			if err != nil {
				return Result{}, err
			}
			if recent || days < 1 || days > maxDays || sub.End == nil || !now.Before(*sub.End) {
				return failure(409, "PAUSE_LIMIT_EXCEEDED", "Pause outside allowed limits"), nil
			}
			until := now.AddDate(0, 0, days)
			sub.PauseFrom, sub.PauseUntil = &now, &until
		case "resume":
			resume(&sub, now)
		case "cancel":
			if sub.Status == "paused" {
				resume(&sub, now)
			}
		}
		if err = s.transition(ctx, tx, user, &sub, to, action, "user", now); err != nil {
			return Result{}, err
		}
		return reply(200, sub.view()), nil
	})
}

func resume(sub *subscription, at time.Time) {
	if sub.PauseUntil.Before(at) {
		at = *sub.PauseUntil
	}
	end := sub.End.Add(at.Sub(*sub.PauseFrom))
	sub.End = &end
	sub.PauseFrom, sub.PauseUntil = nil, nil
}
