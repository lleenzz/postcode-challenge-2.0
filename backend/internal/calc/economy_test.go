package calc

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"postcode-challenge/backend/internal/economy"
)

func TestForecastOptimizesCategoriesAndAppliesMargin(t *testing.T) {
	shipping := economy.Offer{Code: "shipping", Budget: economy.Base, RateBPS: 5000, OperationCapKopecks: 300}
	courier := economy.Offer{Code: "courier", Budget: economy.Extra, FixedKopecks: 250, OperationCapKopecks: 250,
		MarginKopecks: 600, IncrementalBPS: 5000, OperationCostKopecks: 49}
	tariff := tariffRules{code: "start", limit: 1, services: map[string]economy.ServiceRules{
		"shipping": {Category: "shipping", Offers: []economy.Offer{shipping}},
		"courier":  {Category: "courier", Offers: []economy.Offer{courier}},
	}}
	quote := economy.SeatQuote{PriceKopecks: 200, BaseBudgetKopecks: 200, ExtraBudgetKopecks: 250}
	operations := []plannedOperation{{"shipping", 1, 500, 100}, {"courier", 1, 500, 0}}

	result := forecastTariff(tariff, quote, operations)
	if result.Base != 0 || result.Extra != 250 || result.Net != 50 || result.Payback == nil || *result.Payback != 24 {
		t.Fatalf("profitable forecast = %+v", result)
	}

	courier.OperationCostKopecks++
	tariff.services["courier"] = economy.ServiceRules{Category: "courier", Offers: []economy.Offer{courier}}
	result = forecastTariff(tariff, quote, operations)
	if result.Base != 200 || result.Extra != 0 || result.Net != 0 || result.Categories[0] != "shipping" {
		t.Fatalf("forecast at margin threshold = %+v", result)
	}
	if got := forecastVerdict([]tariffForecast{result}, "start"); got.Verdict != "anti_sale" {
		t.Fatalf("verdict at break-even = %+v", got)
	}
}

func TestForecastPrefersCheaperProfitableTariff(t *testing.T) {
	items := []tariffForecast{
		{Code: "start", Net: 50, SeatQuote: economy.SeatQuote{PriceKopecks: 100}},
		{Code: "premium", Net: -1, SeatQuote: economy.SeatQuote{PriceKopecks: 200}},
		{Code: "family", Net: 70, SeatQuote: economy.SeatQuote{PriceKopecks: 300}},
	}
	got := forecastVerdict(items, "premium")
	if got.Verdict != "downgrade" || got.Recommended != "start" {
		t.Fatalf("got %+v", got)
	}
}

func TestEconomyForecastPostgres(t *testing.T) {
	dsn := os.Getenv("AUTH_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("AUTH_TEST_DATABASE_URL must point to a migrated test database")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	items, err := estimateEconomy(ctx, pool, economyInput{Mode: "family", Seats: 7, Operations: []plannedOperation{
		{"shipping", 100, 50000, 10000}, {"courier", 100, 20000, 0},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].PriceKopecks != 24700 || items[0].Base != 13500 || items[0].Extra != 35500 {
		t.Fatalf("family forecast = %+v", items)
	}
}

func TestLayer1Estimate(t *testing.T) {
	limit := 6
	input := layer1Input{Visits: 11, Parcels: 6, CourierCallPrice: 20000}
	rules := layer1Rules{fastTrackLimit: &limit, minutesPerVisit: 3, parcelsPerCall: 5, source: "fixture"}
	customer := estimateLayer1("b2c", input, rules)
	if customer.VisitMinutes != 18 || customer.EmployeeMinutes != 0 || customer.CourierCallsAvoided != 4 ||
		customer.CourierEstimate != 80000 || !customer.IsAssumption {
		t.Fatalf("customer estimate = %+v", customer)
	}
	business := estimateLayer1("b2b", input, layer1Rules{minutesPerVisit: 3, parcelsPerCall: 1, source: "fixture"})
	if business.VisitMinutes != 0 || business.EmployeeMinutes != 33 || business.CourierCallsAvoided != 0 {
		t.Fatalf("business estimate = %+v", business)
	}
}
