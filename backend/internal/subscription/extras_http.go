package subscription

import (
	"net/http"
	"regexp"

	"github.com/go-chi/chi/v5"
	"postcode-challenge/backend/internal/auth"
)

var receiptReference = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
var familyToken = regexp.MustCompile(`^[A-Z2-7]{26}$`)

func extraRoutes(r chi.Router, s *Service) {
	r.Get("/subscription/extras", func(w http.ResponseWriter, r *http.Request) {
		result, err := s.extras(r.Context(), auth.CustomerID(r.Context()))
		send(w, result, err)
	})
	r.Post("/subscription/extras/selection", func(w http.ResponseWriter, r *http.Request) {
		var input struct {
			Codes []string `json:"codes"`
		}
		if !decode(w, r, &input) {
			return
		}
		result, err := s.selectExtras(r.Context(), auth.CustomerID(r.Context()), input.Codes)
		send(w, result, err)
	})
	r.Post("/subscription/extras/redeem", func(w http.ResponseWriter, r *http.Request) {
		key, ok := idempotency(w, r)
		if !ok {
			return
		}
		var input struct {
			Code              string `json:"code"`
			DeliveryAvailable bool   `json:"delivery_available"`
		}
		if !decode(w, r, &input) {
			return
		}
		result, err := s.redeemExtra(r.Context(), auth.CustomerID(r.Context()), input.Code, key, input.DeliveryAvailable)
		send(w, result, err)
	})
	r.Get("/subscription/meeting", func(w http.ResponseWriter, r *http.Request) {
		result, err := s.meeting(r.Context(), auth.CustomerID(r.Context()), "")
		send(w, result, err)
	})
	r.Post("/subscription/meeting/receipts", func(w http.ResponseWriter, r *http.Request) {
		var input struct {
			Reference string `json:"reference"`
		}
		if !decode(w, r, &input) {
			return
		}
		if !receiptReference.MatchString(input.Reference) {
			send(w, failure(400, "INVALID_REQUEST", "Invalid demo receipt reference"), nil)
			return
		}
		result, err := s.meeting(r.Context(), auth.CustomerID(r.Context()), input.Reference)
		send(w, result, err)
	})
	familyRoutes(r, s)
}

func familyRoutes(r chi.Router, s *Service) {
	r.Get("/subscription/family", func(w http.ResponseWriter, r *http.Request) {
		result, err := s.family(r.Context(), auth.CustomerID(r.Context()), "", "", 0)
		send(w, result, err)
	})
	for _, action := range []string{"invite", "accept", "remove", "leave"} {
		r.Post("/subscription/family/"+action, func(w http.ResponseWriter, r *http.Request) {
			var input struct {
				Token  string `json:"token"`
				Member int64  `json:"member_id"`
			}
			if action == "accept" || action == "remove" {
				if !decode(w, r, &input) {
					return
				}
				if action == "accept" && !familyToken.MatchString(input.Token) || action == "remove" && input.Member < 1 {
					send(w, failure(400, "INVALID_REQUEST", "Invalid family request"), nil)
					return
				}
			} else if !empty(w, r) {
				return
			}
			result, err := s.family(r.Context(), auth.CustomerID(r.Context()), action, input.Token, input.Member)
			send(w, result, err)
		})
	}
}
