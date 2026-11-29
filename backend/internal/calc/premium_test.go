package calc

import (
	"encoding/json"
	"testing"
)

func resultFor(t *testing.T, quote PremiumQuote, code string) PremiumResult {
	t.Helper()
	for _, plan := range quote.Plans {
		if plan.Code == code {
			return plan
		}
	}
	t.Fatalf("plan %q not found: %+v", code, quote.Plans)
	return PremiumResult{}
}

func TestCalculatePremiumControlExamples(t *testing.T) {
	t.Run("b2c start", func(t *testing.T) {
		plan := resultFor(t, CalculatePremium("b2c", 1, map[string]int{
			"shipping": 2, "packaging": 1, "protection": 1,
		}), "start")
		if plan.Without != 103000 || plan.Ordinary != 1500 || plan.Special != 4500 ||
			plan.WithSubscription != 99900 || plan.Net != 3100 {
			t.Fatalf("unexpected start calculation: %+v", plan)
		}
	})
	t.Run("b2b business", func(t *testing.T) {
		plan := resultFor(t, CalculatePremium("b2b", 5, map[string]int{
			"shipping": 45, "packaging": 8, "courier": 4,
		}), "business")
		if plan.Without != 2578000 || plan.Ordinary != 74000 || plan.Special != 105000 ||
			plan.WithSubscription != 2524000 || plan.Net != 54000 {
			t.Fatalf("unexpected business calculation: %+v", plan)
		}
	})
}

func TestCalculatePremiumSeatsAndRecommendation(t *testing.T) {
	family := resultFor(t, CalculatePremium("b2c", 6, map[string]int{}), "family")
	if family.Subscription != 20800 || family.Limits != (PremiumLimits{Ordinary: 11500, Special: 30500}) || family.ExtraPeople != 1 {
		t.Fatalf("unexpected family extra seat: %+v", family)
	}
	business := resultFor(t, CalculatePremium("b2b", 6, map[string]int{}), "business")
	if business.Subscription != 145000 || business.Limits != (PremiumLimits{Ordinary: 85500, Special: 194500}) || business.ExtraPeople != 1 {
		t.Fatalf("unexpected business extra seat: %+v", business)
	}
	largeFamily := resultFor(t, CalculatePremium("b2c", 8, map[string]int{}), "family")
	if largeFamily.ExtraPeople != 3 || largeFamily.Subscription != 28600 {
		t.Fatalf("family is incorrectly limited: %+v", largeFamily)
	}
	quote := CalculatePremium("b2c", 1, map[string]int{"shipping": 1})
	if quote.Recommended != nil {
		t.Fatalf("unprofitable subscription recommended: %+v", quote)
	}
	if hint := PremiumHint("b2c", 1, map[string]int{"shipping": 1}); hint != "Если вы и так планируете отправить 2 посылки за месяц, с тарифом «Старт» сможете сэкономить 6 ₽." {
		t.Fatalf("unexpected dynamic hint: %q", hint)
	}
}

func TestPremiumLimitsAndNoDoubleDiscount(t *testing.T) {
	quote := CalculatePremium("b2c", 1, map[string]int{"shipping": 1, "packaging": 1})
	plan := resultFor(t, quote, "start")
	// The single shipment cannot receive the repeat-offer discount. The normal
	// pool applies only once and its final discount is partial (15 instead of 20 ₽).
	if plan.Ordinary != 1500 || plan.Special != 1000 || plan.Ordinary+plan.Special != 2500 {
		t.Fatalf("ordinary/special discounts overlap or ignore the limit: %+v", plan)
	}
	if plan.Ordinary > plan.Limits.Ordinary || plan.Special > plan.Limits.Special {
		t.Fatalf("budget limit exceeded: %+v", plan)
	}
}

func TestRecommendPremiumPrefersCheaperPlanOnEqualNet(t *testing.T) {
	best := recommendPremium([]PremiumResult{
		{Code: "premium", Name: "Премиум", Subscription: 9900, Net: 500},
		{Code: "start", Name: "Старт", Subscription: 2900, Net: 500},
		{Code: "family", Name: "Семья", Subscription: 16900, Net: 0},
	})
	if best == nil || best.Code != "start" {
		t.Fatalf("cheaper plan must win an equal positive net: %+v", best)
	}
}

func TestPremiumQuoteSerializesEmptyCollectionsAsArrays(t *testing.T) {
	payload, err := json.Marshal(CalculatePremium("b2c", 1, map[string]int{}))
	if err != nil {
		t.Fatal(err)
	}
	var response struct {
		Plans       []struct{ Categories []string `json:"categories"` } `json:"plans"`
		Recommended *string                                    `json:"recommended_plan"`
	}
	if err := json.Unmarshal(payload, &response); err != nil {
		t.Fatal(err)
	}
	if response.Plans == nil || len(response.Plans) == 0 {
		t.Fatalf("plans must be a non-empty JSON array: %s", payload)
	}
	for _, plan := range response.Plans {
		if plan.Categories == nil {
			t.Fatalf("categories must be a JSON array, not null: %s", payload)
		}
	}
	if response.Recommended != nil {
		t.Fatalf("no-input quote must have no recommendation: %s", payload)
	}
}
