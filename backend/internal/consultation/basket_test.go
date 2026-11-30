package consultation

import (
	"context"
	"reflect"
	"strings"
	"testing"

	"postcode-challenge/backend/internal/calc"
)

func TestBasketUsesCatalogAndKeepsValuesLocal(t *testing.T) {
	services := []calc.ConsultationService{
		{Code: "storage_extension", Name: "Продление хранения (дни)"},
		{Code: "shipping", Name: "Отправление посылки"},
	}
	question := "отправляю 5 посылок, получаю 10 посылок, продлеваю хранение на 2 дня в месяц. иван, ivan@example.org, ra12345ru"
	terms, err := loadBasketTerms()
	if err != nil {
		t.Fatal(err)
	}
	query, values := basketText(question, services, terms)
	for _, word := range []string{"отправляю q1", "получаю q2", "хранение на q3", "месяц"} {
		if !strings.Contains(query, word) {
			t.Errorf("missing %q in %q", word, query)
		}
	}
	for _, secret := range []string{"иван", "@", "12345", " 5 ", " 10 ", " 2 "} {
		if strings.Contains(query, secret) {
			t.Errorf("unexpected outbound value %q in %q", secret, query)
		}
	}
	operations, seats, ok := basketQuantities(basketClassification{Assignments: []int{2, 0, 1}}, values, services)
	if !ok || seats != 1 || !reflect.DeepEqual(operations, map[string]int{"shipping": 5, "storage_extension": 2}) {
		t.Fatalf("incorrect operations: %+v, seats %d, accepted %t", operations, seats, ok)
	}
	local, ok := localBasket(question, query, terms, services, len(values))
	if !ok || !reflect.DeepEqual(local.Assignments, []int{2, 0, 1}) {
		t.Fatalf("unexpected local mapping: %+v, accepted %t", local, ok)
	}
}

func TestCompositeBasketLeavesSingleNumberContinuationToItsKnownService(t *testing.T) {
	input := request{Previous: "calculator", PreviousService: "shipping", Question: "5"}
	if _, handled, err := (scenarios{}).compositeBasket(t.Context(), input, input.Question); handled || err != nil {
		t.Fatalf("single number continuation was intercepted: %v", err)
	}
}

func TestBasketRejectsIncompleteAndInvalidSelections(t *testing.T) {
	services := []calc.ConsultationService{{Code: "any_catalog_service"}}
	for _, tc := range []struct {
		values, choices []int
	}{
		{[]int{5, 10}, []int{1}},
		{[]int{5}, []int{2}},
		{[]int{-5}, []int{1}},
		{[]int{8000, 8000}, []int{1, 1}},
		{[]int{5, 10}, []int{-1, -1}},
	} {
		if _, _, ok := basketQuantities(basketClassification{Assignments: tc.choices}, tc.values, services); ok {
			t.Errorf("accepted choices %v for %v", tc.choices, tc.values)
		}
	}
}

func TestLocalBasketLeavesAmbiguousAmountUnassigned(t *testing.T) {
	terms, err := loadBasketTerms()
	if err != nil {
		t.Fatal(err)
	}
	services := calc.ConsultationServices("b2c")
	question := "получаю 10 посылок с доставкой на дом в месяц"
	query, values := basketText(question, services, terms)
	if selection, ok := localBasket(question, query, terms, services, len(values)); ok {
		t.Fatalf("assigned parcel count to a paid service: %+v", selection)
	}
}

func TestCompositeBasketDoesNotGuessWhenProviderIsUnavailable(t *testing.T) {
	for _, provider := range []classifyBasket{
		nil,
		func(context.Context, string, []calc.ConsultationService, int) (basketClassification, bool) {
			return basketClassification{}, false
		},
		func(context.Context, string, []calc.ConsultationService, int) (basketClassification, bool) {
			return basketClassification{Assignments: []int{1}, Monthly: true}, true
		},
	} {
		service := scenarios{baskets: provider}
		result, err := service.respond(t.Context(), nil, nil, request{
			Context: "public", Question: "Я отправляю 5 посылок и получаю 10 посылок в месяц. Какая подписка выгоднее?",
		})
		if err != nil || result.Kind != "clarification" || len(result.Sources) != 1 || result.Sources[0].URL != calculatorURL {
			t.Fatalf("expected clarification and calculator link: %+v, %v", result, err)
		}
	}
}
