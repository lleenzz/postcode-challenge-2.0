package calc

import (
	"cmp"
	"fmt"
	"slices"
)

// PremiumService is a calculation-only service. Prices and discount rules live
// on the server so a browser cannot change the economic model.
type PremiumService struct {
	Code       string `json:"code"`
	Name       string `json:"name"`
	Price      int64  `json:"price_minor"`
	Assumption bool   `json:"is_assumption"`
	Source     string `json:"source"`
	AsOf       string `json:"as_of"`
}

type premiumPlan struct {
	Code, Name                         string
	Price, OrdinaryLimit, SpecialLimit int64
	CategoryLimit                      int
	IncludedPeople                     int
	ExtraPrice, ExtraOrdinary          int64
	ExtraSpecial                       int64
	ExtraRepeat, ExtraCourier          int
	SpecialUses                        map[string]int
}

type PremiumLimits struct {
	Ordinary int64 `json:"ordinary_limit_minor"`
	Special  int64 `json:"special_limit_minor"`
}

type PremiumResult struct {
	Code             string         `json:"code"`
	Name             string         `json:"name"`
	Categories       []string       `json:"categories"`
	Without          int64          `json:"without_subscription_minor"`
	Ordinary         int64          `json:"ordinary_savings_minor"`
	Special          int64          `json:"special_savings_minor"`
	Subscription     int64          `json:"subscription_price_minor"`
	WithSubscription int64          `json:"with_subscription_minor"`
	Net              int64          `json:"net_savings_minor"`
	ExtraPeople      int            `json:"extra_people"`
	ExtraPrice       int64          `json:"extra_price_minor"`
	Limits           PremiumLimits  `json:"limits"`
	SpecialUses      map[string]int `json:"special_uses"`
	IsAssumption     bool           `json:"is_assumption"`
}

type PremiumQuote struct {
	Plans       []PremiumResult `json:"plans"`
	Recommended *string         `json:"recommended_plan"`
	Explanation string          `json:"explanation"`
	Hint        string          `json:"hint,omitempty"`
}

var premiumServices = []PremiumService{
	{"shipping", "Отправление посылки", 40000, true, "Расчётный ориентир проекта «Почта Премиум»", "2026-11-29"},
	{"packaging", "Упаковка вместе с отправлением", 11000, true, "Расчётный ориентир проекта «Почта Премиум»", "2026-11-29"},
	{"storage", "Продление хранения (дни)", 1000, true, "Расчётный ориентир проекта «Почта Премиум»", "2026-11-29"},
	{"courier", "Доставка на дом", 25000, true, "Расчётный ориентир проекта «Почта Премиум»", "2026-11-29"},
	{"protection", "Отметка «Осторожно»", 12000, true, "Расчётный ориентир проекта «Почта Премиум»", "2026-11-29"},
	{"return", "Платная услуга возврата", 12200, true, "Расчётный ориентир проекта «Почта Премиум»", "2026-11-29"},
}

var premiumBusinessServices = []PremiumService{
	{"shipping", "Отправление посылки", 50000, true, "Расчётный ориентир проекта «Почта Премиум»", "2026-11-29"},
	{"packaging", "Упаковка вместе с отправлением", 11000, true, "Расчётный ориентир проекта «Почта Премиум»", "2026-11-29"},
	{"storage", "Продление хранения (дни)", 1000, true, "Расчётный ориентир проекта «Почта Премиум»", "2026-11-29"},
	{"courier", "Вызов курьера", 60000, true, "Расчётный ориентир проекта «Почта Премиум»", "2026-11-29"},
	{"protection", "Отметка «Осторожно»", 15000, true, "Расчётный ориентир проекта «Почта Премиум»", "2026-11-29"},
	{"return", "Платная услуга возврата", 12200, true, "Расчётный ориентир проекта «Почта Премиум»", "2026-11-29"},
}

func premiumPlans(audience string, people int) []premiumPlan {
	if audience == "b2b" {
		return []premiumPlan{{"business", "Бизнес", 125000, 74000, 176000, 3, 5, 20000, 11500, 18500, 5, 1, map[string]int{"shipping": 35, "courier": 15, "packaging": 20}}}
	}
	plans := []premiumPlan{
		{"start", "Старт", 2900, 1500, 4500, 1, 1, 0, 0, 0, 0, 0, map[string]int{"shipping": 1, "packaging": 1, "courier": 1, "protection": 1}},
		{"premium", "Премиум", 9900, 5500, 14500, 2, 1, 0, 0, 0, 0, 0, map[string]int{"shipping": 4, "packaging": 3, "courier": 2, "protection": 2}},
		{"family", "Семья", 16900, 9500, 25500, 3, 5, 3900, 2000, 5000, 1, 1, map[string]int{"shipping": 6, "packaging": 5, "courier": 3, "protection": 3}},
	}
	if people > 1 {
		return plans[2:]
	}
	return plans
}

func PremiumCatalog(audience string) []PremiumService {
	if audience == "b2b" {
		return premiumBusinessServices
	}
	return premiumServices
}

func premiumCategory(code string) string {
	switch code {
	case "shipping", "packaging":
		return "Отправления и упаковка"
	case "storage":
		return "Получение и хранение"
	case "courier":
		return "Курьер и доставка"
	default:
		return "Защита и возвраты"
	}
}

func ordinaryRate(code, audience string) int64 {
	if audience == "b2b" {
		switch code {
		case "shipping":
			return 5
		case "packaging":
			return 15
		case "storage":
			return 50
		case "courier":
			return 15
		case "protection":
			return 30
		default:
			return 20
		}
	}
	switch code {
	case "shipping":
		return 5
	case "packaging":
		return 30
	case "storage":
		return 50
	case "courier":
		return 20
	case "protection":
		return 30
	default:
		return 50
	}
}

func specialDiscount(code, audience string) int64 {
	if audience == "b2b" {
		switch code {
		case "shipping":
			return 3000
		case "courier":
			return 5000
		case "packaging":
			return 1000
		}
		return 0
	}
	switch code {
	case "shipping":
		return 2000
	case "packaging":
		return 1000
	case "courier":
		return 3000
	case "protection":
		return 1500
	}
	return 0
}

type premiumOperation struct{ ordinary, special int64 }

func capDiscount(limit, used, nominal int64) (int64, int64) {
	if used >= limit || nominal == 0 {
		return 0, used
	}
	amount := min(nominal, limit-used)
	return amount, used + amount
}

// optimizePremium first allocates the special pool, then replaces that
// allocation with an ordinary discount only where doing so increases the
// combined saving. That lets a small ordinary limit remain available for an
// operation without a special offer, rather than blindly applying specials
// first or ordinary discounts first.
func optimizePremium(operations []premiumOperation, ordinaryLimit, specialLimit int64) (int64, int64) {
	specialOps := make([]int, 0, len(operations))
	for i, op := range operations {
		if op.special > 0 {
			specialOps = append(specialOps, i)
		}
	}
	slices.SortFunc(specialOps, func(a, b int) int { return cmp.Compare(operations[b].special, operations[a].special) })
	specialApplied := make([]int64, len(operations))
	var ordinary, special int64
	for _, i := range specialOps {
		var saved int64
		saved, special = capDiscount(specialLimit, special, operations[i].special)
		specialApplied[i] = saved
	}
	ordinaryApplied := make([]bool, len(operations))
	for ordinary < ordinaryLimit {
		best, bestGain := -1, int64(0)
		for i, op := range operations {
			if ordinaryApplied[i] || op.ordinary == 0 {
				continue
			}
			gain := min(op.ordinary, ordinaryLimit-ordinary) - specialApplied[i]
			if gain > bestGain {
				best, bestGain = i, gain
			}
		}
		if best < 0 {
			break
		}
		ordinaryApplied[best] = true
		amount, updated := capDiscount(ordinaryLimit, ordinary, operations[best].ordinary)
		ordinary = updated
		special -= specialApplied[best]
		specialApplied[best] = 0
		if amount == 0 {
			break
		}
	}
	// Refill special capacity made free by a replacement. It never overlaps an
	// ordinary discount and preserves a partial final special discount.
	for _, i := range specialOps {
		if ordinaryApplied[i] || specialApplied[i] > 0 {
			continue
		}
		amount, updated := capDiscount(specialLimit, special, operations[i].special)
		special = updated
		specialApplied[i] = amount
	}
	return ordinary, special
}

func quotePremiumPlan(plan premiumPlan, audience string, people int, quantities map[string]int) PremiumResult {
	extraPeople := max(0, people-plan.IncludedPeople)
	price := plan.Price + int64(extraPeople)*plan.ExtraPrice
	ordinaryLimit := plan.OrdinaryLimit + int64(extraPeople)*plan.ExtraOrdinary
	specialLimit := plan.SpecialLimit + int64(extraPeople)*plan.ExtraSpecial
	services := PremiumCatalog(audience)
	prices := make(map[string]int64, len(services))
	var without int64
	for _, service := range services {
		prices[service.Code] = service.Price
		without += int64(quantities[service.Code]) * service.Price
	}
	categorySet := map[string]struct{}{}
	for _, service := range services {
		if quantities[service.Code] > 0 {
			categorySet[premiumCategory(service.Code)] = struct{}{}
		}
	}
	categories := make([]string, 0, len(categorySet))
	for category := range categorySet {
		categories = append(categories, category)
	}
	slices.Sort(categories)
	// Categories is part of the public JSON contract. Initialise it even when
	// there are no operations, so encoding/json returns [] rather than null.
	best := PremiumResult{Code: plan.Code, Name: plan.Name, Categories: []string{}, Without: without, Subscription: price, Net: -price, ExtraPeople: extraPeople, ExtraPrice: int64(extraPeople) * plan.ExtraPrice, Limits: PremiumLimits{ordinaryLimit, specialLimit}, SpecialUses: map[string]int{}, IsAssumption: true}
	for mask := 0; mask < 1<<len(categories); mask++ {
		if bits := bitsOnes(mask); bits > plan.CategoryLimit {
			continue
		}
		selected := make(map[string]bool, len(categories))
		chosen := make([]string, 0, plan.CategoryLimit)
		for i, category := range categories {
			if mask&(1<<i) != 0 {
				selected[category] = true
				chosen = append(chosen, category)
			}
		}
		operations := make([]premiumOperation, 0)
		for code, quantity := range quantities {
			for n := 0; n < quantity; n++ {
				ordinary := int64(0)
				if selected[premiumCategory(code)] {
					ordinary = prices[code] * ordinaryRate(code, audience) / 100
				}
				special := int64(0)
				threshold := 0
				if code == "shipping" {
					if audience == "b2b" {
						threshold = 10
					} else {
						threshold = 1
					}
				}
				if n >= threshold {
					special = specialDiscount(code, audience)
				}
				if allowed := plan.SpecialUses[code] + extraSpecialUses(plan, code, extraPeople); n >= threshold+allowed {
					special = 0
				}
				operations = append(operations, premiumOperation{ordinary, special})
			}
		}
		ordinary, special := optimizePremium(operations, ordinaryLimit, specialLimit)
		net := ordinary + special - price
		if net > best.Net || (net == best.Net && price < best.Subscription) {
			best.Categories, best.Ordinary, best.Special, best.Net = chosen, ordinary, special, net
		}
	}
	best.WithSubscription = without - best.Ordinary - best.Special + price
	for code, count := range plan.SpecialUses {
		best.SpecialUses[code] = count + extraSpecialUses(plan, code, extraPeople)
	}
	return best
}

func extraSpecialUses(plan premiumPlan, code string, extraPeople int) int {
	if extraPeople == 0 {
		return 0
	}
	if plan.Code == "family" && (code == "shipping" || code == "courier") {
		return extraPeople
	}
	if plan.Code == "business" && ((code == "shipping" && plan.ExtraRepeat > 0) || (code == "courier" && plan.ExtraCourier > 0)) {
		if code == "shipping" {
			return extraPeople * plan.ExtraRepeat
		}
		return extraPeople * plan.ExtraCourier
	}
	return 0
}

func bitsOnes(mask int) int {
	count := 0
	for mask > 0 {
		count += mask & 1
		mask >>= 1
	}
	return count
}

func CalculatePremium(audience string, people int, quantities map[string]int) PremiumQuote {
	plans := premiumPlans(audience, people)
	results := make([]PremiumResult, 0, len(plans))
	for _, plan := range plans {
		results = append(results, quotePremiumPlan(plan, audience, people, quantities))
	}
	quote := PremiumQuote{Plans: results, Explanation: "При указанном объёме ни один тариф не даёт положительной чистой экономии."}
	if best := recommendPremium(results); best != nil {
		quote.Recommended = &best.Code
		quote.Explanation = fmt.Sprintf("Максимальная чистая экономия — с тарифом «%s».", best.Name)
	}
	return quote
}

func recommendPremium(plans []PremiumResult) *PremiumResult {
	var best *PremiumResult
	for i := range plans {
		plan := &plans[i]
		if plan.Net <= 0 || best != nil && (plan.Net < best.Net || plan.Net == best.Net && plan.Subscription >= best.Subscription) {
			continue
		}
		best = plan
	}
	return best
}

func planByCode(plans []PremiumResult, code string) PremiumResult {
	for _, plan := range plans {
		if plan.Code == code {
			return plan
		}
	}
	return PremiumResult{}
}

func PremiumHint(audience string, people int, quantities map[string]int) string {
	if audience != "b2c" || CalculatePremium(audience, people, quantities).Recommended != nil {
		return ""
	}
	for added := 1; added <= 10; added++ {
		copy := mapsClone(quantities)
		copy["shipping"] += added
		quote := CalculatePremium(audience, people, copy)
		if quote.Recommended != nil {
			plan := planByCode(quote.Plans, *quote.Recommended)
			return fmt.Sprintf("Если вы и так планируете отправить %d посылки за месяц, с тарифом «%s» сможете сэкономить %d ₽.", copy["shipping"], plan.Name, plan.Net/100)
		}
	}
	return ""
}

func mapsClone(input map[string]int) map[string]int {
	out := make(map[string]int, len(input)+1)
	for key, value := range input {
		out[key] = value
	}
	return out
}
