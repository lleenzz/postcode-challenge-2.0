package consultation

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/rs/zerolog"
)

func TestEndpoint(t *testing.T) {
	var rules []rule
	if err := json.Unmarshal(knowledge, &rules); err != nil {
		t.Fatal(err)
	}
	deny := func(http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusUnauthorized)
		})
	}
	handler := endpoint(deny, func(ctx context.Context, input request) (answer, error) {
		return consult(ctx, rules, nil, input), nil
	})
	for _, tc := range []struct {
		name, body, kind, source string
		status                   int
	}{
		{"terms", `{"context":"public","question":"Какие условия тарифа?"}`, "answer", "offer", 200},
		{"cancellation", `{"context":"public","question":"Как отменить подписку?"}`, "answer", "cancellation", 200},
		{"paraphrase", `{"context":"public","question":"Как отключить продление?"}`, "answer", "cancellation", 200},
		{"go to login", `{"context":"public","question":"Какой остаток баллов?"}`, "insufficient_data", "login", 200},
		{"unknown", `{"context":"public","question":"Как приготовить борщ?"}`, "out_of_scope", "", 200},
		{"personal", `{"context":"personal","question":"Какой остаток баллов?"}`, "", "", 401},
		{"business", `{"context":"business","question":"Сводка отчёта"}`, "", "", 401},
		{"unknown field", `{"context":"public","question":"Сводка","unexpected":1}`, "", "", 400},
		{"duplicate plans", `{"context":"public","question":"А за год?","previous_topic":"price","previous_plans":["start","start"]}`, "", "", 400},
		{"unrecognized plan", `{"context":"public","question":"А за год?","previous_topic":"price","previous_plans":["missing"]}`, "", "", 400},
		{"mixed plan fields", `{"context":"public","question":"А за год?","previous_topic":"price","previous_plan":"start","previous_plans":["family"]}`, "", "", 400},
		{"wrong topic", `{"context":"public","question":"А за год?","previous_topic":"report","previous_plans":["start"]}`, "", "", 400},
		{"unknown context", `{"context":"admin","question":"Сводка"}`, "", "", 400},
		{"trailing data", `{"context":"public","question":"Тариф"}{}`, "", "", 400},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/consultation", strings.NewReader(tc.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if rec.Code != tc.status {
				t.Fatalf("got %d, want %d", rec.Code, tc.status)
			}
			if tc.status != http.StatusOK {
				return
			}
			var result answer
			if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil {
				t.Fatal(err)
			}
			if result.Kind != tc.kind || (tc.source != "" && (len(result.Sources) != 1 || result.Sources[0].ID != tc.source || result.Sources[0].Version == "")) {
				t.Fatalf("unexpected response: %+v", result)
			}
		})
	}
}

func TestRoutesRequireCSRF(t *testing.T) {
	router := chi.NewRouter()
	if err := Routes(router, nil, nil, false, zerolog.Nop()); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/consultation", strings.NewReader(`{"context":"public","question":"Условия тарифа"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("got %d, want 403", rec.Code)
	}
}
