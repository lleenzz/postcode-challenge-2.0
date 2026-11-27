package economy

import "testing"

func TestSeatQuote(t *testing.T) {
	family := SeatPolicy{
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
		policy SeatPolicy
		seats  int
		want   SeatQuote
		ok     bool
	}{
		{"included seats", family, 2, SeatQuote{16900, 9500, 25500}, true},
		{"two additional seats", family, 7, SeatQuote{24700, 13300, 35700}, true},
		{"reserve exceeded", unsafe, 6, SeatQuote{}, false},
		{"extra seats disabled", solo, 6, SeatQuote{}, false},
		{"invalid count", family, 0, SeatQuote{}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := tc.policy.Quote(tc.seats)
			if got != tc.want || ok != tc.ok {
				t.Fatalf("quote = (%+v, %v), want (%+v, %v)", got, ok, tc.want, tc.ok)
			}
		})
	}
}
