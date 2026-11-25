package payment

import "context"

type Result struct {
	Status  string
	Decline string
}

type PaymentGateway interface {
	Charge(ctx context.Context, amount int64, currency, token, idempotencyKey string) Result
}

// Mock is constructed for a particular processing attempt. No external I/O occurs.
type Mock struct{ Attempt int }

func ValidToken(token string) bool {
	switch token {
	case "tok_success", "tok_fail_insufficient_funds", "tok_fail_card_declined", "tok_pending", "tok_pending_then_fail", "tok_fail_once_then_success", "tok_timeout":
		return true
	}
	return false
}

func (m Mock) Charge(ctx context.Context, amount int64, currency, token, key string) Result {
	if ctx.Err() != nil || amount < 0 || currency != "RUB" || key == "" || !ValidToken(token) {
		return Result{"fail", "invalid_request"}
	}
	switch token {
	case "tok_fail_insufficient_funds":
		return Result{"fail", "insufficient_funds"}
	case "tok_fail_card_declined":
		return Result{"fail", "card_declined"}
	case "tok_timeout":
		return Result{Status: "pending"}
	case "tok_pending", "tok_pending_then_fail":
		if m.Attempt == 1 {
			return Result{Status: "pending"}
		}
		if token == "tok_pending_then_fail" {
			return Result{"fail", "card_declined"}
		}
	case "tok_fail_once_then_success":
		if m.Attempt == 1 {
			return Result{"fail", "insufficient_funds"}
		}
	}
	return Result{Status: "success"}
}
