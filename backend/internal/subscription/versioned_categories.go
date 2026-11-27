package subscription

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"postcode-challenge/backend/internal/auth"
	"postcode-challenge/backend/internal/economy"
)

type categorySelection struct {
	Current []string `json:"current"`
	Next    []string `json:"next"`
	Limit   int      `json:"limit"`
}

func categoryRoutes(r chi.Router, s *Service) {
	const path = "/subscription/categories"
	r.Get(path, func(w http.ResponseWriter, r *http.Request) {
		result, err := s.subscriptionCategories(r.Context(), auth.CustomerID(r.Context()), nil, false)
		send(w, result, err)
	})
	r.Post(path, func(w http.ResponseWriter, r *http.Request) {
		var input struct {
			Categories []string `json:"categories"`
		}
		if !decode(w, r, &input) {
			return
		}
		result, err := s.subscriptionCategories(r.Context(), auth.CustomerID(r.Context()), input.Categories, true)
		send(w, result, err)
	})
}

func (s *Service) subscriptionCategories(ctx context.Context, user int64, next []string, update bool) (Result, error) {
	return s.run(ctx, user, func(ctx context.Context, tx pgx.Tx, now time.Time) (Result, error) {
		sub, err := current(ctx, tx, user)
		if errors.Is(err, pgx.ErrNoRows) || err == nil && (sub.Version == 0 || sub.Status != "active" || sub.Pending) {
			return failure(409, "CATEGORIES_UNAVAILABLE", "An active versioned subscription is required"), nil
		}
		if err != nil {
			return Result{}, err
		}
		var selection categorySelection
		var seats int
		err = tx.QueryRow(ctx, `SELECT p.selected_categories,v.next_categories,t.category_limit,v.seats
			FROM versioned_subscription_options v
			JOIN tariff_versions t ON (t.code,t.version)=(v.tariff_code,v.tariff_version)
			JOIN tariff_budget_periods p ON p.subscription_id=v.subscription_id
			WHERE v.subscription_id=$1 AND p.starts_at <= $2 AND p.ends_at > $2`, sub.ID, now).
			Scan(&selection.Current, &selection.Next, &selection.Limit, &seats)
		if errors.Is(err, pgx.ErrNoRows) {
			return failure(409, "CATEGORIES_UNAVAILABLE", "A current paid tariff period is required"), nil
		}
		if err != nil {
			return Result{}, fmt.Errorf("read category selection: %w", err)
		}
		if update {
			options := economy.PeriodOptions{TariffCode: sub.Plan, TariffVersion: sub.Version,
				Seats: seats, ConfirmedPrice: sub.Price, Categories: next}
			if _, err := economy.ValidatePeriodOffer(ctx, tx, options, false); errors.Is(err, economy.ErrInvalidPeriod) {
				return failure(400, "INVALID_TARIFF_OPTIONS", "Select available categories within the tariff limit"), nil
			} else if err != nil {
				return Result{}, err
			}
			if _, err := tx.Exec(ctx, "UPDATE versioned_subscription_options SET next_categories=$2 WHERE subscription_id=$1", sub.ID, next); err != nil {
				return Result{}, fmt.Errorf("schedule tariff categories: %w", err)
			}
			selection.Next = next
		}
		return reply(200, selection), nil
	})
}
