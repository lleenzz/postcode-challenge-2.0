package consultation

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"slices"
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
	model.FromModel = true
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
	result, err := (scenarios{}).respond(t.Context(), rules, nil, request{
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
	for _, question := range []string{"Что такое предзапись?", "Спишут ли деньги после предзаписи?", "Как оставить пред-запись?"} {
		result, err := (scenarios{}).respond(t.Context(), rules, nil, request{Context: "public", Question: question})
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

func TestRuleFactsUseSelectorsAndPublicSources(t *testing.T) {
	candidate := rule{
		source: source{ID: "sample", URL: "/terms#sample"},
		Text:   "Условие А действует месяц. Условие Б зависит от тарифа.",
		Facts: []ruleFact{
			{Detail: "duration", Match: [][]string{{"срок", "длительност"}}},
			{Detail: "dependency", Match: [][]string{{"завис"}}},
		},
	}
	for _, tc := range []struct{ question, want string }{
		{"срок и от чего зависит", candidate.Text},
		{"срок, зависимость не нужна", "Условие А действует месяц."},
	} {
		result, ok := answerRuleFacts([]rule{candidate}, tc.question)
		if !ok || result.Text != tc.want || len(result.Sources) != 1 || result.Sources[0] != candidate.source {
			t.Errorf("%q: unexpected result %+v", tc.question, result)
		}
	}
}

func TestRuleFactsDistinguishEndingPauseAndEndingRenewal(t *testing.T) {
	var rules []rule
	if err := json.Unmarshal(knowledge, &rules); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		question string
		sources  []string
	}{
		{"Как отменить паузу подписки?", []string{subscriptionURL}},
		{"Как отменить паузу и выключить продление подписки?", []string{cancellationTermsURL, subscriptionURL}},
	} {
		result, err := (scenarios{}).respond(t.Context(), rules, nil, request{Context: "public", Question: tc.question})
		var urls []string
		for _, source := range result.Sources {
			urls = append(urls, source.URL)
		}
		if err != nil || result.Kind != "answer" || !strings.Contains(result.Text, "Возобновить") || !slices.Equal(urls, tc.sources) {
			t.Errorf("%q: unexpected result %+v, %v", tc.question, result, err)
		}
	}
}

func TestConsultationChecksSpecificFactAndScope(t *testing.T) {
	var rules []rule
	if err := json.Unmarshal(knowledge, &rules); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		question, model, detail, kind, fact string
	}{
		{"Сколько баллов нужно для поступления в МГУ?", "points", "", "out_of_scope", ""},
		{"Как отключить подписку Netflix?", "cancellation", "", "out_of_scope", ""},
		{"Какую выгоду даёт подписка Netflix?", "calculator", "", "out_of_scope", ""},
		{"Как отключить подписку Spotify?", "cancellation", "", "out_of_scope", ""},
		{"Подскажи тариф мобильного оператора", "plans", "", "out_of_scope", ""},
		{"Какой остаток на моём банковском счёте?", "account", "", "out_of_scope", ""},
		{"Через сколько сгорают баллы?", "points", "expiry_rule", "answer", "шесть календарных месяцев"},
		{"Как начисляются баллы?", "points_rules", "earn", "answer", "Баллы начисляются"},
		{"Какую часть покупки можно оплатить баллами?", "points", "spend_cap", "answer", "30%"},
		{"Как поставить подписку на паузу?", "pause", "pause", "answer", "Поставить на паузу"},
		{"Как возобновить подписку?", "pause", "resume", "answer", "Возобновить"},
		{"Как работает демооплата?", "payment", "", "answer", "имитируются"},
		{"Как войти в личный кабинет?", "login", "", "answer", "входа"},
	} {
		t.Run(tc.question, func(t *testing.T) {
			provider := func(context.Context, string) classification {
				result := classification{Intent: tc.model, Detail: tc.detail}
				if tc.model == "points_rules" {
					for _, rule := range rules {
						if rule.ID == tc.model {
							first, _, _ := strings.Cut(rule.Text, ". ")
							result.grounded = []excerpt{{Text: first, rule: rule}}
						}
					}
				}
				return result
			}
			result, err := (scenarios{}).respond(t.Context(), rules, provider, request{
				Question: tc.question, Context: "public",
			})
			if err != nil || result.Kind != tc.kind || !strings.Contains(result.Text, tc.fact) {
				t.Fatalf("unexpected response: %+v, %v", result, err)
			}
		})
	}
}

func TestTariffQuestionKeepsRequestedInformation(t *testing.T) {
	for _, tc := range []struct{ question, predicted, want string }{
		{"какеи виды подписок есть", "plans", "plans"},
		{"что в себя включает корпоративная подписка?", "plan_details", "plan_details"},
		{"что в себя включает корпоративная подписка?", "unclear", "plan_details"},
		{"какие есть виды подписок и что каждая из них в себя включает?", "plan_details", "plan_details"},
		{"во сколько мне обойдется подписка про на год?", "price", "price"},
	} {
		t.Run(tc.question, func(t *testing.T) {
			provider := func(context.Context, string) classification { return classification{Intent: tc.predicted} }
			input := request{Question: tc.question, Context: "personal"}
			got, _, refusal := interpret(t.Context(), provider, input)
			if refusal != nil || got.Intent != tc.want {
				t.Fatalf("intent = %q, refusal = %+v, want %q", got.Intent, refusal, tc.want)
			}
		})
	}
}

func TestPublicFactsCorrectNearbyModelIntents(t *testing.T) {
	var rules []rule
	if err := json.Unmarshal(knowledge, &rules); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ question, predicted, detail, fact, source string }{
		{"Как отменить паузу подписки?", "cancellation", "cancel_steps", "возобновить", subscriptionURL},
		{"Когда сгорят баллы?", "points", "next_expiry", "шесть календарных месяцев", pointsTermsURL},
		{"Как долго вообще действуют баллы после начисления?", "points_rules", "earn", "шесть календарных месяцев", pointsTermsURL},
		{"Как действуют льготы?", "benefits", "remaining_benefits", "Льготы действуют", benefitTermsURL},
		{"Какие условия льгот?", "offer", "", "Льготы действуют", benefitTermsURL},
		{"Какие условия льгот?", "unclear", "", "Льготы действуют", benefitTermsURL},
	} {
		model := func(context.Context, string) classification {
			return classification{Intent: tc.predicted, Detail: tc.detail}
		}
		result := consult(t.Context(), rules, model, request{Context: "public", Question: tc.question})
		if result.Kind != "answer" || !strings.Contains(strings.ToLower(result.Text), strings.ToLower(tc.fact)) || len(result.Sources) != 1 || result.Sources[0].URL != tc.source {
			t.Errorf("%s: %+v", tc.question, result)
		}
	}
}

func TestKnownFactsAndProceduresSurviveClassifierErrors(t *testing.T) {
	var rules []rule
	if err := json.Unmarshal(knowledge, &rules); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		question, predicted, detail, kind, url string
		facts                                  []string
	}{
		{"Какие льготы действуют в подписке?", "offer", "", "answer", benefitTermsURL, []string{"Льготы действуют в пределах периода подписки"}},
		{"Как пригласить родственника в семейную подписку?", "unclear", "", "answer", familyURL, []string{"Владелец создаёт приглашение", "участник вводит полученный код"}},
		{"Как добавить сотрудника в компанию?", "employees", "", "answer", employeesURL, []string{"сформируйте приглашение", "номер компании и код"}},
		{"Что будет с доступом после отмены подписки?", "cancellation", "cancel_steps", "answer", cancellationTermsURL, []string{"доступ сохранится до конца текущего периода"}},
		{"Сколько можно оплатить баллами?", "off_topic", "", "answer", pointsTermsURL, []string{"до 30% стоимости"}},
		{"Когда сгорят мои баллы?", "points_rules", "expiry_rule", "insufficient_data", loginURL, []string{"Войдите в кабинет"}},
		{"Какие условия у семейной подписки?", "offer", "", "answer", offerTermsURL, []string{"Подписка оформляется на 30 дней"}},
	} {
		t.Run(tc.question, func(t *testing.T) {
			provider := func(context.Context, string) classification {
				model := classification{Intent: tc.predicted, Detail: tc.detail}
				for _, candidate := range rules {
					if candidate.ID == tc.predicted {
						first, _, _ := strings.Cut(candidate.Text, ". ")
						model.grounded = []excerpt{{Text: first + ".", rule: candidate}}
						break
					}
				}
				return model
			}
			for _, classify := range []classifyIntent{nil, provider} {
				result, err := (scenarios{}).respond(t.Context(), rules, classify, request{Context: "public", Question: tc.question})
				if err != nil || result.Kind != tc.kind || len(result.Sources) != 1 || result.Sources[0].URL != tc.url {
					t.Fatalf("unexpected answer or sources: %+v, %v", result, err)
				}
				for _, fact := range tc.facts {
					if !strings.Contains(result.Text, fact) {
						t.Errorf("answer %q is missing %q", result.Text, fact)
					}
				}
			}
		})
	}
}
