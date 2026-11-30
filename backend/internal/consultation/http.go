package consultation

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog"
	"postcode-challenge/backend/internal/auth"
	"postcode-challenge/backend/internal/subscription"
)

//go:embed rules.json
var knowledge []byte

type source struct {
	ID      string `json:"id"`
	Version string `json:"version"`
	Title   string `json:"title"`
	URL     string `json:"url"`
}

type rule struct {
	source
	Keywords      []string `json:"keywords"`
	Text          string   `json:"text"`
	Audience      string   `json:"audience"`
	Plan          string   `json:"plan"`
	EffectiveFrom string   `json:"effective_from"`
	EffectiveTo   string   `json:"effective_to"`
}

type answer struct {
	Plans     []string `json:"plans,omitempty"`
	Kind      string   `json:"kind"`
	Text      string   `json:"text"`
	Sources   []source `json:"sources"`
	Topic     string   `json:"topic,omitempty"`
	Operation int64    `json:"operation_id,omitempty"`
	Service   string   `json:"service,omitempty"`
	Annual    bool     `json:"annual,omitempty"`
	Plan      string   `json:"plan,omitempty"`
}

func Routes(r chi.Router, pool *pgxpool.Pool, domain *subscription.Service, providerEnabled bool, log zerolog.Logger) error {
	var rules []rule
	if err := json.Unmarshal(knowledge, &rules); err != nil {
		return fmt.Errorf("load consultation rules: %w", err)
	}
	var provider func([]rule) classifyIntent
	if providerEnabled {
		provider = newClassifier(log)
	}
	service := scenarios{pool: pool, personal: domain}
	handler := endpoint(auth.RequireCustomer(pool), func(ctx context.Context, input request) (answer, error) {
		var classify classifyIntent
		if provider != nil {
			audience, plan, on := ruleContext(input, time.Now())
			classify = provider(applicableRules(rules, audience, plan, on))
		}
		return service.respond(ctx, rules, classify, input)
	})
	r.With(auth.LimitPublic(30, time.Minute), auth.ProtectMutation).Post("/consultation", handler)
	return nil
}

type request struct {
	PreviousPlans   []string `json:"previous_plans,omitempty"`
	Question        string   `json:"question"`
	Context         string   `json:"context"`
	Company         int64    `json:"company_id,omitempty"`
	Previous        string   `json:"previous_topic,omitempty"`
	PreviousService string   `json:"previous_service,omitempty"`
	PreviousAnnual  bool     `json:"previous_annual,omitempty"`
	PreviousPlan    string   `json:"previous_plan,omitempty"`
}

type requestKey struct{}

func endpoint(requireCustomer func(http.Handler) http.Handler, resolve func(context.Context, request) (answer, error)) http.HandlerFunc {
	send := func(w http.ResponseWriter, status int, value any) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(value)
	}
	invalid := func(w http.ResponseWriter, status int, code, message string) {
		send(w, status, map[string]any{"error": map[string]string{"code": code, "message": message}})
	}
	respond := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		input, _ := r.Context().Value(requestKey{}).(request)
		result, err := resolve(r.Context(), input)
		if err != nil {
			invalid(w, 500, "internal_error", "Consultation data is unavailable")
			return
		}
		send(w, 200, result)
	})
	privateHandler := requireCustomer(respond)
	return func(w http.ResponseWriter, r *http.Request) {
		var input request
		media, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if media != "application/json" {
			invalid(w, 415, "invalid_content_type", "Expected JSON request")
			return
		}
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192))
		decoder.DisallowUnknownFields()
		if decoder.Decode(&input) != nil || decoder.Decode(new(any)) != io.EOF {
			invalid(w, 400, "invalid_request", "Invalid consultation request")
			return
		}
		input.Question = strings.TrimSpace(input.Question)
		if input.Question == "" || utf8.RuneCountInString(input.Question) > 1000 {
			invalid(w, 400, "invalid_request", "Invalid question length")
			return
		}
		if !validPreviousPlans(input) || input.Company < 0 || input.Company != 0 && input.Context != "business" ||
			!validTopic(input.Previous) || input.PreviousAnnual && input.Previous != "calculator" && input.Previous != "price" ||
			input.PreviousPlan != "" && ((input.Previous != "price" && !input.PreviousAnnual) || !validQuotePlan(input.PreviousPlan)) ||
			input.PreviousService != "" && (input.Previous != "calculator" || serviceCode[input.PreviousService] == "") {
			invalid(w, 400, "invalid_request", "Invalid consultation context")
			return
		}
		r = r.WithContext(context.WithValue(r.Context(), requestKey{}, input))
		switch input.Context {
		case "public":
			respond.ServeHTTP(w, r)
		case "personal", "business":
			privateHandler.ServeHTTP(w, r)
		default:
			invalid(w, 400, "invalid_request", "Invalid consultation context")
		}
	}
}

func interpret(ctx context.Context, provider classifyIntent, input request) (classification, string, *answer) {
	text, withoutIDs := classifierText(input.Question)
	if text == "" && withoutIDs != input.Question && strings.TrimSpace(withoutIDs) == "" &&
		(input.Previous != "calculator" || input.PreviousService == "") {
		result := replyTo("clarification", "Переформулируйте вопрос без персональных данных и номеров операций.", "", "", "", "")
		return classification{}, withoutIDs, &result
	}
	q := strings.ToLower(input.Question)
	var model classification
	if input.Previous == "price" {
		followup := strings.Trim(strings.TrimPrefix(q, "а "), " ?!.«»")
		switch followup {
		case "за год", "на год", "в год":
			return classification{Intent: "price", Plan: input.PreviousPlan, Period: "year"}, withoutIDs, nil
		case "за месяц", "на месяц", "в месяц":
			return classification{Intent: "price", Plan: input.PreviousPlan, Period: "month"}, withoutIDs, nil
		}
		if len(strings.Fields(followup)) == 1 {
			for code := range comparisonPlans(followup) {
				period := "month"
				if input.PreviousAnnual {
					period = "year"
				}
				return classification{Intent: "price", Plan: code, Period: period}, withoutIDs, nil
			}
		}
	}
	if calculatorContinuation(input, q) {
		return classification{Intent: "calculator"}, withoutIDs, nil
	}
	if calculatorVolumeOnly(q) {
		result := outsideScope()
		return classification{Intent: "off_topic"}, withoutIDs, &result
	}
	if externalContext(text) || outsideProduct(q) {
		result := outsideScope()
		return classification{Intent: "off_topic"}, withoutIDs, &result
	}
	if periodFollowup.MatchString(q) {
		switch input.Previous {
		case "report", "operations", "invoices", "points", "benefits":
			model.Intent = input.Previous
		default:
			model.Intent = "unclear"
		}
		return model, withoutIDs, nil
	}
	if provider != nil && text != "" {
		model = provider(ctx, text)
	}
	model.FromModel = model.Intent != ""
	if !model.FromModel {
		model.Intent = localIntent(input, q)
		if model.Intent == "" && provider != nil && text != "" {
			model.Intent = "unclear"
		}
	}

	if model.Intent == "off_topic" {
		model.Intent = "off_topic"
		result := outsideScope()
		return model, withoutIDs, &result
	}
	if !has(q, " не ", " или ", " вместо ") {
		switch {
		case (input.Context == "public" || model.Intent == "benefits" || model.Intent == "account") &&
			localIntent(input, q) == "benefits_rules":
			model.Intent, model.Detail = "benefits_rules", ""
		case has(q, "отменить пауз", "снять пауз") && has(q, "подпис"):
			model.Intent, model.Detail = "pause", "resume"
		case (model.Intent == "points" || model.Intent == "points_expiry" || model.Intent == "points_rules") && pointExpiryQuestion(q):
			if personalQuestion(q) {
				model.Intent, model.Detail = "points", "next_expiry"
			} else {
				model.Intent, model.Detail = "points_rules", "expiry_rule"
			}
		}
	}
	if model.Intent == "points_expiry" || model.Intent == "points" && missingPointsExpiryDetail(model, q) {
		model.Detail = "next_expiry"
	}
	model.Intent = intentForDetail(model.Intent, model.Detail)
	return model, withoutIDs + " " + text, nil
}

func outsideScope() answer {
	return replyTo("out_of_scope", "Я помогаю с приложением «Почта Премиум». Могу подсказать по подписке, калькулятору выгоды и работе кабинетов. Задайте вопрос об одном из этих разделов.", "", "", "", "")
}

func resolveConsultation(rules []rule, model classification, query, scope string) answer {
	switch model.Intent {
	case "account", "points", "benefits", "report", "operations", "invoices", "limits":
		if scope == "personal" && (model.Intent == "points" || model.Intent == "benefits") {
			return answer{Topic: model.Intent}
		}
		return accountAnswer(scope)
	case "unclear":
		return replyTo("clarification", "Уточните, пожалуйста, что вы хотите узнать или сделать в «Почте Премиум»?", "", "", "", "")
	}
	fragment := factFragment(model.Intent, model.Detail)
	if fragment == "" {
		if intent, localFragment := questionFocus(query); intent == model.Intent {
			fragment = localFragment
		}
	}
	if fragment != "" {
		var matching []excerpt
		for _, passage := range model.grounded {
			if has(strings.ToLower(passage.Text), fragment) {
				matching = append(matching, passage)
			}
		}
		model.grounded = matching
	}
	if result, ok := groundedAnswer(rules, model); ok {
		return result
	}
	id := model.Intent
	if id == "price" || id == "plans" || id == "duration" {
		id = "offer"
	}
	for _, candidate := range rules {
		if candidate.ID != id {
			continue
		}
		// Catalog answers are populated by the domain service in respond.
		if model.Intent == "price" || model.Intent == "plans" || model.Intent == "calculator" {
			return answer{Kind: "answer", Sources: []source{candidate.source}, Service: model.Service}
		}
		if fragment == "" && isProcedure(model.Intent) && (!model.FromModel || localIntent(request{}, query) == model.Intent) {
			return answer{Kind: "answer", Text: candidate.Text, Sources: []source{candidate.source}}
		}
		for _, passage := range strings.SplitAfter(candidate.Text, ". ") {
			if model.Intent == "duration" ||
				fragment != "" && has(strings.ToLower(passage), fragment) ||
				fragment == "" && !model.FromModel && passageMatches(query, passage, candidate.Keywords) {
				return answer{Kind: "answer", Text: strings.TrimSpace(passage), Sources: []source{candidate.source}}
			}
		}
	}
	if model.Intent != "" {
		return replyTo("insufficient_data", "В базе знаний нет подтверждённого ответа на этот вопрос.", "", "", "", "")
	}
	return outsideScope()
}

func validPreviousPlans(input request) bool {
	if len(input.PreviousPlans) == 0 {
		return true
	}
	if input.Previous != "price" || input.PreviousPlan != "" || len(input.PreviousPlans) > 7 {
		return false
	}
	seen := map[string]bool{}
	for _, code := range input.PreviousPlans {
		if !validQuotePlan(code) || seen[code] {
			return false
		}
		seen[code] = true
	}
	return true
}

func validQuotePlan(code string) bool {
	switch code {
	case "standard", "pro", "ultra", "start", "premium", "family", "business":
		return true
	default:
		return false
	}
}

func validTopic(topic string) bool {
	switch topic {
	case "", "price", "report", "invoices", "operations", "points", "benefits", "calculator":
		return true
	default:
		return false
	}
}

func applicableRules(rules []rule, audience, plan, on string) []rule {
	var matches []rule
	for _, candidate := range rules {
		if candidate.Audience != "" && candidate.Audience != audience || candidate.Plan != "" && candidate.Plan != plan ||
			candidate.EffectiveFrom > on || candidate.EffectiveTo != "" && on >= candidate.EffectiveTo {
			continue
		}
		matches = append(matches, candidate)
	}
	return matches
}

func accountAnswer(scope string) answer {
	if scope == "public" {
		return answer{Kind: "insufficient_data", Text: "Войдите в кабинет, чтобы перейти к данным аккаунта.", Sources: []source{
			{"login", "demo-v1", "Войти", loginURL},
		}}
	}
	return answer{Kind: "insufficient_data", Text: "Уточните, какие сведения нужны, или откройте кабинет.", Sources: []source{
		{"cabinet", "demo-v1", "Открыть кабинет", map[string]string{"personal": profileURL, "business": businessURL}[scope]},
	}}
}

func isProcedure(intent string) bool {
	switch intent {
	case "preorder", "family", "employees", "signup", "login", "password", "activation", "cancellation", "benefits_rules":
		return true
	default:
		return false
	}
}
