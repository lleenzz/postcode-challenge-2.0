package calc

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func loadPlans(ctx context.Context, pool *pgxpool.Pool, audience string) ([]Plan, error) {
	ctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	rows, err := pool.Query(ctx, `
 SELECT p.code,p.name,p.price_kopecks,p.is_assumption,COALESCE(p.seats_included,0),
 COALESCE(p.extra_seat_price_kopecks,0),b.code,b.name,b.is_assumption,pb.discount_percent,
 pb.monthly_cap_kopecks,pb.monthly_count_limit,(pb.params_json->>'free_calls')::integer,
 (pb.params_json->>'discount_after_free_calls')::integer
 FROM plans p
 LEFT JOIN plan_bonuses pb ON pb.plan_id=p.id AND NOT (pb.params_json ? 'pending_terms')
 LEFT JOIN bonuses b ON b.id=pb.bonus_id
 WHERE p.is_active AND p.billing_period='month' AND
 ((p.audience='b2c' AND p.code IN ('standard','pro','ultra')) OR (p.audience='b2b' AND p.code='business'))
 AND ($1='' OR p.audience=$1)
 ORDER BY p.price_kopecks,p.code,b.code`, audience)
	if err != nil {
		return nil, fmt.Errorf("query calculator plans: %w", err)
	}
	defer rows.Close()
	plans := make([]Plan, 0, 4)
	for rows.Next() {
		var plan Plan
		var benefit Benefit
		var code, name *string
		var assumption *bool
		var percent *int64
		if err := rows.Scan(&plan.Code, &plan.Name, &plan.Price, &plan.Assumption, &plan.SeatsIncluded, &plan.ExtraSeatPrice, &code, &name, &assumption, &percent, &benefit.Cap, &benefit.Count, &benefit.FreeCalls, &benefit.AfterFree); err != nil {
			return nil, fmt.Errorf("scan calculator plan: %w", err)
		}
		if len(plans) == 0 || plans[len(plans)-1].Code != plan.Code {
			plans = append(plans, plan)
		}
		if code != nil {
			benefit.Code, benefit.Name, benefit.Assumption = *code, *name, *assumption
			if percent != nil {
				benefit.Percent = *percent
			}
			current := &plans[len(plans)-1]
			current.Benefits = append(current.Benefits, benefit)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read calculator plans: %w", err)
	}
	return plans, nil
}
