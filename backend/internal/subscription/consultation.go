package subscription

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

type ConsultationFacts struct {
	Plan, PlanName, Status  string
	End, PointsExpiry       *time.Time
	Points, SharedRemaining int64
	Shared                  bool
	Benefits                []ConsultationBenefit
}

type ConsultationBenefit struct {
	Name         string `json:"name"`
	Available    bool   `json:"available"`
	Remaining    *int   `json:"remaining"`
	RemainingCap *int64 `json:"remaining_cap_minor"`
}

type ConsultationOperation struct {
	Decision, Version    string
	Saved, Earned, Spent int64
	Expiry, Refunded     *time.Time
}

func (s *Service) Consultation(ctx context.Context, user int64) (ConsultationFacts, error) {
	var facts ConsultationFacts
	_, err := s.run(ctx, user, func(ctx context.Context, tx pgx.Tx, now time.Time) (Result, error) {
		sub, err := current(ctx, tx, user)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return Result{}, err
		}
		facts.Plan, facts.PlanName, facts.Status, facts.End = sub.Plan, sub.TariffName, sub.Status, sub.End
		if sub.Pending {
			facts.Status = "pending"
		}
		_, facts.Points, _, facts.PointsExpiry, err = cashbackLots(ctx, tx, user, now)
		if err != nil {
			return Result{}, err
		}
		extra, shared, err := extraSubscription(ctx, tx, user, true, now)
		if err != nil {
			return Result{}, err
		}
		state, err := loadExtraStatus(ctx, tx, extra, shared, now)
		facts.Shared, facts.SharedRemaining = state.Shared, state.Remaining
		if err != nil {
			return Result{}, err
		}
		rows, err := tx.Query(ctx, benefitsQuery, 100, 0, user, now)
		if err != nil {
			return Result{}, err
		}
		items, err := pgx.CollectRows(rows, pgx.RowTo[json.RawMessage])
		if err != nil {
			return Result{}, err
		}
		for _, item := range items {
			var benefit ConsultationBenefit
			if err := json.Unmarshal(item, &benefit); err != nil {
				return Result{}, err
			}
			facts.Benefits = append(facts.Benefits, benefit)
		}
		return Result{}, nil
	})
	return facts, err
}

func (s *Service) ConsultationOperation(ctx context.Context, user, id int64, kind string) (ConsultationOperation, bool, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	var result ConsultationOperation
	var err error
	switch kind {
	case "points":
		err = s.Pool.QueryRow(ctx, `SELECT coalesce(decision_code,''),coalesce(rules_version,''),earned,spent,expires_at,refunded_at
			FROM cashback_orders WHERE user_id=$1 AND id=$2`, user, id).
			Scan(&result.Decision, &result.Version, &result.Earned, &result.Spent, &result.Expiry, &result.Refunded)
	case "extra":
		err = s.Pool.QueryRow(ctx, `SELECT coalesce(decision_code,''),coalesce(rules_version,''),saved_minor
			FROM subscription_extra_usage WHERE user_id=$1 AND id=$2`, user, id).
			Scan(&result.Decision, &result.Version, &result.Saved)
	default:
		err = s.Pool.QueryRow(ctx, `SELECT coalesce(decision_code,''),coalesce(rules_version,''),saved_kopecks
			FROM usage_history WHERE user_id=$1 AND id=$2`, user, id).
			Scan(&result.Decision, &result.Version, &result.Saved)
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return result, false, nil
	}
	return result, err == nil, err
}

type ConsultationTotals struct {
	Operations, Saved, Earned, Spent int64
}

func (s *Service) ConsultationPeriod(ctx context.Context, user int64, start, end time.Time, points bool) (ConsultationTotals, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	var result ConsultationTotals
	if points {
		err := s.Pool.QueryRow(ctx, `SELECT count(*),coalesce(sum(earned),0)::bigint,coalesce(sum(spent),0)::bigint
			FROM cashback_orders WHERE user_id=$1 AND paid_at >= $2 AND paid_at < $3 AND refunded_at IS NULL`,
			user, start, end).Scan(&result.Operations, &result.Earned, &result.Spent)
		return result, err
	}
	err := s.Pool.QueryRow(ctx, `SELECT count(*),coalesce(sum(saved),0)::bigint FROM (
		SELECT saved_kopecks AS saved FROM usage_history WHERE user_id=$1 AND occurred_at >= $2 AND occurred_at < $3
		UNION ALL SELECT saved_minor FROM subscription_extra_usage WHERE user_id=$1 AND occurred_at >= $2 AND occurred_at < $3
	) own`, user, start, end).Scan(&result.Operations, &result.Saved)
	return result, err
}

// ConsultationVolumes returns only the caller's recorded usage of calculator
// services, grouped by completed Moscow calendar month.
func (s *Service) ConsultationVolumes(ctx context.Context, user int64, start, end time.Time) ([3]map[string]int, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	var months [3]map[string]int
	rows, err := s.Pool.Query(ctx, `SELECT to_char(u.occurred_at AT TIME ZONE 'Europe/Moscow', 'YYYY-MM'), b.code,
		least(sum(u.quantity), 10000)::int
		FROM usage_history u JOIN bonus_activations a ON a.id=u.activation_id
		JOIN bonuses b ON b.id=a.bonus_id
		WHERE u.user_id=$1 AND u.occurred_at >= $2 AND u.occurred_at < $3
		AND b.code IN ('shipping_discount','packaging_discount','courier_discount','free_redirect','press_discount')
		GROUP BY 1, 2`, user, start, end)
	if err != nil {
		return months, err
	}
	defer rows.Close()
	for rows.Next() {
		var month, code string
		var count int
		if err := rows.Scan(&month, &code, &count); err != nil {
			return months, err
		}
		for i := range months {
			if month == start.AddDate(0, i, 0).Format("2006-01") {
				if months[i] == nil {
					months[i] = make(map[string]int)
				}
				months[i][code] = count
				break
			}
		}
	}
	return months, rows.Err()
}
