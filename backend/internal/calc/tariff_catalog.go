package calc

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type tariffVersion struct {
	Code                 string `json:"code"`
	Version              int    `json:"version"`
	Name                 string `json:"name"`
	Audience             string `json:"audience"`
	PriceKopecks         int64  `json:"price_kopecks"`
	BaseBudgetKopecks    int64  `json:"base_budget_kopecks"`
	ExtraBudgetKopecks   int64  `json:"extra_budget_kopecks"`
	IncludedSeats        int    `json:"included_seats"`
	ExtraSeatPrice       *int64 `json:"extra_seat_price_kopecks" db:"extra_seat_price_kopecks"`
	ExtraSeatBaseBudget  *int64 `json:"extra_seat_base_budget_kopecks" db:"extra_seat_base_budget_kopecks"`
	ExtraSeatExtraBudget *int64 `json:"extra_seat_extra_budget_kopecks" db:"extra_seat_extra_budget_kopecks"`
	CategoryLimit        int    `json:"category_limit"`
	IsAssumption         bool   `json:"is_assumption"`
}

type tariffCategory struct {
	Code                string `json:"code"`
	Name                string `json:"name"`
	AvailableToBusiness bool   `json:"available_to_business"`
}

func catalogPage[T any](ctx context.Context, pool *pgxpool.Pool, query string, limit, offset int) ([]T, error) {
	rows, err := pool.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("query tariff catalog: %w", err)
	}
	items, err := pgx.CollectRows(rows, pgx.RowToStructByName[T])
	if err != nil {
		return nil, fmt.Errorf("read tariff catalog: %w", err)
	}
	if items == nil {
		items = []T{}
	}
	return items, nil
}

func tariffCatalogHandler[T any](pool *pgxpool.Pool, query string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		params := r.URL.Query()
		limit, offset := 20, 0
		if params.Has("limit") {
			value, err := strconv.Atoi(params.Get("limit"))
			if err != nil || value < 1 || value > 100 {
				fail(w, 400, "invalid_request", "Limit must be between 1 and 100")
				return
			}
			limit = value
		}
		if params.Has("offset") {
			value, err := strconv.Atoi(params.Get("offset"))
			if err != nil || value < 0 {
				fail(w, 400, "invalid_request", "Offset must be nonnegative")
				return
			}
			offset = value
		}
		ctx, cancel := context.WithTimeout(r.Context(), 4*time.Second)
		defer cancel()
		items, err := catalogPage[T](ctx, pool, query, limit, offset)
		if err != nil {
			fail(w, 500, "internal_error", "Could not load tariff catalog")
			return
		}
		write(w, 200, map[string]any{"items": items, "limit": limit, "offset": offset})
	}
}

const currentTariffs = `
SELECT code, version, name, audience, price_kopecks, base_budget_kopecks,
       extra_budget_kopecks, included_seats, extra_seat_price_kopecks, extra_seat_base_budget_kopecks,
       extra_seat_extra_budget_kopecks, category_limit, is_assumption
FROM (
    SELECT DISTINCT ON (code) * FROM tariff_versions ORDER BY code, version DESC
) AS latest
ORDER BY price_kopecks, code LIMIT $1 OFFSET $2`

const currentCategories = `
SELECT code, name, available_to_business FROM tariff_categories ORDER BY code LIMIT $1 OFFSET $2`
