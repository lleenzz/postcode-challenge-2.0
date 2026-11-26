package calc

import "testing"

func TestForecastAppliesEachMonthsCap(t *testing.T) {
	capMinor := int64(1000)
	catalog := []Service{{Code: "shipping", Price: 1000}}
	plans := []Plan{{Code: "pro", Price: 300, Benefits: []Benefit{{Code: "shipping", Percent: 100, Cap: &capMinor}}}}
	quote := forecast(catalog, plans, [3]map[string]int{{"shipping": 3}, nil, {"shipping": 1}})
	got := quote.Plans[0]
	if got.Price != 3600 || got.Total != 8000 || got.Net != 4400 {
		t.Fatalf("unexpected forecast: %+v", got)
	}
}
