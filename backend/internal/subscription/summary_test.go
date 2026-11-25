package subscription

import "testing"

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
