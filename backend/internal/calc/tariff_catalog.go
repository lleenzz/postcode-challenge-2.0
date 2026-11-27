package calc

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"postcode-challenge/backend/internal/economy"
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
SELECT c.code, c.name, c.available_to_business FROM tariff_categories c
WHERE EXISTS (
    SELECT 1 FROM tariff_services s JOIN tariff_offer_rules r ON r.service_code = s.code
    WHERE s.category_code = c.code
)
ORDER BY c.code LIMIT $1 OFFSET $2`

func loadSeatPolicy(ctx context.Context, pool *pgxpool.Pool, code string) (economy.SeatPolicy, error) {
	var p economy.SeatPolicy
	err := pool.QueryRow(ctx, "SELECT "+economy.SeatPolicyColumns+
		" FROM tariff_versions WHERE code = $1 ORDER BY version DESC LIMIT 1", code).Scan(p.Destinations()...)
	if err != nil {
		return p, fmt.Errorf("read tariff seat policy: %w", err)
	}
	return p, nil
}

func seatQuoteHandler(pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		seats, err := strconv.Atoi(r.URL.Query().Get("seats"))
		if err != nil || seats < 1 || seats > economy.MaxSeats {
			fail(w, 400, "invalid_request", "Invalid seat count")
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 4*time.Second)
		defer cancel()
		policy, err := loadSeatPolicy(ctx, pool, chi.URLParam(r, "code"))
		if errors.Is(err, pgx.ErrNoRows) {
			fail(w, 404, "tariff_not_found", "Tariff not found")
			return
		}
		if err != nil {
			fail(w, 500, "internal_error", "Could not load tariff")
			return
		}
		quote, ok := policy.Quote(seats)
		if !ok {
			fail(w, 422, "seat_quote_unavailable", "Tariff is unavailable for this seat count")
			return
		}
		write(w, 200, quote)
	}
}

type tariffService struct {
	Code                string `json:"code"`
	Name                string `json:"name"`
	CategoryCode        string `json:"category_code"`
	AvailableToBusiness bool   `json:"available_to_business"`
}

const currentServices = `
SELECT s.code, s.name, s.category_code, c.available_to_business
FROM tariff_services s JOIN tariff_categories c ON c.code=s.category_code
ORDER BY s.code LIMIT $1 OFFSET $2`
