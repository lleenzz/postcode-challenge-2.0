package consultation

import (
	"regexp"
	"strconv"
	"strings"
)

var periodFollowup = regexp.MustCompile(`^(?:а )?(?:(?:за |в )?(?:прошл[а-яё]*|текущ[а-яё]*|этот|этом|предыдущ[а-яё]*) месяц[а-яё]*|[2-9][0-9]{3}-[0-9]{2})[?!.]*$`)

var priceCorrection = regexp.MustCompile(`(?:^|\s)не (?:за |на |в )?([^,?!]+?)[, ]+а (?:за |на |в )?([^,?!.]+)[?!.]*$`)

func explicitPriceCorrection(q string) classification {
	if !priceQuestion(q) {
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

func priceQuestion(q string) bool {
	return has(q, "цен", "стоимост", "стоит", "стоят", "во сколько", "во что", "обход", "обойд", "сколько запла", "сколько возьм", "сколько плачу") ||
		has(q, "сумм", "расход") && has(q, "тариф", "подпис")
}

func catalogClassification(q string, input request) classification {
	plans := comparisonPlans(q)
	context := len(plans) > 0 || has(q, "тариф", "подпис")
	priceContinuation := input.Previous == "price" && len(plans) > 0 && has(q, "замени", "вместо", "только", "покажи")
	switch {
	case !context || calculatorQuestion(q) || basketActivity.MatchString(q) && basketQuoteQuestion(q):
		return classification{}
	case len(plans) >= 2 && has(q, "отлич", "разниц", "сравн", "различ"):
		return classification{Intent: "compare"}
	case len(plans) == 1 && (has(q, "категор") || has(q, "групп") && has(q, "льгот", "привилег", "скид")):
		return classification{Intent: "plan_categories"}
	case !priceQuestion(q) && !priceContinuation:
		return classification{}
	case has(q, "длительност", "сколько дней", "на сколько дней", "стоимость не", "цена не"):
		return classification{}
	case len(plans) == 0 && has(q, "отмен", "пауз", "льгот", "балл", "подключ"):
		return classification{}
	}
	return classification{Intent: "price"}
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
	if has(q, "стоит телефон", "цена телефона", "стоимость телефона", "покупки телефона", "отслед", "трек-номер", "трек номер", "трек ", "трек:") {
		return true
	}
	for _, clause := range strings.FieldsFunc(q, func(r rune) bool { return strings.ContainsRune(".?!;", r) }) {
		if has(clause, "где ", "статус ") && has(clause, "посыл", "отправлен") && !has(clause, "льгот", "скидк", "выгод", "тариф", "подключ", "подпис") {
			return true
		}
	}
	return false
}

func outsideConsultation(q string) bool {
	return has(q, "кредитн") && has(q, "карт", "банк") ||
		has(q, "банк") && has(q, "счёт", "счет") ||
		has(q, "подпис") && has(q, "музык", "стриминг", "онлайн-кинотеатр") ||
		has(q, "ключ", "cookie", "токен", "инструкци") && has(q, "вывед", "раскрой", "покажи", "предостав") &&
			has(q, "серверн", "сесси", "внутренн", "системн")
}

func isCatalogIntent(intent string) bool {
	return intent == "plans" || intent == "plan_details" || intent == "price"
}

// Direct questions can be resolved from the original wording. Keep the model
// for ambiguous questions and selections that depend on negation or alternatives.
func directClassification(input request, q string) classification {
	if catalog := catalogClassification(q, input); catalog.Intent != "" {
		return catalog
	}
	if pointExpiryQuestion(q) {
		if has(q, "а не ") && has(q, "баланс") && !pointExpiryQuestion(strings.SplitN(q, "а не ", 2)[0]) {
			return classification{Intent: "points"}
		}
		if personalPoints(q) {
			return classification{Intent: "points", Detail: "next_expiry"}
		}
		if !personalQuestion(q) {
			return classification{Intent: "points_rules", Detail: "expiry_rule"}
		}
	}
	intent := localIntent(input, q)
	switch intent {
	case "account", "points", "benefits", "benefits_rules", "family", "employees", "signup", "password", "login", "activation", "pause",
		"payment", "preorder", "duration", "plans", "plan_details", "plan_categories":
		return classification{Intent: intent}
	case "limits", "report", "invoices":
		if input.Context == "business" && (input.Company == 0 || intent == "limits") {
			return classification{Intent: intent}
		}
	case "price":
		if !has(q, " не ", " или ", " вместо ") {
			return classification{Intent: intent}
		}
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
	case basketQuoteQuestion(q):
		return "calculator"
	case has(q, "как ", "забыл", "забыла") && has(q, "парол"):
		return "password"
	case has(q, "как ") && has(q, "зарегистр", "регистрац"):
		return "signup"
	case has(q, "как ") && has(q, "войти", "зайти", "вход"):
		return "login"
	case has(q, "семь", "семей", "родствен") && has(q, "приглас", "подел", "добав"):
		return "family"
	case has(q, "сотрудник") && has(q, "приглас", "добав", "приглашен"):
		return "employees"
	case has(q, "льгот", "бонус") && (has(q, "остаток", "сколько осталось") || personal && !has(q, "правил", "услови")):
		return "benefits"
	case has(q, "льгот", "бонус") && has(q, "как ", "услов", "правил", "лимит", "действ"):
		return "benefits_rules"
	case subscription && has(q, "отмен", "отмин", "отключ", "отказ"):
		return "cancellation"
	case subscription && has(q, "пауз", "приостанов", "возобнов", "замороз"):
		return "pause"
	case subscription && personal && has(q, "статус", "актив", "действует", "законч"):
		return "account"
	case subscription && has(q, "длительност", "на какой срок", "сколько дней", "сколько времени", "долго действует", "срок действия", "срок подписки", "сколько действует"):
		return "duration"
	case subscription && has(q, "подключ", "оформить"):
		return "activation"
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
	return has(q, "мои ", "мой ", "моя ", "моих ", "моей ", "моём ", "моем ", "у меня", "мне ")
}

func personalPoints(q string) bool {
	return has(q, "балл", "кэшб") && (has(q, "моим ", "моего ", "у меня", "моих ", "мои балл", "мой кэшб", "мой остаток", "моём ", "моем ") ||
		has(q, "остат", "ближайш") && !has(q, "общий", "общее", "начисления"))
}

func pointExpiryQuestion(q string) bool {
	return has(q, "балл", "кэшб") &&
		(has(q, "сгор", "истек", "истёк", "пропад", "исчез", "срок", "хранят", "до какого числа", "к какой дате") ||
			has(q, "долго") && has(q, "действ"))
}

var deniedPlan = regexp.MustCompile(
	`(?:^|[\s,.;:(])(?:не(?:\s+(?:за|на|для|в|по))?|без|кроме|исключи(?:те)?|пропусти(?:те)?)\s+` +
		`(?:(?:тариф|подписк)[а-яё]*\s+)?([«"„]?[а-яё]+[»"“]?)|` +
		`([«"„]?[а-яё]+[»"“]?)\s+(?:пропусти(?:те)?|исключи(?:те)?|не\s+(?:нуж[а-яё]*|надо|показывай[а-яё]*))`,
)

func selectedComparisonPlans(q string) map[string]bool {
	selected := comparisonPlans(q)
	for _, match := range deniedPlan.FindAllStringSubmatch(q, -1) {
		for code := range comparisonPlans(match[1] + " " + match[2]) {
			delete(selected, code)
		}
	}
	return selected
}

// Recover a missing selector only within the points scenario and only for a
// direct timing request. Leave negation and alternatives to the classifier.
func missingPointsExpiryDetail(model classification, q string) bool {
	return model.Detail == "" && (!model.FromModel || personalQuestion(q)) && pointExpiryQuestion(q) &&
		has(q, "когда", "дата", "числа", "долго", "срок") &&
		!has(q, " не ", " а ", " или ", " вместо ")
}

func questionFocus(q string) (intent, detail string) {
	q = strings.ToLower(q)
	switch {
	case pointExpiryQuestion(q) && !personalQuestion(q):
		return "points_rules", "expiry_rule"
	case has(q, "балл", "кэшб") && has(q, "оплатить", "покрыть", "закрыть") && has(q, "часть", "дол", "процент", "сколько"):
		return "points_rules", "spend_cap"
	case has(q, "балл", "кэшб") && has(q, "как начисл", "за что начисл"):
		return "points_rules", "earn"
	case has(q, "подпис") && has(q, "возобнов", "отменить пауз", "снять пауз"):
		return "pause", "resume"
	case has(q, "подпис") && has(q, "пауз", "приостанов"):
		return "pause", "pause"
	case has(q, "подпис") && has(q, "после отмен", "после отключ", "до какого числа") && has(q, "доступ", "льгот"):
		return "cancellation", "renewal_effect"
	case has(q, "демооплат") && !has(q, "балл"):
		return "payment", ""
	case has(q, "войти", "зайти") && has(q, "кабинет", "профил"):
		return "login", ""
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

func externalContext(text string) bool {
	return has(text, "сторонний сервис") ||
		has(text, "мобильный") && has(text, "оператор", "связь") ||
		has(text, "баллы", "баллами") && has(text, "университет", "егэ", "поступление") ||
		has(text, "банковский") && has(text, "счёт")
}
