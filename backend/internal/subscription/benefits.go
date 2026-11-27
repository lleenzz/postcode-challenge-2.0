package subscription

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"postcode-challenge/backend/internal/bonus"
)

func (s *Service) Benefit(ctx context.Context, user, id int64, use bool, key string, qty int, subtotal int64) (Result, error) {
	return s.run(ctx, user, func(ctx context.Context, tx pgx.Tx, now time.Time) (Result, error) {
		if use {
			var body json.RawMessage
			var same bool
			err := tx.QueryRow(ctx, `SELECT u.response_snapshot,(u.quantity=$3 AND a.bonus_id=$4 AND u.subtotal_kopecks=$5) FROM usage_history u JOIN bonus_activations a ON a.id=u.activation_id WHERE u.user_id=$1 AND u.idempotency_key=$2`, user, key, qty, id, subtotal).Scan(&body, &same)
			if err == nil {
				if !same {
					return failure(409, "IDEMPOTENCY_KEY_REUSED", "Request differs from original"), nil
				}
				return Result{200, body}, nil
			}
			if !errors.Is(err, pgx.ErrNoRows) {
				return Result{}, err
			}
		}
		sub, err := currentEntitlement(ctx, tx, user)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return Result{}, err
		}
		if sub.End == nil || !bonus.Available(sub.Status, *sub.End, now) {
			return failure(409, "BONUS_NOT_AVAILABLE", "Subscription access unavailable"), nil
		}
		var limit, percent, freeCalls, subsequentPercent *int
		var cap *int64
		var pending bool
		err = tx.QueryRow(ctx, `SELECT pb.monthly_count_limit,pb.discount_percent,pb.monthly_cap_kopecks,pb.params_json ? 'pending_terms',
			(pb.params_json->>'free_calls')::integer,(pb.params_json->>'discount_after_free_calls')::integer
			FROM plan_bonuses pb JOIN bonuses b ON b.id=pb.bonus_id WHERE pb.plan_id=$1 AND pb.bonus_id=$2 AND b.code<>'cashback_points'`, sub.PlanID, id).Scan(&limit, &percent, &cap, &pending, &freeCalls, &subsequentPercent)
		if errors.Is(err, pgx.ErrNoRows) || err == nil && pending {
			return failure(404, "BONUS_NOT_AVAILABLE", "Unknown bonus or terms are pending"), nil
		}
		if err != nil {
			return Result{}, err
		}

		if !use {
			tag, err := tx.Exec(ctx, `INSERT INTO bonus_activations(subscription_id,bonus_id,period_start,activated_at) VALUES($1,$2,$3,$4) ON CONFLICT(subscription_id,bonus_id,period_start) DO NOTHING`, sub.ID, id, sub.Start, now)
			if err != nil {
				return Result{}, err
			}
			if tag.RowsAffected() > 0 {
				if err = s.Events(ctx, tx, user, "activate_bonus"); err != nil {
					return Result{}, err
				}
			}
			return reply(200, map[string]any{"bonus_id": id, "active": true, "reset_at": sub.End}), nil
		}
		var activation, saved int64
		var used int
		err = tx.QueryRow(ctx, `SELECT a.id,a.used,coalesce((SELECT sum(u.saved_kopecks) FROM usage_history u WHERE u.activation_id=a.id),0)::bigint
			FROM bonus_activations a WHERE a.subscription_id=$1 AND a.bonus_id=$2 AND a.period_start=$3`, sub.ID, id, sub.Start).Scan(&activation, &used, &saved)
		if errors.Is(err, pgx.ErrNoRows) {
			return failure(409, "BONUS_NOT_AVAILABLE", "Activate the bonus first"), nil
		}
		if err != nil {
			return Result{}, err
		}
		if qty > 2147483647-used || limit != nil && qty > *limit-used || cap != nil && saved >= *cap {
			return failure(409, "BONUS_LIMIT_EXCEEDED", "Usage exceeds the period limit"), nil
		}
		var discount int64
		if freeCalls != nil && subsequentPercent != nil {
			if qty != 1 {
				return failure(400, "INVALID_REQUEST", "Record each courier call separately"), nil
			}
			if used >= *freeCalls {
				percent = subsequentPercent
			}
		}
		if percent != nil {
			if subtotal == 0 {
				return failure(400, "INVALID_REQUEST", "Provide a positive mock subtotal for a monetary bonus"), nil
			}
			discount = subtotal * int64(*percent) / 100
		}
		var remainingCap *int64
		if cap != nil {
			discount = min(discount, *cap-saved)
			left := *cap - saved - discount
			remainingCap = &left
		}
		var remaining *int
		if limit != nil {
			left := *limit - used - qty
			remaining = &left
		}
		if _, err = tx.Exec(ctx, `UPDATE bonus_activations SET used=used+$2 WHERE id=$1`, activation, qty); err != nil {
			return Result{}, err
		}
		result := reply(200, map[string]any{"bonus_id": id, "remaining": remaining, "remaining_cap_minor": remainingCap, "saved_minor": discount, "reset_at": sub.End})
		decision := "bonus_applied"
		switch {
		case discount == 0:
			decision = "bonus_zero"
		case remainingCap != nil && *remainingCap == 0:
			decision = "bonus_cap"
		}
		_, err = tx.Exec(ctx, `INSERT INTO usage_history(activation_id,user_id,quantity,saved_kopecks,idempotency_key,response_snapshot,occurred_at,subtotal_kopecks,decision_code,rules_version)
			VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,'demo-v1')`, activation, user, qty, discount, key, result.Body, now, subtotal, decision)
		return result, err
	})
}

type Page struct {
	Status, BonusCode string
	Limit, Offset     int
	From, To          *time.Time
}

const bonusDetails = `b.details || pb.params_json || jsonb_build_object(
	'monthly_limit',pb.monthly_count_limit,'percent',pb.discount_percent,'extra_days',pb.extra_days,'monthly_cap_minor',pb.monthly_cap_kopecks)`

const plansQuery = `SELECT jsonb_build_object('id',p.id,'code',p.code,'name',p.name,'price_minor',p.price_kopecks,'currency','RUB','period',p.billing_period,'seats_included',p.seats_included,'extra_seat_price_minor',p.extra_seat_price_kopecks,'is_assumption',p.is_assumption,
	'terms_version','` + Terms + `','cancellation','Один запрос отменяет продление; доступ до конца оплаченного периода.',
	'trial_days',coalesce(p.trial_days,c.trial_days),'pause_max_days',c.pause_days,'pause_window_months',c.pause_window_months,'bonuses',
	coalesce((SELECT jsonb_agg(jsonb_build_object('id',b.id,'code',b.code,'name',b.name,'details',` + bonusDetails + `,'exclusions',b.exclusions,'is_assumption',b.is_assumption) ORDER BY b.id)
	FROM plan_bonuses pb JOIN bonuses b ON b.id=pb.bonus_id WHERE pb.plan_id=p.id),'[]'::jsonb))
	FROM plans p CROSS JOIN subscription_policy c WHERE p.is_active AND p.billing_period='month' AND ((p.audience='b2c' AND p.code IN ('standard','pro','ultra')) OR ($3 AND p.audience='b2b' AND p.code='business')) ORDER BY p.price_kopecks,p.id LIMIT $1 OFFSET $2`
const paymentsQuery = `SELECT jsonb_build_object('id',id,'subscription_id',subscription_id,'amount_minor',amount_kopecks,'price_minor_snapshot',price_minor_snapshot,'currency',currency,'status',status,'kind',kind,'decline_code',decline_code,'attempts',attempts,'created_at',created_at)
	FROM payments_mock WHERE user_id=$3 AND ($4::timestamptz IS NULL OR created_at >= $4)
	AND ($5::timestamptz IS NULL OR created_at < $5) AND ($6::text = '' OR status=$6) ORDER BY id DESC LIMIT $1 OFFSET $2`
const usageQuery = `SELECT jsonb_build_object('id',u.id,'bonus_id',a.bonus_id,'quantity',u.quantity,'saved_minor',u.saved_kopecks,'occurred_at',u.occurred_at) FROM usage_history u JOIN bonus_activations a ON a.id=u.activation_id JOIN subscriptions s ON s.id=a.subscription_id JOIN bonuses b ON b.id=a.bonus_id
	WHERE s.user_id=$3 AND ($6::text = '' OR b.code=$6) AND ($4::timestamptz IS NULL OR u.occurred_at >= $4) AND ($5::timestamptz IS NULL OR u.occurred_at < $5) ORDER BY u.id DESC LIMIT $1 OFFSET $2`
const benefitsQuery = `WITH current_sub AS (SELECT * FROM subscriptions WHERE user_id=$3 AND NOT awaiting_payment ORDER BY (status IN ('active','paused','trial')) DESC,current_period_end DESC NULLS LAST,id DESC LIMIT 1)
	SELECT jsonb_build_object('id',b.id,'name',b.name,'code',b.code,'details',` + bonusDetails + `,'is_assumption',b.is_assumption,'exclusions',b.exclusions,'active',a.id IS NOT NULL,
	'available',s.status IN ('trial','active','cancelled') AND s.current_period_end>$4 AND NOT (pb.params_json ? 'pending_terms'),'limit',pb.monthly_count_limit,
	'remaining',CASE WHEN pb.monthly_count_limit IS NOT NULL THEN greatest(0,pb.monthly_count_limit-coalesce(a.used,0)) END,
	'remaining_cap_minor',CASE WHEN pb.monthly_cap_kopecks IS NOT NULL THEN greatest(0,pb.monthly_cap_kopecks-coalesce((SELECT sum(u.saved_kopecks) FROM usage_history u WHERE u.activation_id=a.id),0)) END,
	'reset_at',s.current_period_end)
	FROM current_sub s JOIN plan_bonuses pb ON pb.plan_id=s.plan_id JOIN bonuses b ON b.id=pb.bonus_id LEFT JOIN bonus_activations a ON a.subscription_id=s.id AND a.bonus_id=b.id AND a.period_start=s.period_start
	ORDER BY b.id LIMIT $1 OFFSET $2`

func (s *Service) List(ctx context.Context, user int64, kind string, page Page) (Result, error) {
	ctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	query := plansQuery
	args := []any{page.Limit, page.Offset}
	switch kind {
	case "payments":
		query = paymentsQuery
		args = append(args, user, page.From, page.To, page.Status)
	case "usage":
		query = usageQuery
		args = append(args, user, page.From, page.To, page.BonusCode)
	case "bonuses":
		query = benefitsQuery
		args = append(args, user, s.Now().UTC())
	default:
		args = append(args, kind == "public_plans")
	}
	rows, err := s.Pool.Query(ctx, query, args...)
	if err != nil {
		return Result{}, err
	}
	items, err := pgx.CollectRows(rows, pgx.RowTo[json.RawMessage])
	if err != nil {
		return Result{}, err
	}
	return reply(200, map[string]any{"items": items, "limit": page.Limit, "offset": page.Offset}), nil
}
