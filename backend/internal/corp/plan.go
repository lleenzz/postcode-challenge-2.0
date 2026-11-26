package corp

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

type plan struct {
	Name       string      `json:"name"`
	Price      int64       `json:"price_kopecks"`
	Included   int         `json:"seats_included"`
	ExtraPrice int64       `json:"extra_seat_price_kopecks"`
	Assumption bool        `json:"is_assumption"`
	Limits     []planLimit `json:"limits"`
}

type planLimit struct {
	Name        string `json:"name"`
	Count       *int   `json:"count_limit"`
	Cap         *int64 `json:"monthly_cap_kopecks"`
	Percent     *int   `json:"discount_percent"`
	StorageDays *int   `json:"storage_days"`
	Assumption  bool   `json:"is_assumption"`
}

func (r repository) businessPlan(ctx context.Context) (plan, error) {
	var p plan
	err := r.pool.QueryRow(ctx, `
		SELECT name,price_kopecks,seats_included,extra_seat_price_kopecks,is_assumption
		FROM plans WHERE code='business' AND audience='b2b' AND enabled
	`).Scan(&p.Name, &p.Price, &p.Included, &p.ExtraPrice, &p.Assumption)
	if err != nil {
		return plan{}, fmt.Errorf("load business plan: %w", err)
	}
	rows, err := r.pool.Query(ctx, `
		SELECT b.name, pb.monthly_count_limit, pb.monthly_cap_kopecks, pb.discount_percent, pb.extra_days,
			b.is_assumption OR p.is_assumption
		FROM plans p JOIN plan_bonuses pb ON p.id=pb.plan_id JOIN bonuses b ON b.id=pb.bonus_id
		WHERE p.code='business' AND NOT (pb.params_json ? 'pending_terms')
		ORDER BY b.code
	`)
	if err != nil {
		return plan{}, fmt.Errorf("load business limits: %w", err)
	}
	p.Limits, err = pgx.CollectRows(rows, pgx.RowToStructByPos[planLimit])
	if err != nil {
		return plan{}, fmt.Errorf("read business limits: %w", err)
	}
	return p, nil
}
