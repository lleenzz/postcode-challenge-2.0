package consultation

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestGroundedAnswerUsesOnlyLocalApplicablePassages(t *testing.T) {
	rules := []rule{
		{source: source{ID: "offer", Version: "v1", URL: "/terms#offer"}, Text: "Подписка на месяц. Списания имитируются.", Keywords: []string{"списан"}},
		{source: source{ID: "offer", Version: "v2", URL: "/terms#offer"}, Text: "Условия на будущее."},
	}
	safe, _ := classifierText("Списание? Иван, user@example.org, операция №123")
	passages := retrieve(rules, safe)
	client := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(body), "Иван") || strings.Contains(string(body), "example.org") || strings.Contains(string(body), "123") || strings.Contains(string(body), "v1") {
			t.Fatalf("unexpected outbound data: %s", body)
		}
		var input struct{ Passages []excerpt }
		if err := json.Unmarshal(body, &input); err != nil || len(input.Passages) != 3 {
			t.Fatalf("unexpected passages: %+v, %v", input, err)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"intent":"offer","passages":[3,2]}`))}, nil
	})}
	model, status := classify(context.Background(), client, classifierURL, safe, passages...)
	result := resolveConsultation(rules[:1], model, safe, "public")
	if status != "classified" || result.Text != "Списания имитируются." || len(result.Sources) != 1 || result.Sources[0].Version != "v1" {
		t.Fatalf("unexpected grounding: %s, %+v", status, result)
	}
}

func TestBusinessOfferKeepsAudienceWhenProIsPreposition(t *testing.T) {
	var rules []rule
	if err := json.Unmarshal(knowledge, &rules); err != nil {
		t.Fatal(err)
	}
	provider := func(context.Context, string) classification { return classification{Intent: "offer"} }
	result, err := (scenarios{}).respond(t.Context(), rules, provider, request{
		Context: "business", Question: "Расскажи про условия подписки",
	})
	if err != nil || len(result.Sources) != 1 || result.Sources[0].URL != "/terms#company-rules" {
		t.Fatalf("expected corporate offer, got %+v, %v", result, err)
	}
}

func TestCrossAudienceComparisonExplainsLimit(t *testing.T) {
	result, err := (scenarios{}).respond(t.Context(), nil, nil, request{
		Context: "public", Question: "Чем отличаются Стандарт и Бизнес?",
	})
	if err != nil || result.Kind != "insufficient_data" || len(result.Sources) != 1 || result.Sources[0].URL != "/terms#company-rules" {
		t.Fatalf("expected cross-audience comparison explanation, got %+v, %v", result, err)
	}
}

func TestProPlanMentions(t *testing.T) {
	for question, want := range map[string]bool{
		"расскажи про условия подписки": false,
		"сколько стоит тариф про":       true,
		"чем про отличается от ультра":  true,
		"сравни «про» и «ультра»":       true,
		"сравни ультра и про":           true,
	} {
		if got := comparisonPlans(question)["pro"]; got != want {
			t.Errorf("%q: Про recognized = %t, want %t", question, got, want)
		}
	}
}

func TestPreorderAnswersWithoutModel(t *testing.T) {
	var rules []rule
	if err := json.Unmarshal(knowledge, &rules); err != nil {
		t.Fatal(err)
	}
	provider := func(context.Context, string) classification {
		t.Fatal("preorder must be answered locally")
		return classification{}
	}
	for _, question := range []string{"Что такое предзапись?", "Спишут ли деньги после предзаписи?", "Как оставить пред-запись?"} {
		result, err := (scenarios{}).respond(t.Context(), rules, provider, request{Context: "public", Question: question})
		if err != nil || len(result.Sources) != 1 || result.Sources[0].URL != "/#preorder" || !strings.Contains(result.Text, "не приводит к списаниям") {
			t.Fatalf("%q: %+v, %v", question, result, err)
		}
	}
}

func TestGroundingRejectsUnrelatedApplicableRule(t *testing.T) {
	pause := rule{source: source{ID: "pause"}, Text: "Пауза."}
	cancel := rule{source: source{ID: "cancellation"}, Text: "Отмена.", Keywords: []string{"отмен"}}
	result := resolveConsultation([]rule{pause, cancel}, classification{
		Intent: "cancellation", grounded: []excerpt{{Text: pause.Text, rule: pause}},
	}, "отмена", "public")
	if result.Text != cancel.Text {
		t.Fatalf("wrong rule for cancellation: %+v", result)
	}
}
