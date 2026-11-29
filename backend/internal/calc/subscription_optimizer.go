package calc

import (
	"cmp"
	"math/bits"
	"slices"

	"postcode-challenge/backend/internal/economy"
)

type discountPair struct{ base, extra int64 }

func (d discountPair) total() int64 { return d.base + d.extra }

type discountLine struct {
	bit                 uint
	quantity, promoUses int
	base, extra         int64
}

func optimizeSubscription(tariff tariffRules, basket []basketLine, quote economy.SeatQuote, extraSeats int) (discountPair, []string) {
	var categories []string
	for _, line := range basket {
		rule := tariff.services[line.Code]
		if rule.Category != "" && line.quantity > 0 && !slices.Contains(categories, rule.Category) {
			categories = append(categories, rule.Category)
		}
	}
	slices.Sort(categories)

	lines := make([]discountLine, 0, len(basket))
	for _, line := range basket {
		rule := tariff.services[line.Code]
		if line.quantity == 0 || rule.Category == "" {
			continue
		}
		index := slices.Index(categories, rule.Category)
		group := discountLine{bit: 1 << index, quantity: line.quantity}
		for _, offer := range rule.Offers {
			switch offer.Budget {
			case economy.Base:
				group.base = max(group.base, min(line.Price*offer.RateBPS/10000, line.Price, offer.OperationCapKopecks))
			case economy.Extra:
				// The catalog offers at most one fixed promotion for each service.
				group.extra = min(offer.FixedKopecks, line.Price, offer.OperationCapKopecks)
				group.promoUses = max(0, line.quantity-max(1, offer.FirstOperation)+1)
				if offer.MaxUses > 0 {
					group.promoUses = min(group.promoUses, offer.MaxUses+extraSeats*offer.ExtraSeatUses)
				}
			}
		}
		lines = append(lines, group)
	}

	var best discountPair
	var bestMask uint
	for mask := uint(0); mask < 1<<len(categories); mask++ {
		if bits.OnesCount(mask) > tariff.limit {
			continue
		}
		if candidate := optimizeCategories(lines, mask, quote); candidate.total() > best.total() ||
			candidate.total() == best.total() && candidate.base > best.base {
			best, bestMask = candidate, mask
		}
	}
	selected := make([]string, 0, tariff.limit)
	for index, category := range categories {
		if bestMask&(1<<index) != 0 {
			selected = append(selected, category)
		}
	}
	return best, selected
}

func optimizeCategories(lines []discountLine, mask uint, quote economy.SeatQuote) discountPair {
	maxBase, maxExtra := quote.BaseBudgetKopecks, quote.ExtraBudgetKopecks
	fixed := discountPair{}
	tradeoffs := make([]discountLine, 0, len(lines))
	for _, line := range lines {
		switch {
		case line.bit&mask == 0 || line.base == 0:
			fixed.extra += int64(line.promoUses) * line.extra
		case line.promoUses == 0 || line.extra == 0:
			fixed.base += int64(line.quantity) * line.base
		default:
			tradeoffs = append(tradeoffs, line)
		}
	}
	fixed.base, fixed.extra = min(fixed.base, maxBase), min(fixed.extra, maxExtra)
	slices.SortFunc(tradeoffs, func(a, b discountLine) int { return cmp.Compare(a.promoUses, b.promoUses) })
	frontier := []discountPair{fixed}
	for index, line := range tradeoffs {
		if frontier[0].base == maxBase && frontier[0].extra == maxExtra {
			return frontier[0]
		}
		next := make(map[int64]int64)
		var lastBest discountPair
		last := index == len(tradeoffs)-1
		for _, accumulated := range frontier {
			// More special uses after reaching the special limit can only reduce ordinary savings.
			needed := (maxExtra - accumulated.extra + line.extra - 1) / line.extra
			limit := min(line.promoUses, int(needed))
			// While ordinary savings stay capped, keep only the allocation with most special uses.
			first := 0
			if toFill := maxBase - accumulated.base; int64(line.quantity)*line.base >= toFill {
				first = min(limit, line.quantity-int((toFill+line.base-1)/line.base))
			}
			if last {
				// Between the ordinary cap and special cap the sum is linear.
				// Check the integer neighbors of both breakpoints.
				for _, uses := range [4]int{first, min(first+1, limit), max(first, limit-1), limit} {
					candidate := savingsAt(accumulated, line, uses, quote)
					if candidate.total() > lastBest.total() ||
						candidate.total() == lastBest.total() && candidate.base > lastBest.base {
						lastBest = candidate
					}
				}
				continue
			}
			for uses := first; uses <= limit; uses++ {
				candidate := savingsAt(accumulated, line, uses, quote)
				next[candidate.base] = max(next[candidate.base], candidate.extra)
			}
		}
		if last {
			return lastBest
		}
		// Keep only allocations for which no other allocation has at least as much in both budgets.
		frontier = frontier[:0]
		for base, extra := range next {
			frontier = append(frontier, discountPair{base, extra})
		}
		slices.SortFunc(frontier, func(a, b discountPair) int { return cmp.Compare(b.base, a.base) })
		highest := int64(-1)
		kept := frontier[:0]
		for _, candidate := range frontier {
			if candidate.extra > highest {
				kept = append(kept, candidate)
				highest = candidate.extra
			}
		}
		frontier = kept
	}

	return fixed
}

func savingsAt(accumulated discountPair, line discountLine, uses int, quote economy.SeatQuote) discountPair {
	return discountPair{
		min(quote.BaseBudgetKopecks, accumulated.base+int64(line.quantity-uses)*line.base),
		min(quote.ExtraBudgetKopecks, accumulated.extra+int64(uses)*line.extra),
	}
}
