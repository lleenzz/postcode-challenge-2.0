package economy

// Budget identifies the balance from which a premium discount is funded.
type Budget string

const (
	Base  Budget = "base"
	Extra Budget = "extra"
)

const basisPoints = int64(10_000)

type Offer struct {
	FirstOperation, MaxUses, ExtraSeatUses int
	Code                                   string
	Budget                                 Budget
	FixedKopecks                           int64
	RateBPS                                int64
	OperationCapKopecks                    int64
	MarginKopecks                          int64
	IncrementalBPS                         int64
	OperationCostKopecks                   int64
}

type Discount struct {
	OfferCode string
	Budget    Budget
	Kopecks   int64
}

// Eligible applies the current-period promotion thresholds before comparing prices.
func (o Offer) Eligible(operation, used, extraSeats int, categorySelected, withShipment bool) bool {
	if o.Budget == Base {
		return categorySelected
	}
	return operation >= o.FirstOperation &&
		(o.MaxUses == 0 || used < o.MaxUses+extraSeats*o.ExtraSeatUses) &&
		(o.Code != "shipment_packaging" || withShipment)
}

// SelectDiscount evaluates each candidate against the same price after the ordinary
// discount and returns at most one premium discount. Equal amounts favor the base
// budget, then the lowest offer code for a deterministic result.
func SelectDiscount(price, ordinaryDiscount, baseRemaining, extraRemaining int64, offers []Offer) Discount {
	var best Discount
	if price <= 0 || ordinaryDiscount < 0 || ordinaryDiscount >= price {
		return best
	}
	netPrice := price - ordinaryDiscount
	for _, offer := range offers {
		remaining := baseRemaining
		switch offer.Budget {
		case Base:
		case Extra:
			remaining = extraRemaining
		default:
			continue
		}
		amount := offer.amount(netPrice, remaining)
		if amount <= 0 || (offer.Budget == Extra && !offer.contributes(amount)) {
			continue
		}
		if amount > best.Kopecks || (amount == best.Kopecks && prefer(offer, best)) {
			best = Discount{OfferCode: offer.Code, Budget: offer.Budget, Kopecks: amount}
		}
	}
	return best
}

func prefer(offer Offer, current Discount) bool {
	if offer.Budget != current.Budget {
		return offer.Budget == Base
	}
	return offer.Code < current.OfferCode
}

func (o Offer) amount(netPrice, remaining int64) int64 {
	if o.Code == "" || o.OperationCapKopecks <= 0 || o.FixedKopecks < 0 ||
		o.RateBPS < 0 || o.RateBPS > basisPoints || (o.FixedKopecks > 0 && o.RateBPS > 0) {
		return 0
	}
	amount := o.FixedKopecks
	if o.RateBPS > 0 {
		amount, _ = scale(netPrice, o.RateBPS)
	}
	return min(amount, netPrice, o.OperationCapKopecks, remaining)
}

func (o Offer) contributes(discount int64) bool {
	if o.IncrementalBPS < 0 || o.IncrementalBPS > basisPoints ||
		o.MarginKopecks <= 0 || o.OperationCostKopecks < 0 {
		return false
	}
	whole, remainder := scale(o.MarginKopecks, o.IncrementalBPS)
	if whole < discount {
		return false
	}
	available := whole - discount
	return available > o.OperationCostKopecks || (available == o.OperationCostKopecks && remainder > 0)
}

// Split before multiplication to keep the computation safe for int64 monetary amounts.
func scale(value, bps int64) (whole, remainder int64) {
	fraction := value % basisPoints * bps
	return value/basisPoints*bps + fraction/basisPoints, fraction % basisPoints
}
