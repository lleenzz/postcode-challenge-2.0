package economy

import (
	"math"
	"testing"
)

func TestSelectDiscount(t *testing.T) {
	base := Offer{Code: "base", Budget: Base, RateBPS: 2000, OperationCapKopecks: 300}
	extra := Offer{Code: "extra", Budget: Extra, FixedKopecks: 180, OperationCapKopecks: 300,
		MarginKopecks: 402, IncrementalBPS: 5000, OperationCostKopecks: 21}
	profitable := extra
	profitable.MarginKopecks++
	earlier := base
	earlier.Code = "another"
	fullRate := Offer{Code: "full", Budget: Base, RateBPS: 10000, OperationCapKopecks: math.MaxInt64}
	tests := []struct {
		name                         string
		price, ordinary, base, extra int64
		offers                       []Offer
		want                         Discount
	}{
		{"rate after ordinary discount", 1000, 200, 300, 300, []Offer{base}, Discount{"base", Base, 160}},
		{"strictly zero contribution", 1000, 200, 300, 300, []Offer{extra, base}, Discount{"base", Base, 160}},
		{"positive fractional contribution", 1000, 200, 300, 300, []Offer{base, profitable}, Discount{"extra", Extra, 180}},
		{"remaining balances and tie", 1000, 200, 90, 90, []Offer{profitable, base}, Discount{"base", Base, 90}},
		{"economics use the actual capped discount", 1000, 200, 0, 90, []Offer{extra}, Discount{"extra", Extra, 90}},
		{"operation cap", 2000, 0, 400, 0, []Offer{base}, Discount{"base", Base, 300}},
		{"deterministic tie", 1000, 200, 300, 0, []Offer{base, earlier}, Discount{"another", Base, 160}},
		{"zero remaining", 1000, 0, 0, 0, []Offer{base, profitable}, Discount{}},
		{"no charge after ordinary discount", 1000, 1000, 300, 300, []Offer{base, profitable}, Discount{}},
		{"full int64 rate", math.MaxInt64, 0, math.MaxInt64, 0, []Offer{fullRate}, Discount{"full", Base, math.MaxInt64}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := SelectDiscount(tt.price, tt.ordinary, tt.base, tt.extra, tt.offers); got != tt.want {
				t.Fatalf("SelectDiscount() = %+v, want %+v", got, tt.want)
			}
		})
	}
}
