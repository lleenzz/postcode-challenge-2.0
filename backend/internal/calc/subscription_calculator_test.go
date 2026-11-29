package calc

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"postcode-challenge/backend/internal/economy"
)

func TestSubscriptionOptimizer(t *testing.T) {
	quote := economy.SeatQuote{BaseBudgetKopecks: 100, ExtraBudgetKopecks: 110}
	lines := []discountLine{
		{bit: 1, quantity: 1, promoUses: 1, base: 99, extra: 100},
		{bit: 1, quantity: 1, promoUses: 1, base: 1, extra: 99},
		{bit: 2, quantity: 1, promoUses: 1, extra: 25},
	}
	if got := optimizeCategories(lines, 1, quote); got != (discountPair{99, 110}) {
		t.Fatalf("best split must not pick the largest single promo first: %+v", got)
	}
	if got := optimizeCategories(lines[:1], 1, quote); got != (discountPair{0, 100}) {
		t.Fatalf("single operation cannot use both budgets: %+v", got)
	}
	if got := optimizeCategories(lines, 0, quote); got != (discountPair{0, 110}) {
		t.Fatalf("promotions still apply without a selected category: %+v", got)
	}
}

func TestSubscriptionCalculatorInput(t *testing.T) {
	for _, body := range []string{
		`{"audience":"b2c","seats":0,"quantities":{}}`,
		`{"audience":"b2c","seats":1.1,"quantities":{}}`,
		`{"audience":"b2c","seats":1,"quantities":{"shipping":-1}}`,
		`{"audience":"b2c","seats":1,"quantities":{"shipping":null}}`,
		`{"audience":"b2c","seats":1,"quantities":{"shipping":2.5}}`,
		`{"audience":"b2c","seats":1,"quantities":{"shipping":1,"packaging":2}}`,
		`{"audience":"b2b","seats":1,"quantities":{"fragile":1}}`,
		`{"audience":"b2c","seats":1,"quantities":{"courier_batch":1}}`,
	} {
		request := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
		request.Header.Set("Content-Type", "application/json")
		response := httptest.NewRecorder()
		subscriptionCalculator(nil)(response, request)
		if response.Code != http.StatusBadRequest {
			t.Errorf("invalid input %s: status %d", body, response.Code)
		}
	}
}

func TestSubscriptionRecommendationTie(t *testing.T) {
	cheaper := subscriptionEstimate{Net: 100, SeatQuote: economy.SeatQuote{PriceKopecks: 20}}
	expensive := subscriptionEstimate{Net: 100, SeatQuote: economy.SeatQuote{PriceKopecks: 30}}
	if !preferredSubscription(cheaper, expensive) || preferredSubscription(expensive, cheaper) {
		t.Fatal("equal savings must favor lower subscription price")
	}
	if preferredSubscription(subscriptionEstimate{}, subscriptionEstimate{}) ||
		preferredSubscription(subscriptionEstimate{Net: -1}, subscriptionEstimate{}) {
		t.Fatal("nonpositive savings must not qualify for recommendation")
	}
}

func TestSubscriptionCalculatorPostgres(t *testing.T) {
	dsn := os.Getenv("AUTH_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("AUTH_TEST_DATABASE_URL must point to a migrated test database")
	}
	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	cases := []struct {
		name, audience                                              string
		seats, shipments, packages, courier, fragile, storage       int
		recommended                                                 string
		gross, base, extra, with, net, price, baseLimit, extraLimit int64
		hintShipments                                               int
		hintNet                                                     int64
	}{
		{name: "start", audience: "b2c", seats: 1, shipments: 2, packages: 1, fragile: 1, recommended: "start",
			gross: 103000, base: 1500, extra: 4500, with: 99900, net: 3100, price: 2900, baseLimit: 1500, extraLimit: 4500},
		{name: "business", audience: "b2b", seats: 5, shipments: 45, packages: 8, courier: 4, recommended: "business",
			gross: 2578000, base: 74000, extra: 105000, with: 2524000, net: 54000, price: 125000, baseLimit: 74000, extraLimit: 176000},
		{name: "one shipment", audience: "b2c", seats: 1, shipments: 1, gross: 40000,
			base: 1500, with: 41400, net: -1400, price: 2900, baseLimit: 1500, extraLimit: 4500, hintShipments: 2, hintNet: 600},
		{name: "zero", audience: "b2c", seats: 1, with: 2900, net: -2900, price: 2900, baseLimit: 1500, extraLimit: 4500,
			hintShipments: 2, hintNet: 600},
		{name: "family seat", audience: "b2c", seats: 6, with: 20800, net: -20800, price: 20800, baseLimit: 11500, extraLimit: 30500},
		{name: "business seat", audience: "b2b", seats: 6, with: 145000, net: -145000, price: 145000, baseLimit: 85500, extraLimit: 194500},
		{name: "eight family members", audience: "b2c", seats: 8, with: 28600, net: -28600, price: 28600, baseLimit: 15500, extraLimit: 40500},
		{name: "tenth shipment is not special", audience: "b2b", seats: 5, shipments: 10, gross: 500000,
			base: 25000, with: 600000, net: -100000, price: 125000, baseLimit: 74000, extraLimit: 176000},
		{name: "eleventh shipment is special", audience: "b2b", seats: 5, shipments: 11, gross: 550000,
			base: 25000, extra: 3000, with: 647000, net: -97000, price: 125000, baseLimit: 74000, extraLimit: 176000},
		{name: "small positive net is recommended", audience: "b2c", seats: 1, packages: 0, shipments: 1, fragile: 1,
			gross: 52000, base: 1500, extra: 1500, with: 51900, net: 100, recommended: "start", price: 2900, baseLimit: 1500, extraLimit: 4500},
		{name: "premium", audience: "b2c", seats: 1, shipments: 6, courier: 1,
			gross: 265000, base: 4000, extra: 11000, with: 259900, net: 5100, recommended: "premium", price: 9900, baseLimit: 5500, extraLimit: 14500},
		{name: "family", audience: "b2c", seats: 1, shipments: 20, courier: 4,
			gross: 900000, base: 9500, extra: 21000, with: 886400, net: 13600, recommended: "family", price: 16900, baseLimit: 9500, extraLimit: 25500},
		{name: "extra employee extends promotion uses", audience: "b2b", seats: 6, shipments: 100, courier: 20,
			gross: 6200000, base: 85500, extra: 194500, with: 6065000, net: 135000, recommended: "business",
			price: 145000, baseLimit: 85500, extraLimit: 194500},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			values := map[string]*int{"shipping": &tc.shipments, "packaging": &tc.packages, "courier": &tc.courier,
				"fragile": &tc.fragile, "storage_extension": &tc.storage}
			basket, ok := (subscriptionInput{tc.audience, tc.seats, values}).basket()
			if !ok {
				t.Fatal("invalid fixture")
			}
			tariffs, err := loadSubscriptionTariffs(t.Context(), pool, tc.audience, tc.seats)
			if err != nil {
				t.Fatal(err)
			}
			result := compareSubscription(tariffs, basket, tc.seats)
			if result.Gross != tc.gross || result.Recommended != tc.recommended || len(result.Items) == 0 {
				t.Fatalf("gross or recommendation mismatch: %+v", result)
			}
			best := result.Items[0]
			for _, candidate := range result.Items {
				if candidate.Code == result.Recommended {
					best = candidate
				}
			}
			if best.Base != tc.base || best.Extra != tc.extra || best.Net != tc.net || best.WithSubscription != tc.with ||
				best.PriceKopecks != tc.price || best.BaseBudgetKopecks != tc.baseLimit || best.ExtraBudgetKopecks != tc.extraLimit {
				t.Fatalf("invalid savings or seat quote: %+v", best)
			}
			if tc.hintShipments != 0 {
				hint := findSubscriptionHint(tariffs, basket, tc.seats)
				if hint == nil || hint.Shipments != tc.hintShipments || hint.Name != "Старт" || hint.Net != tc.hintNet {
					t.Fatalf("invalid hint: %+v", hint)
				}
			}
		})
	}
}
