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
	terms, err := loadBasketTerms()
	if err != nil {
		t.Fatal(err)
	}
	for _, provider := range []classifyBasket{
		nil,
		func(context.Context, string, []calc.ConsultationService, int) (basketClassification, bool) {
			return basketClassification{}, false
		},
		func(context.Context, string, []calc.ConsultationService, int) (basketClassification, bool) {
			return basketClassification{Assignments: []int{1}, Monthly: true}, true
		},
	} {
		service := scenarios{baskets: provider, basketTerms: terms}
		result, err := service.respond(t.Context(), nil, nil, request{
			Context: "public", Question: "Получаю 10 посылок с доставкой на дом в месяц. Какая подписка выгоднее?",
		})
		if err != nil || result.Kind != "clarification" || len(result.Sources) != 1 || result.Sources[0].URL != calculatorURL {
			t.Fatalf("expected clarification and calculator link: %+v, %v", result, err)
		}
	}
}

func TestBasketClauseBindings(t *testing.T) {
	terms, err := loadBasketTerms()
	if err != nil {
		t.Fatal(err)
	}
	services := calc.ConsultationServices("b2c")
	for _, tc := range []struct {
		question string
		want     map[string]int
	}{
		{"ежемесячно получаю 31 посылку, отправляю 2", map[string]int{"shipping": 2}},
		{"ежемесячно получаю 31 отправление, отправляю 2", map[string]int{"shipping": 2}},
		{"ежемесячно получаю сорок три, отправляю двадцать одну", map[string]int{"shipping": 21}},
		{"на обычный месяц 21 входящая и 4 исходящих", map[string]int{"shipping": 4}},
		{"помесячно отправляю 8 без упаковки и получаю 12", map[string]int{"shipping": 8}},
		{"за месяц не 11 отправок, а 3; входящих 18", map[string]int{"shipping": 3}},
		{"в месяц отправляю 4 и иногда вызываю курьера", nil},
		{"раз в неделю отправляю 4, и в месяц получаю 9", nil},
		{"посылаю от 3 до 9 в месяц", nil},
		{"ежемесячно оплачиваю 2 продления хранения, отправляю 6", nil},
	} {
		t.Run(tc.question, func(t *testing.T) {
			query, values := basketText(tc.question, services, terms)
			selection, ok := localBasket(tc.question, query, terms, services, len(values))
			if (tc.want != nil) != ok {
				t.Fatalf("%q: %+v, accepted %t", query, selection, ok)
			}
			if ok {
				volumes, _, valid := basketQuantities(selection, values, services)
				if !valid || !reflect.DeepEqual(volumes, tc.want) {
					t.Fatalf("got %+v, want %+v", volumes, tc.want)
				}
			}
		})
	}
}
