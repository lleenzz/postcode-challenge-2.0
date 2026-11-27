package calc

import "testing"

func TestSeatQuote(t *testing.T) {
	family := seatPolicy{
		price: seatAmount{16900, 3900}, base: seatAmount{9500, 1900},
		extra: seatAmount{25500, 5100}, cost: seatAmount{1200, 240},
		included: 5, supportsExtra: true, netBPS: 8000, reserveBPS: 2000,
	}
	unsafe := family
	unsafe.base.increment = 2400
	solo := family
	solo.supportsExtra = false
	for _, tc := range []struct {
		name   string
		policy seatPolicy
		seats  int
		want   seatQuote
		ok     bool
	}{
		{"included seats", family, 2, seatQuote{16900, 9500, 25500}, true},
		{"two additional seats", family, 7, seatQuote{24700, 13300, 35700}, true},
		{"reserve exceeded", unsafe, 6, seatQuote{}, false},
		{"extra seats disabled", solo, 6, seatQuote{}, false},
		{"invalid count", family, 0, seatQuote{}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := tc.policy.quote(tc.seats)
			if got != tc.want || ok != tc.ok {
				t.Fatalf("quote = (%+v, %v), want (%+v, %v)", got, ok, tc.want, tc.ok)
			}
		})
	}
}
