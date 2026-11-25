package payment

import "testing"

func TestCharge(t *testing.T) {
	for _, tc := range []struct{ token, first, second string }{
		{"tok_success", "success", "success"},
		{"tok_fail_insufficient_funds", "fail", "fail"},
		{"tok_fail_card_declined", "fail", "fail"},
		{"tok_pending", "pending", "success"},
		{"tok_pending_then_fail", "pending", "fail"},
		{"tok_fail_once_then_success", "fail", "success"},
		{"tok_timeout", "pending", "pending"},
		{"unknown", "fail", "fail"},
	} {
		t.Run(tc.token, func(t *testing.T) {
			for i, want := range []string{tc.first, tc.second} {
				got := (Mock{Attempt: i + 1}).Charge(t.Context(), 100, "RUB", tc.token, "key")
				if got.Status != want {
					t.Fatalf("attempt %d: %v", i+1, got)
				}
			}
		})
	}
}
