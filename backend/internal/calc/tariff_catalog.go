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

type seatQuote struct {
	PriceKopecks       int64 `json:"price_kopecks"`
	BaseBudgetKopecks  int64 `json:"base_budget_kopecks"`
	ExtraBudgetKopecks int64 `json:"extra_budget_kopecks"`
}

type seatAmount struct{ initial, increment int64 }

type seatPolicy struct {
	price, base, extra, cost seatAmount
	included                 int
	supportsExtra            bool
	netBPS, reserveBPS       int64
}

func (p seatPolicy) quote(seats int) (seatQuote, bool) {
	if seats < 1 || seats > MaxQuantity || (seats > p.included && !p.supportsExtra) {
		return seatQuote{}, false
	}
	count := int64(max(0, seats-p.included))
	// Bound totals before multiplying by basis points. These limits exceed prototype prices.
	const maxTotal = int64(1_000_000_000)
	total := func(initial, increment int64) int64 {
		if initial < 0 || initial > maxTotal || increment < 0 || increment > maxTotal ||
			(count > 0 && increment > (maxTotal-initial)/count) {
			return -1
		}
		return initial + count*increment
	}
	result := seatQuote{
		PriceKopecks:       total(p.price.initial, p.price.increment),
		BaseBudgetKopecks:  total(p.base.initial, p.base.increment),
		ExtraBudgetKopecks: total(p.extra.initial, p.extra.increment),
	}
	cost := total(p.cost.initial, p.cost.increment)
	if result.PriceKopecks < 0 || result.BaseBudgetKopecks < 0 || result.ExtraBudgetKopecks < 0 ||
		cost < 0 || p.netBPS < 1 || p.netBPS > 10000 || p.reserveBPS < 0 || p.reserveBPS > 10000 {
		return seatQuote{}, false
	}
	gross := result.PriceKopecks * p.netBPS
	net := gross / 10000
	afterReserve := gross * (10000 - p.reserveBPS) / 100000000
	if result.BaseBudgetKopecks >= net-cost || result.BaseBudgetKopecks > afterReserve-cost {
		return seatQuote{}, false
	}
	return result, true
}

const seatPolicyColumns = `price_kopecks, COALESCE(extra_seat_price_kopecks, 0),
       base_budget_kopecks, COALESCE(extra_seat_base_budget_kopecks, 0),
       extra_budget_kopecks, COALESCE(extra_seat_extra_budget_kopecks, 0),
       account_cost_kopecks, COALESCE(extra_seat_account_cost_kopecks, 0),
       included_seats, extra_seat_price_kopecks IS NOT NULL, net_revenue_bps, reserve_bps`

func (p *seatPolicy) destinations() []any {
	return []any{&p.price.initial, &p.price.increment, &p.base.initial, &p.base.increment,
		&p.extra.initial, &p.extra.increment, &p.cost.initial, &p.cost.increment,
		&p.included, &p.supportsExtra, &p.netBPS, &p.reserveBPS}
}

func loadSeatPolicy(ctx context.Context, pool *pgxpool.Pool, code string) (seatPolicy, error) {
	var p seatPolicy
	err := pool.QueryRow(ctx, "SELECT "+seatPolicyColumns+
		" FROM tariff_versions WHERE code = $1 ORDER BY version DESC LIMIT 1", code).Scan(p.destinations()...)
	if err != nil {
		return p, fmt.Errorf("read tariff seat policy: %w", err)
	}
	return p, nil
}

func seatQuoteHandler(pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		seats, err := strconv.Atoi(r.URL.Query().Get("seats"))
		if err != nil || seats < 1 || seats > MaxQuantity {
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
		quote, ok := policy.quote(seats)
		if !ok {
			fail(w, 422, "seat_quote_unavailable", "Tariff is unavailable for this seat count")
			return
		}
		write(w, 200, quote)
	}
}
