package calc

import "testing"

func ptr[T any](value T) *T { return &value }

func TestCalculate(t *testing.T) {
	catalog := []Service{{Code: "shipping_discount", Price: 50000}, {Code: "courier_discount", Price: 40000}}
	pro := Plan{Code: "pro", Name: "Про", Price: 14900, Benefits: []Benefit{
		{Code: "shipping_discount", Percent: 10, Cap: ptr(int64(15000))},
		{Code: "cashback_points", Percent: 3, Cap: ptr(int64(20000))},
		{Code: "courier_discount", Percent: 50, Cap: ptr(int64(40000)), Count: ptr(1)},
	}}
	ultra := Plan{Code: "ultra", Price: 39900, Benefits: []Benefit{
		{Code: "courier_discount", Percent: 100, Cap: ptr(int64(300000)), FreeCalls: ptr(3), AfterFree: ptr(30)},
	}}
	cases := []struct {
		name       string
		plan       Plan
		quantities map[string]int
		seats      int
		total, net int64
		threshold  int
	}{
		{"empty", pro, nil, 0, 0, -14900, 0},
		{"single shipment", pro, map[string]int{"shipping_discount": 1}, 0, 6500, -8400, 3},
		{"cap reached", pro, map[string]int{"shipping_discount": 3}, 0, 19500, 4600, 1},
		{"max quantity", pro, map[string]int{"shipping_discount": MaxQuantity}, 0, 35000, 20100, 1},
		{"count limit", pro, map[string]int{"courier_discount": 2}, 0, 22400, 7500, 1},
		{"courier tiers", ultra, map[string]int{"courier_discount": 4}, 0, 132000, 92100, 1},
		{"unreachable cap", Plan{Code: "business", Price: 100001, Benefits: []Benefit{{Code: "shipping_discount", Percent: 10, Cap: ptr(int64(100000))}}}, map[string]int{"shipping_discount": 100}, 0, 100000, -1, 0},
		{"extra seat", Plan{Code: "business", Price: 149000, SeatsIncluded: 5, ExtraSeatPrice: 25000}, nil, 6, 0, -174000, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			result := Calculate(catalog, []Plan{tc.plan}, tc.quantities, tc.seats)
			estimate := result.Plans[0]
			threshold := 0
			if estimate.BreakEven != nil {
				threshold = *estimate.BreakEven
			}
			if estimate.Total != tc.total || estimate.Net != tc.net || threshold != tc.threshold ||
				(result.Recommended != nil) != (tc.net > 0) || (estimate.Payback != nil) != (tc.net >= 0) {
				t.Fatalf("unexpected quote: %+v", estimate)
			}
		})
	}
}

func TestEconomics(t *testing.T) {
	plan := Plan{Code: "pro", Price: 14900, Benefits: []Benefit{{Percent: 10, Cap: ptr(int64(15000))}}}
	scenario := Scenario{Activation: 5000, AverageCheck: 50000, Frequency: 2, Churn: 500, CAC: 20000, Acquiring: 70, CPA: 10000, PartnerConversion: 1000, AtCap: 2000}
	row := Model(plan, scenario)
	if row.AcquiringCost != 104 || row.BenefitCost != 5500 || row.PartnerRevenue != 1000 ||
		row.Margin != 10296 || row.LTV != 205920 || row.LTVCAC != 10.30 {
		t.Fatalf("unexpected scenario: %+v", row)
	}
}

func TestRecommendHighestPositiveNet(t *testing.T) {
	catalog := []Service{{Code: "shipping_discount", Price: 50000}}
	plans := []Plan{
		{Code: "standard", Price: 2900, Benefits: []Benefit{{Code: "cashback_points", Percent: 1}}},
		{Code: "pro", Price: 14900, Benefits: []Benefit{{Code: "shipping_discount", Percent: 10, Cap: ptr(int64(15000))}, {Code: "cashback_points", Percent: 3}}},
		{Code: "ultra", Price: 39900, Benefits: []Benefit{{Code: "shipping_discount", Percent: 20, Cap: ptr(int64(50000))}, {Code: "cashback_points", Percent: 5}}},
	}
	cases := []struct {
		count int
		want  *string
	}{{0, nil}, {3, ptr("pro")}, {5, ptr("ultra")}}
	for _, tc := range cases {
		quote := Calculate(catalog, plans, map[string]int{"shipping_discount": tc.count}, 0)
		if tc.want == nil && quote.Recommended != nil || tc.want != nil && (quote.Recommended == nil || *quote.Recommended != *tc.want) {
			t.Fatalf("unexpected recommendation with %d shipments: %+v", tc.count, quote)
		}
	}
}
