package calc

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"postcode-challenge/backend/internal/demand"
	"postcode-challenge/backend/internal/economy"
)

type plannedOperation struct {
	Service  string `json:"service"`
	Quantity int    `json:"quantity"`
	Price    int64  `json:"price_kopecks"`
	Ordinary int64  `json:"ordinary_discount_kopecks"`
}

type economyInput struct {
	Mode       string             `json:"mode"`
	Seats      int                `json:"seats"`
	Selected   string             `json:"selected_tariff"`
	Operations []plannedOperation `json:"operations"`
	Layer1     layer1Input        `json:"layer1"`
}

type tariffForecast struct {
	Code       string   `json:"code"`
	Version    int      `json:"version"`
	Categories []string `json:"categories"`
	economy.SeatQuote
	Base    int64           `json:"base_savings_kopecks"`
	Extra   int64           `json:"extra_savings_kopecks"`
	Net     int64           `json:"net_savings_kopecks"`
	Payback *int64          `json:"payback_days"`
	Layer1  *layer1Estimate `json:"layer1"`
}

type forecastResult struct {
	Items       []tariffForecast `json:"items"`
	Verdict     string           `json:"verdict"`
	Recommended string           `json:"recommended_tariff,omitempty"`
}

type tariffRules struct {
	code, name     string
	version, limit int
	policy         economy.SeatPolicy
	layer1         layer1Rules
	services       map[string]economy.ServiceRules
}

type forecastOperation struct {
	plannedOperation
	bit    int
	offers []economy.Offer
}

func forecastTariff(t tariffRules, quote economy.SeatQuote, operations []plannedOperation) tariffForecast {
	categories := make([]string, 0, 6)
	for _, op := range operations {
		rule, ok := t.services[op.Service]
		if ok && op.Quantity > 0 && !slices.Contains(categories, rule.Category) {
			categories = append(categories, rule.Category)
		}
	}
	slices.Sort(categories)
	basket := make([]forecastOperation, 0, len(operations))
	for _, op := range operations {
		rule := t.services[op.Service]
		if i, ok := slices.BinarySearch(categories, rule.Category); ok {
			basket = append(basket, forecastOperation{op, 1 << i, rule.Offers})
		}
	}

	best := tariffForecast{Code: t.code, Version: t.version, Categories: []string{}, SeatQuote: quote, Net: -quote.PriceKopecks}
	for mask := 1; mask < 1<<len(categories); mask++ {
		var selected []string
		for i, category := range categories {
			if mask&(1<<i) != 0 {
				selected = append(selected, category)
			}
		}
		if len(selected) > t.limit {
			continue
		}
		base, extra := forecastBasket(basket, mask, quote)
		net := base + extra - quote.PriceKopecks
		if net > best.Net || (net == best.Net && base > best.Base) {
			best.Categories, best.Base, best.Extra, best.Net = selected, base, extra, net
		}
	}
	if savings := best.Base + best.Extra; savings > 0 {
		days := (30*quote.PriceKopecks + savings - 1) / savings
		best.Payback = &days
	}
	return best
}

func forecastBasket(basket []forecastOperation, mask int, quote economy.SeatQuote) (base, extra int64) {
	for _, op := range basket {
		if op.bit&mask == 0 {
			continue
		}
		for i := 0; i < op.Quantity; i++ {
			discount := economy.SelectDiscount(op.Price, op.Ordinary, quote.BaseBudgetKopecks-base, quote.ExtraBudgetKopecks-extra, op.offers)
			if discount.Kopecks == 0 {
				break
			}
			if discount.Budget == economy.Base {
				base += discount.Kopecks
			} else {
				extra += discount.Kopecks
			}
		}
	}
	return base, extra
}

func forecastVerdict(items []tariffForecast, selected string) forecastResult {
	result := forecastResult{Items: items, Verdict: "anti_sale"}
	var best, chosen, cheaper tariffForecast
	for _, item := range items {
		if item.Code == selected {
			chosen = item
		}
		if item.Net > best.Net {
			best = item
		}
	}
	if best.Net <= 0 {
		return result
	}
	result.Verdict, result.Recommended = "recommended", best.Code
	if chosen.Code != "" && chosen.Net <= 0 {
		for _, item := range items {
			if item.PriceKopecks < chosen.PriceKopecks && item.Net > cheaper.Net {
				cheaper = item
			}
		}
		if cheaper.Code != "" {
			result.Verdict, result.Recommended = "downgrade", cheaper.Code
		}
	}
	return result
}

func readEconomyInput(w http.ResponseWriter, r *http.Request) (economyInput, bool) {
	var input economyInput
	media, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if media != "application/json" {
		fail(w, 415, "invalid_content_type", "Expected JSON request")
		return input, false
	}
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&input) != nil || decoder.Decode(new(any)) != io.EOF || !input.valid() {
		fail(w, 400, "invalid_request", "Invalid economy calculation request")
		return input, false
	}
	return input, true
}

func (i economyInput) valid() bool {
	if !i.Layer1.valid() || i.Operations == nil || len(i.Operations) > 32 || i.Seats < 1 || i.Seats > MaxQuantity {
		return false
	}
	switch i.Mode {
	case "b2c":
		if i.Seats != 1 {
			return false
		}
	case "family", "b2b":
	default:
		return false
	}
	total := 0
	for _, op := range i.Operations {
		if op.Service == "" || op.Quantity < 0 || op.Quantity > MaxQuantity ||
			op.Price <= 0 || op.Price > 1_000_000_000 || op.Ordinary < 0 || op.Ordinary > op.Price {
			return false
		}
		total += op.Quantity
	}
	return total <= MaxQuantity
}

func economyHandler(pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		input, ok := readEconomyInput(w, r)
		if !ok {
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 4*time.Second)
		defer cancel()
		items, err := estimateEconomy(ctx, pool, input)
		if errors.Is(err, errForecastInput) {
			fail(w, 400, "invalid_request", "Unknown service or selected tariff for this mode")
			return
		}
		if err != nil {
			fail(w, 500, "internal_error", "Could not calculate tariff savings")
			return
		}
		demand.RecordCalculation(r.Context(), pool, r)
		write(w, 200, forecastVerdict(items, input.Selected))
	}
}

var errForecastInput = errors.New("invalid forecast input")

func estimateEconomy(ctx context.Context, pool *pgxpool.Pool, input economyInput) ([]tariffForecast, error) {
	tx, err := pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return nil, fmt.Errorf("start forecast snapshot: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	tariffs, err := forecastTariffs(ctx, tx, input.Mode)
	if err != nil {
		return nil, err
	}
	services, err := forecastServices(ctx, tx, input.Mode)
	if err != nil {
		return nil, err
	}
	for _, op := range input.Operations {
		if _, ok := services[op.Service]; !ok {
			return nil, errForecastInput
		}
	}
	items := make([]tariffForecast, 0, len(tariffs))
	selected := input.Selected == ""
	for _, tariff := range tariffs {
		quote, ok := tariff.policy.Quote(input.Seats)
		if !ok {
			continue
		}
		tariff.services, err = economy.LoadRules(ctx, tx, tariff.code, tariff.version, "")
		if err != nil {
			return nil, err
		}
		if len(services) > 6 {
			categories := make(map[string]struct{})
			for _, rule := range tariff.services {
				categories[rule.Category] = struct{}{}
			}
			if len(categories) > 6 {
				return nil, errors.New("forecast catalog exceeds six categories")
			}
		}
		item := forecastTariff(tariff, quote, input.Operations)
		item.Layer1 = estimateLayer1(input.Mode, input.Layer1, tariff.layer1)
		items = append(items, item)
		selected = selected || tariff.code == input.Selected
	}
	if !selected {
		return nil, errForecastInput
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("finish forecast snapshot: %w", err)
	}
	return items, nil
}
