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
