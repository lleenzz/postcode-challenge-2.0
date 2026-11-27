package subscription

import (
	"encoding/json"
	"io"
	"mime"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"postcode-challenge/backend/internal/auth"
)

var validKey = regexp.MustCompile(`^[A-Za-z0-9_.-]{1,128}$`)

func Routes(r chi.Router, s *Service) {
	r.With(auth.LimitPublic(60, time.Minute)).Get("/demand/plans", func(w http.ResponseWriter, r *http.Request) {
		page, ok := pagination(r, "plans")
		if !ok {
			send(w, failure(400, "INVALID_REQUEST", "Invalid pagination"), nil)
			return
		}
		result, err := s.List(r.Context(), 0, "public_plans", page)
		send(w, result, err)
	})
	r.Group(func(r chi.Router) {
		r.Use(auth.RequireCustomer(s.Pool))
		cashbackRoutes(r, s)
		extraRoutes(r, s)
		categoryRoutes(r, s)
		r.Post("/subscription/budget/exchange", func(w http.ResponseWriter, r *http.Request) {
			if !empty(w, r) {
				return
			}
			result, err := s.exchangeUnusedBudget(r.Context(), auth.CustomerID(r.Context()))
			send(w, result, err)
		})
		r.Get("/subscription/summary", func(w http.ResponseWriter, r *http.Request) {
			result, err := s.summary(r.Context(), auth.CustomerID(r.Context()))
			send(w, result, err)
		})
		for path, kind := range map[string]string{"/plans": "plans", "/bonuses": "bonuses", "/usage": "usage", "/subscription/payments": "payments"} {
			r.Get(path, func(w http.ResponseWriter, r *http.Request) {
				page, ok := pagination(r, kind)
				if !ok {
					send(w, failure(400, "INVALID_REQUEST", "Invalid pagination or period"), nil)
					return
				}
				result, err := s.List(r.Context(), auth.CustomerID(r.Context()), kind, page)
				send(w, result, err)
			})
		}
		r.Get("/usage/export", exportHistory(s, "usage"))
		r.Get("/subscription/payments/export", exportHistory(s, "payments"))
		r.Post("/subscription", func(w http.ResponseWriter, r *http.Request) {
			key, ok := idempotency(w, r)
			if !ok {
				return
			}
			var p Purchase
			if !decode(w, r, &p) {
				return
			}
			result, err := s.Create(r.Context(), auth.CustomerID(r.Context()), key, p)
			send(w, result, err)
		})
		r.Post("/subscriptions/checkout", func(w http.ResponseWriter, r *http.Request) {
			key, ok := idempotency(w, r)
			if !ok {
				return
			}
			var input versionedPurchase
			if !decode(w, r, &input) {
				return
			}
			result, err := s.checkoutVersioned(r.Context(), auth.CustomerID(r.Context()), key, input)
			send(w, result, err)
		})
		r.Get("/subscriptions/company/{id}", func(w http.ResponseWriter, r *http.Request) {
			company, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
			if err != nil || company < 1 {
				send(w, failure(400, "INVALID_REQUEST", "Invalid company"), nil)
				return
			}
			result, err := s.companyTariff(r.Context(), auth.CustomerID(r.Context()), company)
			send(w, result, err)
		})
		r.Get("/subscription", actionHandler(s, "get"))
		r.Get("/subscription/plan/quote", func(w http.ResponseWriter, r *http.Request) {
			params := r.URL.Query()
			if len(params) != 1 || len(params["plan_code"]) != 1 {
				send(w, failure(400, "INVALID_REQUEST", "Provide one plan_code"), nil)
				return
			}
			change := PlanChange{Plan: params.Get("plan_code")}
			result, err := s.ChangePlan(r.Context(), auth.CustomerID(r.Context()), "", change, true)
			send(w, result, err)
		})
		r.Post("/subscription/plan", func(w http.ResponseWriter, r *http.Request) {
			key, ok := idempotency(w, r)
			if !ok {
				return
			}
			var change PlanChange
			if !decode(w, r, &change) {
				return
			}
			result, err := s.ChangePlan(r.Context(), auth.CustomerID(r.Context()), key, change, false)
			send(w, result, err)
		})

		for _, action := range []string{"pause", "resume", "cancel"} {
			r.Post("/subscription/"+action, actionHandler(s, action))
		}
		for _, verb := range []string{"activate", "use"} {
			r.Post("/bonuses/{id}/"+verb, func(w http.ResponseWriter, r *http.Request) {
				id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
				if err != nil || id < 1 {
					send(w, failure(400, "INVALID_REQUEST", "Invalid bonus ID"), nil)
					return
				}
				var key string
				var input struct {
					Quantity int   `json:"quantity"`
					Subtotal int64 `json:"subtotal_minor"`
				}
				if verb == "use" {
					var ok bool
					if key, ok = idempotency(w, r); !ok {
						return
					}
					if !decode(w, r, &input) {
						return
					}
					if input.Quantity < 1 || input.Quantity > 2147483647 || input.Subtotal < 0 || input.Subtotal > 1_000_000_000_000 {
						send(w, failure(400, "INVALID_REQUEST", "Invalid quantity or mock subtotal"), nil)
						return
					}
				} else if !empty(w, r) {
					return
				}
				result, err := s.Benefit(r.Context(), auth.CustomerID(r.Context()), id, verb == "use", key, input.Quantity, input.Subtotal)
				send(w, result, err)
			})
		}
	})
}

func actionHandler(s *Service, action string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var input struct {
			Days int `json:"days"`
		}
		if action == "pause" {
			if !decode(w, r, &input) {
				return
			}
		} else if action != "get" && !empty(w, r) {
			return
		}
		result, err := s.Action(r.Context(), auth.CustomerID(r.Context()), action, input.Days, r.Header.Get("Idempotency-Key"))
		send(w, result, err)
	}
}

func decode(w http.ResponseWriter, r *http.Request, input any) bool {
	kind, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || kind != "application/json" {
		send(w, failure(415, "INVALID_REQUEST", "Expected application/json"), nil)
		return false
	}
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
	d.DisallowUnknownFields()
	if d.Decode(input) != nil || d.Decode(new(any)) != io.EOF {
		send(w, failure(400, "INVALID_REQUEST", "Invalid request body"), nil)
		return false
	}
	return true
}
func empty(w http.ResponseWriter, r *http.Request) bool {
	if r.ContentLength == 0 {
		return true
	}
	var input struct{}
	return decode(w, r, &input)
}
func idempotency(w http.ResponseWriter, r *http.Request) (string, bool) {
	key := r.Header.Get("Idempotency-Key")
	if key == "" {
		send(w, failure(400, "IDEMPOTENCY_KEY_REQUIRED", "Provide Idempotency-Key"), nil)
		return "", false
	}
	if !validKey.MatchString(key) {
		send(w, failure(400, "INVALID_REQUEST", "Invalid idempotency key"), nil)
		return "", false
	}
	return key, true
}
func pagination(r *http.Request, kind string) (Page, bool) {
	page := Page{Limit: 20}
	for k, v := range r.URL.Query() {
		if len(v) != 1 || strings.TrimSpace(v[0]) == "" {
			return page, false
		}
		switch k {
		case "limit", "offset":
			n, err := strconv.ParseInt(v[0], 10, 32)
			if err != nil || n < 0 {
				return page, false
			}
			if k == "limit" {
				if n < 1 || n > 100 {
					return page, false
				}
				page.Limit = int(n)
			} else {
				page.Offset = int(n)
			}
		case "from", "to":
			t, err := time.Parse(time.RFC3339, v[0])
			if err != nil || (kind != "usage" && kind != "payments") {
				return page, false
			}
			if k == "from" {
				page.From = &t
			} else {
				page.To = &t
			}
		case "status":
			if kind != "payments" || (v[0] != "success" && v[0] != "fail" && v[0] != "pending") {
				return page, false
			}
			page.Status = v[0]
		case "bonus_code":
			if kind != "usage" || !validKey.MatchString(v[0]) {
				return page, false
			}
			page.BonusCode = v[0]
		default:
			return page, false
		}
	}
	return page, page.From == nil || page.To == nil || page.From.Before(*page.To)
}
func send(w http.ResponseWriter, res Result, err error) {
	if err != nil {
		res = failure(500, "internal_error", "Request could not be completed")
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(res.Code)
	_, _ = w.Write(res.Body)
}
