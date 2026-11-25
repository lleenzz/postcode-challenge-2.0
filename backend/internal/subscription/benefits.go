package subscription

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"postcode-challenge/backend/internal/bonus"
)

func (s *Service) Benefit(ctx context.Context, user, id int64, use bool, key string, qty int) (Result, error) {
	return s.run(ctx, user, func(ctx context.Context, tx pgx.Tx, now time.Time) (Result, error) {
		if use {
			var body json.RawMessage
			var same bool
			err := tx.QueryRow(ctx, `SELECT u.response_snapshot,(u.quantity=$3 AND a.bonus_id=$4) FROM usage_history u JOIN bonus_activations a ON a.id=u.activation_id WHERE u.user_id=$1 AND u.idempotency_key=$2`, user, key, qty, id).Scan(&body, &same)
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
		sub, err := current(ctx, tx, user)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return Result{}, err
		}
		if sub.End == nil || !bonus.Available(sub.Status, *sub.End, now) {
			return failure(409, "BONUS_NOT_AVAILABLE", "Subscription access unavailable"), nil
		}
		var limit int
		err = tx.QueryRow(ctx, `SELECT (b.details->>'monthly_limit')::integer FROM subscriptions s JOIN plan_bonuses pb ON pb.plan_id=s.plan_id JOIN bonuses b ON b.id=pb.bonus_id WHERE s.id=$1 AND s.user_id=$2 AND b.id=$3`, sub.ID, user, id).Scan(&limit)
		if errors.Is(err, pgx.ErrNoRows) {
			return failure(404, "BONUS_NOT_AVAILABLE", "Unknown plan bonus"), nil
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
		var activation int64
		var used int
		err = tx.QueryRow(ctx, `UPDATE bonus_activations SET used=used+$4 WHERE subscription_id=$1 AND bonus_id=$2 AND period_start=$3 AND used<=$5::int-$4::int RETURNING id,used`, sub.ID, id, sub.Start, qty, limit).Scan(&activation, &used)
		if errors.Is(err, pgx.ErrNoRows) {
			err = tx.QueryRow(ctx, `SELECT used FROM bonus_activations WHERE subscription_id=$1 AND bonus_id=$2 AND period_start=$3`, sub.ID, id, sub.Start).Scan(&used)
			if errors.Is(err, pgx.ErrNoRows) {
				return failure(409, "BONUS_NOT_AVAILABLE", "Activate the bonus first"), nil
			}
			if err != nil {
				return Result{}, err
			}
			return reply(409, map[string]any{"error": map[string]any{"code": "BONUS_LIMIT_EXCEEDED", "message": "Usage exceeds the period limit", "remaining": limit - used, "reset_at": sub.End}}), nil
		}
		if err != nil {
			return Result{}, err
		}
		result := reply(200, map[string]any{"bonus_id": id, "remaining": limit - used, "reset_at": sub.End})
		_, err = tx.Exec(ctx, `INSERT INTO usage_history(activation_id,user_id,quantity,saved_kopecks,idempotency_key,response_snapshot,occurred_at) VALUES($1,$2,$3,0,$4,$5,$6)`, activation, user, qty, key, result.Body, now)
		return result, err
	})
}

type Page struct {
	Limit, Offset int
	From, To      *time.Time
}

const plansQuery = `SELECT jsonb_build_object('id',p.id,'code',p.code,'name',p.name,'price_minor',p.price_kopecks,'currency','RUB','period','month','is_assumption',p.is_assumption,
	'terms_version','premium-v1','cancellation','Один запрос отменяет продление; доступ до конца оплаченного периода.',
	'trial_days',c.trial_days,'pause_max_days',c.pause_days,'pause_window_months',c.pause_window_months,'bonuses',
	coalesce((SELECT jsonb_agg(jsonb_build_object('id',b.id,'code',b.code,'name',b.name,'details',b.details,'exclusions',b.exclusions,'is_assumption',b.is_assumption) ORDER BY b.id)
	FROM plan_bonuses pb JOIN bonuses b ON b.id=pb.bonus_id WHERE pb.plan_id=p.id),'[]'::jsonb))
	FROM plans p CROSS JOIN subscription_policy c WHERE p.enabled AND p.code='premium' ORDER BY p.id LIMIT $1 OFFSET $2`
const paymentsQuery = `SELECT jsonb_build_object('id',id,'subscription_id',subscription_id,'amount_minor',amount_kopecks,'price_minor_snapshot',price_minor_snapshot,'currency',currency,'status',status,'decline_code',decline_code,'attempts',attempts,'created_at',created_at)
	FROM payments_mock WHERE user_id=$3 ORDER BY id DESC LIMIT $1 OFFSET $2`
const usageQuery = `SELECT jsonb_build_object('id',u.id,'bonus_id',a.bonus_id,'quantity',u.quantity,'saved_minor',u.saved_kopecks,'occurred_at',u.occurred_at) FROM usage_history u JOIN bonus_activations a ON a.id=u.activation_id JOIN subscriptions s ON s.id=a.subscription_id
	WHERE s.user_id=$3 AND ($4::timestamptz IS NULL OR u.occurred_at >= $4) AND ($5::timestamptz IS NULL OR u.occurred_at < $5) ORDER BY u.id DESC LIMIT $1 OFFSET $2`
const benefitsQuery = `WITH current_sub AS (SELECT * FROM subscriptions WHERE user_id=$3 AND NOT awaiting_payment ORDER BY (status IN ('active','paused','trial')) DESC,current_period_end DESC NULLS LAST,id DESC LIMIT 1)
	SELECT jsonb_build_object('id',b.id,'name',b.name,'code',b.code,'details',b.details,'is_assumption',b.is_assumption,'exclusions',b.exclusions,'active',a.id IS NOT NULL,
	'available',s.status IN ('trial','active','cancelled') AND s.current_period_end>$4,'limit',(b.details->>'monthly_limit')::integer,
	'remaining',(b.details->>'monthly_limit')::integer-coalesce(a.used,0),'reset_at',s.current_period_end)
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
		args = append(args, user)
	case "usage":
		query = usageQuery
		args = append(args, user, page.From, page.To)
	case "bonuses":
		query = benefitsQuery
		args = append(args, user, s.Now().UTC())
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
