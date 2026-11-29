package economy

const MaxSeats = 10000

type SeatQuote struct {
	PriceKopecks       int64 `json:"price_kopecks"`
	BaseBudgetKopecks  int64 `json:"base_budget_kopecks"`
	ExtraBudgetKopecks int64 `json:"extra_budget_kopecks"`
}

type seatAmount struct{ initial, increment int64 }

type SeatPolicy struct {
	price, base, extra, cost seatAmount
	included                 int
	supportsExtra            bool
	netBPS, reserveBPS       int64
}

func (p SeatPolicy) ExtraSeats(seats int) int { return max(0, seats-p.included) }

func (p SeatPolicy) Quote(seats int) (SeatQuote, bool) {
	if seats < 1 || seats > MaxSeats || (seats > p.included && !p.supportsExtra) {
		return SeatQuote{}, false
	}
	count := int64(p.ExtraSeats(seats))
	// Bound totals before multiplying by basis points. These limits exceed prototype prices.
	const maxTotal = int64(1_000_000_000)
	total := func(initial, increment int64) int64 {
		if initial < 0 || initial > maxTotal || increment < 0 || increment > maxTotal ||
			(count > 0 && increment > (maxTotal-initial)/count) {
			return -1
		}
		return initial + count*increment
	}
	result := SeatQuote{
		PriceKopecks:       total(p.price.initial, p.price.increment),
		BaseBudgetKopecks:  total(p.base.initial, p.base.increment),
		ExtraBudgetKopecks: total(p.extra.initial, p.extra.increment),
	}
	cost := total(p.cost.initial, p.cost.increment)
	if result.PriceKopecks < 0 || result.BaseBudgetKopecks < 0 || result.ExtraBudgetKopecks < 0 ||
		cost < 0 || p.netBPS < 1 || p.netBPS > 10000 || p.reserveBPS < 0 || p.reserveBPS > 10000 {
		return SeatQuote{}, false
	}
	gross := result.PriceKopecks * p.netBPS
	net := gross / 10000
	afterReserve := gross * (10000 - p.reserveBPS) / 100000000
	if result.BaseBudgetKopecks >= net-cost || result.BaseBudgetKopecks > afterReserve-cost {
		return SeatQuote{}, false
	}
	return result, true
}

const SeatPolicyColumns = `price_kopecks, COALESCE(extra_seat_price_kopecks, 0),
       base_budget_kopecks, COALESCE(extra_seat_base_budget_kopecks, 0),
       extra_budget_kopecks, COALESCE(extra_seat_extra_budget_kopecks, 0),
       account_cost_kopecks, COALESCE(extra_seat_account_cost_kopecks, 0),
       included_seats, extra_seat_price_kopecks IS NOT NULL, net_revenue_bps, reserve_bps`

func (p *SeatPolicy) Destinations() []any {
	return []any{&p.price.initial, &p.price.increment, &p.base.initial, &p.base.increment,
		&p.extra.initial, &p.extra.increment, &p.cost.initial, &p.cost.increment,
		&p.included, &p.supportsExtra, &p.netBPS, &p.reserveBPS}
}
