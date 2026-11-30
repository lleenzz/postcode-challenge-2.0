package calc

import (
	"context"
	"encoding/json"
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

type subscriptionService struct {
	Code  string `json:"code"`
	Name  string `json:"name"`
	Price int64  `json:"price_minor"`
}

type ConsultationService struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

func ConsultationServices(audience string) []ConsultationService {
	var result []ConsultationService
	for _, item := range subscriptionServices(audience) {
		result = append(result, ConsultationService{Code: item.Code, Name: item.Name})
	}
	return result
}

// ConsultationBasket uses the same accepted services, prices and rules as the public calculator.
func ConsultationBasket(ctx context.Context, pool *pgxpool.Pool, audience string, quantities map[string]int, seats int) (Quote, bool, error) {
	input := subscriptionInput{Audience: audience, Seats: seats, Quantities: make(map[string]*int, len(quantities))}
	for code, quantity := range quantities {
		input.Quantities[code] = &quantity
	}
	basket, valid := input.basket()
	if !valid {
		return Quote{}, false, nil
	}
	ctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	tariffs, err := loadSubscriptionTariffs(ctx, pool, audience, seats)
	if err != nil {
		return Quote{}, true, err
	}
	result := compareSubscription(tariffs, basket, seats)
	quote := Quote{Explanation: "При указанном объёме ни один тариф не даёт положительной экономии."}
	for _, item := range result.Items {
		quote.Plans = append(quote.Plans, Estimate{Code: item.Code, Name: item.Name, Price: item.PriceKopecks,
			Total: item.Base + item.Extra, Net: item.Net})
		if item.Code == result.Recommended {
			code := item.Code
			quote.Recommended = &code
			quote.Explanation = "Наибольшая чистая выгода у тарифа «" + item.Name + "»."
		}
	}
	return quote, true, nil
}

func subscriptionServices(audience string) []subscriptionService {
	services := []subscriptionService{
		{"shipping", "Отправление посылки", 40000},
		{"packaging", "Упаковка вместе с отправлением", 11000},
		{"storage_extension", "Продление хранения (дни)", 1000},
		{"courier", "Доставка на дом", 25000},
		{"fragile", "Отметка «Осторожно»", 12000},
		{"return", "Платная услуга возврата", 12200},
	}
	if audience == "b2b" {
		services[0].Price = 50000
		services[3].Name, services[3].Price = "Вызов курьера для подготовленной партии", 60000
		services[4].Price = 15000
	}
	return services
}

type subscriptionInput struct {
	Audience   string          `json:"audience"`
	Seats      int             `json:"seats"`
	Quantities map[string]*int `json:"quantities"`
}

type subscriptionEstimate struct {
	Code       string   `json:"code"`
	Name       string   `json:"name"`
	Categories []string `json:"categories"`
	economy.SeatQuote
	Base             int64 `json:"base_savings_kopecks"`
	Extra            int64 `json:"extra_savings_kopecks"`
	Net              int64 `json:"net_savings_kopecks"`
	WithSubscription int64 `json:"with_subscription_kopecks"`
	ExtraSeats       int   `json:"extra_seats"`
	SeatCost         int64 `json:"seat_cost_kopecks"`
	SeatBase         int64 `json:"seat_base_kopecks"`
	SeatExtra        int64 `json:"seat_extra_kopecks"`
}

type subscriptionHint struct {
	Shipments int    `json:"shipments"`
	Name      string `json:"name"`
	Net       int64  `json:"net_savings_kopecks"`
}

type subscriptionResult struct {
	Items       []subscriptionEstimate `json:"items"`
	Gross       int64                  `json:"without_subscription_kopecks"`
	Recommended string                 `json:"recommended_tariff,omitempty"`
	Hint        *subscriptionHint      `json:"hint,omitempty"`
}

type basketLine struct {
	subscriptionService
	quantity int
}

func (input subscriptionInput) basket() ([]basketLine, bool) {
	if (input.Audience != "b2c" && input.Audience != "b2b") ||
		input.Seats < 1 || input.Seats > economy.MaxSeats || input.Quantities == nil {
		return nil, false
	}
	known := 0
	basket := make([]basketLine, 0, 6)
	for _, service := range subscriptionServices(input.Audience) {
		value, exists := input.Quantities[service.Code]
		quantity := 0
		if exists {
			known++
			if value == nil || *value < 0 || *value > MaxQuantity {
				return nil, false
			}
			quantity = *value
		}
		basket = append(basket, basketLine{service, quantity})
	}
	return basket, known == len(input.Quantities) && basket[1].quantity <= basket[0].quantity &&
		basket[4].quantity <= basket[0].quantity
}

func subscriptionCatalogHandler(w http.ResponseWriter, _ *http.Request) {
	write(w, 200, map[string][]subscriptionService{"b2c": subscriptionServices("b2c"), "b2b": subscriptionServices("b2b")})
}

func subscriptionCalculator(pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		media, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if media != "application/json" {
			fail(w, 415, "invalid_content_type", "Expected JSON request")
			return
		}
		var input subscriptionInput
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
		decoder.DisallowUnknownFields()
		if decoder.Decode(&input) != nil || decoder.Decode(new(any)) != io.EOF {
			fail(w, 400, "invalid_request", "Invalid calculation request")
			return
		}
		basket, valid := input.basket()
		if !valid {
			fail(w, 400, "invalid_request", "Invalid seats or service quantities")
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 4*time.Second)
		defer cancel()
		tariffs, err := loadSubscriptionTariffs(ctx, pool, input.Audience, input.Seats)
		if err != nil {
			fail(w, 500, "internal_error", "Could not load calculator rules")
			return
		}
		result := compareSubscription(tariffs, basket, input.Seats)
		if result.Recommended == "" {
			result.Hint = findSubscriptionHint(tariffs, basket, input.Seats)
		}
		if result.Gross > 0 {
			demand.RecordCalculation(r.Context(), pool, r)
		}
		write(w, 200, result)
	}
}

func loadSubscriptionTariffs(ctx context.Context, pool *pgxpool.Pool, audience string, seats int) ([]tariffRules, error) {
	tx, err := pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var tariffs []tariffRules
	if audience == "b2c" && seats == 1 {
		tariffs, err = forecastTariffs(ctx, tx, "b2c")
		if err != nil {
			return nil, err
		}
	}
	mode := audience
	if audience == "b2c" {
		mode = "family"
	}
	group, err := forecastTariffs(ctx, tx, mode)
	if err != nil {
		return nil, err
	}
	tariffs = append(tariffs, group...)
	for i := range tariffs {
		item := &tariffs[i]
		item.services, err = economy.LoadRules(ctx, tx, item.code, item.version, "")
		if err != nil {
			return nil, err
		}
	}
	return tariffs, tx.Commit(ctx)
}

func compareSubscription(tariffs []tariffRules, basket []basketLine, seats int) subscriptionResult {
	result := subscriptionResult{Items: make([]subscriptionEstimate, 0, len(tariffs))}
	for _, line := range basket {
		result.Gross += line.Price * int64(line.quantity)
	}
	var best subscriptionEstimate
	for _, tariff := range tariffs {
		quote, ok := tariff.policy.Quote(seats)
		if !ok {
			continue
		}
		initial, _ := tariff.policy.Quote(1)
		savings, categories := optimizeSubscription(tariff, basket, quote, tariff.policy.ExtraSeats(seats))
		item := subscriptionEstimate{
			Code: tariff.code, Name: tariff.name, Categories: categories, SeatQuote: quote,
			Base: savings.base, Extra: savings.extra, Net: savings.total() - quote.PriceKopecks,
			WithSubscription: result.Gross - savings.total() + quote.PriceKopecks,
			ExtraSeats:       tariff.policy.ExtraSeats(seats), SeatCost: quote.PriceKopecks - initial.PriceKopecks,
			SeatBase:  quote.BaseBudgetKopecks - initial.BaseBudgetKopecks,
			SeatExtra: quote.ExtraBudgetKopecks - initial.ExtraBudgetKopecks,
		}
		result.Items = append(result.Items, item)
		if preferredSubscription(item, best) {
			best = item
			result.Recommended = item.Code
		}
	}
	return result
}

func preferredSubscription(a, b subscriptionEstimate) bool {
	return a.Net > 0 && (a.Net > b.Net || a.Net == b.Net && a.PriceKopecks < b.PriceKopecks)
}

func findSubscriptionHint(tariffs []tariffRules, basket []basketLine, seats int) *subscriptionHint {
	extra := slices.Clone(basket)
	for increase := 1; increase <= 10 && extra[0].quantity < MaxQuantity; increase++ {
		extra[0].quantity++
		result := compareSubscription(tariffs, extra, seats)
		for _, item := range result.Items {
			if item.Code == result.Recommended {
				return &subscriptionHint{extra[0].quantity, item.Name, item.Net}
			}
		}
	}
	return nil
}
