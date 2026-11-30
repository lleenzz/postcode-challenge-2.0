package demand

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"regexp"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"postcode-challenge/backend/internal/auth"
)

const visitCookie = "__Host-postpremium-demand"

var visitPattern = regexp.MustCompile(`^[a-f0-9]{8}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{12}$`)

func Routes(r, admin chi.Router, pool *pgxpool.Pool) {
	s := Service{pool: pool}
	r.With(auth.LimitPublic(30, time.Minute), auth.ProtectMutation).Post("/demand/visit", s.visit)
	events := r.With(auth.LimitPublic(60, time.Minute), auth.ProtectMutation)
	events.Post("/demand/events", s.event)
	events.Post("/analytics/events", s.event)
	preorders := r.With(auth.LimitPublic(10, 10*time.Minute), auth.ProtectMutation)
	preorders.Post("/preorders", s.preorder)
	preorders.Post("/waitlist", s.preorder)
	analytics := r.With(auth.RequireRoles(pool, "platform_admin"))
	admin.Get("/demand", s.metrics)
	analytics.Get("/analytics/funnel", s.metrics)
	analytics.Get("/analytics/events/export", s.exportEvents)
}

func WithVisit(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if id := visitID(r); id != "" {
			r = r.WithContext(context.WithValue(r.Context(), visitKey{}, id))
		}
		next.ServeHTTP(w, r)
	})
}

func visitID(r *http.Request) string {
	cookie, err := r.Cookie(visitCookie)
	if err == nil && visitPattern.MatchString(cookie.Value) {
		return cookie.Value
	}
	return ""
}

func (s Service) visit(w http.ResponseWriter, r *http.Request) {
	var input struct {
		UTM map[string]string `json:"utm"`
	}
	if !decode(w, r, &input) {
		return
	}
	for key, value := range input.UTM {
		switch key {
		case "utm_source", "utm_medium", "utm_campaign", "utm_term", "utm_content":
			if tagPattern.MatchString(value) {
				continue
			}
		}
		fail(w, 400, "invalid_request", "Invalid campaign tag")
		return
	}
	if input.UTM == nil {
		input.UTM = map[string]string{}
	}
	info, id, err := s.startVisit(r.Context(), visitID(r), input.UTM)
	if err != nil {
		internal(w)
		return
	}
	if id != visitID(r) {
		http.SetCookie(w, &http.Cookie{Name: visitCookie, Value: id, Path: "/", HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode, MaxAge: 30 * 24 * 60 * 60})
	}
	write(w, 200, info)
}

func (s Service) event(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Event string `json:"event"`
		Plan  string `json:"plan_code"`
	}
	if !decode(w, r, &input) {
		return
	}
	switch input.Event {
	case "tariff_selected":
		input.Event = "plan_select"
	case "cta_checkout_click":
		input.Event = "cta_click"
	}
	switch input.Event {
	case "plan_select":
		if !planCode(input.Plan) {
			fail(w, 400, "invalid_request", "Select a supported plan")
			return
		}
	case "cta_click":
		if input.Plan != "" && !planCode(input.Plan) {
			fail(w, 400, "invalid_request", "Invalid plan")
			return
		}
	default:
		fail(w, 400, "invalid_request", "Invalid event")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 4*time.Second)
	defer cancel()
	if err := recordVisit(ctx, s.pool, visitID(r), input.Event, input.Plan); err != nil {
		internal(w)
		return
	}
	w.WriteHeader(204)
}

func (s Service) preorder(w http.ResponseWriter, r *http.Request) {
	var input preorder
	if !decode(w, r, &input) {
		return
	}
	err := s.savePreorder(r.Context(), visitID(r), input)
	switch {
	case errors.Is(err, errInput):
		fail(w, 400, "invalid_request", "Check contact, plan and consent")
	case err != nil:
		internal(w)
	default:
		w.WriteHeader(202)
	}
}

func RecordCalculation(ctx context.Context, pool *pgxpool.Pool, r *http.Request) {
	ctx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	// A metrics write must not prevent the visitor from receiving the calculation.
	_ = recordVisit(ctx, pool, visitID(r), "calc_used", "")
}

func decode(w http.ResponseWriter, r *http.Request, input any) bool {
	kind, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if kind != "application/json" {
		fail(w, 415, "invalid_content_type", "Expected application/json")
		return false
	}
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
	d.DisallowUnknownFields()
	if d.Decode(input) != nil || d.Decode(new(any)) != io.EOF {
		fail(w, 400, "invalid_request", "Invalid request body")
		return false
	}
	return true
}

func internal(w http.ResponseWriter) {
	fail(w, 500, "internal_error", "Request could not be completed")
}
func fail(w http.ResponseWriter, status int, code, message string) {
	write(w, status, map[string]any{"error": map[string]string{"code": code, "message": message}})
}
func write(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
