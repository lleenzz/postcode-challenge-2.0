package subscription

import (
	"fmt"
	"testing"
)

func TestSummaryPostgres(t *testing.T) {
	f := setup(t)
	if got := f.want("GET", "/subscription/summary", "", nil, 200)["subscription"]; got != nil {
		t.Fatalf("unexpected subscription: %v", got)
	}
	created := f.want("POST", "/subscription", "summary-purchase", f.purchase("tok_success", false), 201)
	summary := f.want("GET", "/subscription/summary", "", nil, 200)
	price := created["price_minor_snapshot"].(float64)
	if summary["saved_minor"] != float64(0) || summary["net_minor"] != -price {
		t.Fatalf("unexpected savings: %v", summary)
	}
}

func TestSummaryCashbackPostgres(t *testing.T) {
	f := setup(t)
	f.want("POST", "/subscription", "summary-purchase", f.purchase("tok_success", false), 201)
	f.want("POST", "/cashback/orders", "shipping", cashbackInput{Service: "shipping", Quantity: 3}, 201)
	order := f.want("POST", "/cashback/orders", "packaging", cashbackInput{Service: "packaging", Quantity: 1, Spend: 3000}, 201)
	summary := f.want("GET", "/subscription/summary", "", nil, 200)
	if summary["spent_points_minor"] != float64(3000) || summary["total_savings_minor"] != float64(3000) ||
		summary["net_savings_minor"] != float64(3000-f.price) || summary["points_balance_minor"] != float64(70) {
		t.Fatalf("unexpected savings after redemption: %v", summary)
	}

	f.want("POST", fmt.Sprintf("/cashback/orders/%.0f/refund", order["id"]), "refund", nil, 200)
	summary = f.want("GET", "/subscription/summary", "", nil, 200)
	if summary["total_savings_minor"] != float64(0) || summary["points_balance_minor"] != float64(3000) {
		t.Fatalf("unexpected savings after refund: %v", summary)
	}
}
