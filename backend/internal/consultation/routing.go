package consultation

import (
	"regexp"
	"strconv"
	"strings"
)

var periodFollowup = regexp.MustCompile(`^(?:а )?(?:(?:за |в )?(?:прошл[а-яё]*|текущ[а-яё]*|этот|этом|предыдущ[а-яё]*) месяц[а-яё]*|[2-9][0-9]{3}-[0-9]{2})[?!.]*$`)

var priceCorrection = regexp.MustCompile(`(?:^|\s)не (?:за |на |в )?([^,?!]+?)[, ]+а (?:за |на |в )?([^,?!.]+)[?!.]*$`)

func explicitPriceCorrection(q string) classification {
	if !has(q, "сколько запла", "сколько сто", "сколько плачу", "цен", "стоимост", "обойд") {
		return classification{}
	}
	choice := priceCorrection.FindStringSubmatch(q)
	if len(choice) == 0 {
		return classification{}
	}
	period := func(value string) string {
		switch strings.TrimSpace(value) {
		case "месяц", "1 месяц", "один месяц":
			return "month"
		case "год", "12 месяцев", "двенадцать месяцев":
			return "year"
		default:
			return ""
		}
	}
	if rejected, selected := period(choice[1]), period(choice[2]); rejected != "" && selected != "" && rejected != selected {
		return classification{Intent: "price", Period: selected}
	}
	rejected, selected := comparisonPlans("тариф "+choice[1]), comparisonPlans("тариф "+choice[2])
	if len(strings.Fields(choice[1])) == 1 && len(strings.Fields(choice[2])) == 1 && len(rejected) == 1 && len(selected) == 1 {
		for code := range selected {
			if !rejected[code] {
				return classification{Intent: "price", Plan: code}
			}
		}
	}
	return classification{}
}

func calculatorContinuation(input request, q string) bool {
	if input.Previous != "calculator" {
		return false
	}
	if _, err := strconv.Atoi(strings.Trim(q, " ?!.,")); err == nil {
		return input.PreviousService != ""
	}
	return calculatorVolumeOnly(q)
}

func calculatorVolumeOnly(q string) bool {
	rest := quantityPattern.ReplaceAllString(q, " ")
	for _, separator := range []string{" и ", ",", ";", "?", ".", "!"} {
		rest = strings.ReplaceAll(rest, separator, " ")
	}
	return quantityPattern.MatchString(q) && strings.TrimSpace(rest) == ""
}

func outsideProduct(q string) bool {
	return has(q, "стоит телефон", "цена телефона", "стоимость телефона", "покупки телефона") || has(q, "отслед", "трек-номер", "трек номер") ||
		has(q, "где ", "статус ") && has(q, "посыл", "отправлен") && !has(q, "льгот", "скидк", "выгод")
}

func isCatalogIntent(intent string) bool {
	return intent == "plans" || intent == "plan_details" || intent == "price"
}

// Direct questions can be resolved from the original wording. Keep the model
// for ambiguous questions and selections that depend on negation or alternatives.
func directClassification(input request, q string) classification {
	if has(" "+q+" ", " не ", " или ", " вместо ") {
		return classification{}
	}
	if pointExpiryQuestion(q) {
		if personalQuestion(q) {
			return classification{Intent: "points", Detail: "next_expiry"}
		}
		return classification{Intent: "points_rules", Detail: "expiry_rule"}
	}
	intent := localIntent(input, q)
	switch intent {
	case "account", "points", "benefits", "benefits_rules", "family", "employees", "signup", "password", "login", "activation", "pause",
		"payment", "preorder", "duration", "price", "plans", "plan_details", "plan_categories":
		return classification{Intent: intent}
	case "calculator":
		if has(q, "подпис", "тариф", "премиум", "калькул") {
			return classification{Intent: intent}
		}
	case "cancellation":
		if has(q, "отмен", "отключ", "отказ") {
			return classification{Intent: intent}
		}
	case "points_rules":
		if _, fragment := questionFocus(q); fragment != "" || has(q, "правил", "как потрат") {
			return classification{Intent: intent}
		}
	case "offer":
		if has(q, "услови") {
			return classification{Intent: intent}
		}
	}
	return classification{}
}

func localIntent(input request, q string) string {
	q = strings.ToLower(q)
	if preorderQuestion.MatchString(q) {
		return "preorder"
	}
	if intent, _ := questionFocus(q); intent != "" {
		return intent
	}
	personal := personalQuestion(q)
	subscription := has(q, "подпис", "тариф", "премиум", "продлен", "продлён")
	switch {
	case calculatorQuestion(q):
		return "calculator"
	case has(q, "как ", "забыл", "забыла") && has(q, "парол"):
		return "password"
	case has(q, "как ") && has(q, "зарегистр", "регистрац"):
		return "signup"
	case has(q, "как ") && has(q, "войти", "зайти", "вход"):
		return "login"
	case has(q, "семь", "семей", "родствен") && has(q, "приглас", "подел", "добав"):
		return "family"
	case has(q, "сотрудник") && has(q, "приглас", "добав"):
		return "employees"
	case has(q, "льгот", "бонус") && (has(q, "остаток", "сколько осталось") || personal && !has(q, "правил", "услови")):
		return "benefits"
	case has(q, "льгот", "бонус") && has(q, "как ", "услов", "правил", "лимит", "действ"):
		return "benefits_rules"
	case subscription && has(q, "отмен", "отмин", "отключ", "отказ"):
		return "cancellation"
	case subscription && has(q, "пауз", "приостанов", "возобнов", "замороз"):
		return "pause"
	case subscription && has(q, "подключ", "оформить"):
		return "activation"
	case subscription && personal && has(q, "статус", "актив", "действует", "законч"):
		return "account"
	case subscription && has(q, "на какой срок", "сколько времени", "долго действует", "срок действия", "срок подписки", "сколько действует"):
		return "duration"
	case subscription && has(q, "цен", "стоит", "стоят", "стоимост", "сколько плачу"):
		return "price"
	case subscription && has(q, "вид", "вариант", "какие тариф", "какие подпис", "подписки доступны"):
		return "plans"
	case subscription && has(q, "тариф", "услов", "цен", "стоит", "срок", "вид", "подписка", "подписки"):
		return "offer"
	case has(q, "балл", "кэшб"):
		if personal || has(q, "остаток") {
			return "points"
		}
		return "points_rules"
	case has(q, "демооплат") || has(q, "имитац") && has(q, "оплат"):
		return "payment"
	case input.Context == "business" && has(q, "счёт", "счет", "инвойс") && has(q, "покажи", "статус", "оплач"):
		return "invoices"
	case input.Context != "public" && operationPattern.MatchString(q):
		return "operations"
	case input.Context == "business" && has(q, "расход", "потрат", "отчёт", "отчет") && has(q, "компани", "месяц", "период", "сводка", "покажи"):
		return "report"
	case input.Context == "business" && has(q, "лимит") && has(q, "остат", "компани", "сотрудник", "персональн", "мои "):
		return "limits"
	}
	return ""
}

func personalQuestion(q string) bool {
	return has(q, "мои ", "мой ", "моя ", "моих ", "моей ", "у меня", "мне ")
}

func pointExpiryQuestion(q string) bool {
	return has(q, "балл", "кэшб") &&
		(has(q, "сгор", "истек", "истёк", "пропад", "срок") || has(q, "долго", "до какого числа") && has(q, "действ"))
}

// Recover a missing selector only within the points scenario and only for a
// direct timing request. Leave negation and alternatives to the classifier.
func missingPointsExpiryDetail(model classification, q string) bool {
	return model.Detail == "" && (!model.FromModel || personalQuestion(q)) && pointExpiryQuestion(q) &&
		has(q, "когда", "дата", "числа", "долго", "срок") &&
		!has(q, " не ", " а ", " или ", " вместо ")
}

// A focus identifies the specific fact required by a high-confidence question.
func questionFocus(q string) (intent, fragment string) {
	q = strings.ToLower(q)
	switch {
	case pointExpiryQuestion(q) && !personalQuestion(q):
		return "points_rules", "календарных месяцев"
	case has(q, "балл", "кэшб") && has(q, "оплатить", "покрыть", "закрыть") && has(q, "часть", "дол", "процент", "сколько"):
		return "points_rules", "можно покрыть"
	case has(q, "балл", "кэшб") && has(q, "как начисл", "за что начисл"):
		return "points_rules", "баллы начисляются"
	case has(q, "подпис") && has(q, "возобнов", "отменить пауз", "снять пауз"):
		return "pause", "возобновить подписку"
	case has(q, "подпис") && has(q, "пауз", "приостанов"):
		return "pause", "поставить на паузу"
	case has(q, "подпис") && has(q, "после отмен", "после отключ", "до какого числа") && has(q, "доступ", "льгот"):
		return "cancellation", "доступ сохранится"
	case has(q, "демооплат") && !has(q, "балл"):
		return "payment", "имитируются"
	case has(q, "войти", "зайти") && has(q, "кабинет", "профил"):
		return "login", "входа"
	case has(q, "категор") && has(q, "выбор", "выбр", "какие катег") && len(comparisonPlans(q)) == 1:
		return "plan_categories", ""
	case has(q, "тариф", "подпис") && has(q, "включает", "включают", "входит", "входят", "состав"):
		return "plan_details", ""
	case has(q, "за что платят") && len(comparisonPlans(q)) == 1:
		return "plan_details", ""
	case (has(q, "тариф", "подпис") || len(comparisonPlans(q)) > 0) &&
		has(q, "обойдет", "обойдёт", "сколько стоит", "сколько плачу"):
		return "price", ""
	case has(q, "тариф") && has(q, "какие") && has(q, "есть", "доступн", "предлага"):
		return "plans", ""
	}
	return "", ""
}

func intentForDetail(intent, detail string) string {
	if intent == "unclear" {
		return intent
	}
	switch detail {
	case "expiry_rule", "spend_cap", "earn":
		return "points_rules"
	case "next_expiry":
		return "points"
	case "remaining_benefits":
		return "benefits"
	case "cancel_steps", "renewal_effect":
		return "cancellation"
	case "pause", "resume":
		return "pause"
	case "cashback_order", "extra_usage":
		return "operations"
	default:
		return intent
	}
}

func factFragment(intent, detail string) string {
	switch intent + ":" + detail {
	case "points_rules:expiry_rule":
		return "календарных месяцев"
	case "points_rules:earn":
		return "баллы начисляются"
	case "points_rules:spend_cap":
		return "можно покрыть"
	case "cancellation:cancel_steps":
		return "подтвердите действие"
	case "cancellation:renewal_effect":
		return "доступ сохранится"
	case "pause:pause":
		return "поставить на паузу"
	case "pause:resume":
		return "возобновить подписку"
	}
	return ""
}

func externalContext(text string) bool {
	return has(text, "сторонний сервис") ||
		has(text, "мобильный") && has(text, "оператор", "связь") ||
		has(text, "баллы", "баллами") && has(text, "университет", "егэ", "поступление") ||
		has(text, "банковский") && has(text, "счёт")
}
