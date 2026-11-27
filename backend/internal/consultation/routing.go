package consultation

import (
	"regexp"
	"strconv"
	"strings"
)

var periodFollowup = regexp.MustCompile(`^(?:а )?(?:(?:за |в )?(?:прошл[а-яё]*|текущ[а-яё]*|этот|этом|предыдущ[а-яё]*) месяц[а-яё]*|[2-9][0-9]{3}-[0-9]{2})[?!.]*$`)

func calculatorContinuation(input request, q string) bool {
	if input.Previous != "calculator" {
		return false
	}
	if _, err := strconv.Atoi(strings.Trim(q, " ?!.,")); err == nil {
		return input.PreviousService != ""
	}
	rest := quantityPattern.ReplaceAllString(q, " ")
	for _, separator := range []string{" и ", ",", ";", "?", ".", "!"} {
		rest = strings.ReplaceAll(rest, separator, " ")
	}
	return quantityPattern.MatchString(q) && strings.TrimSpace(rest) == ""
}

func outsideProduct(q string) bool {
	return has(q, "отслед", "трек-номер", "трек номер") ||
		has(q, "где ", "статус ") && has(q, "посыл", "отправлен") && !has(q, "льгот", "скидк", "выгод")
}

func explicitCalculator(q string) bool {
	return calculatorQuestion(q) && has(q, "премиум", "подпис", "тариф", "посыл", "отправлен") &&
		!has(q, "телефон", "рецепт", "фильм")
}

func localIntent(input request, q string) string {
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
	case subscription && has(q, "отмен", "отмин", "отключ", "отказ"):
		return "cancellation"
	case subscription && has(q, "пауз", "приостанов", "возобнов", "замороз"):
		return "pause"
	case subscription && has(q, "подключ", "оформить"):
		return "activation"
	case subscription && personal && has(q, "статус", "действует", "законч"):
		return "account"
	case subscription && has(q, "тариф", "услов", "цен", "стоит", "срок", "вид", "подписка", "подписки"):
		return "offer"
	case has(q, "балл", "кэшб"):
		if personal || has(q, "остаток") {
			return "points"
		}
		return "points_rules"
	case has(q, "льгот", "бонус") && personal:
		return "benefits"
	case has(q, "льгот", "бонус") && has(q, "как ", "услов", "правил", "лимит"):
		return "benefits_rules"
	case has(q, "семь", "семейн", "родствен") && has(q, "приглас", "подел", "добав"):
		return "family"
	case has(q, "сотрудник") && has(q, "приглас", "добав"):
		return "employees"
	case has(q, "демооплат") || has(q, "имитац") && has(q, "оплат"):
		return "payment"
	case input.Context != "public" && operationPattern.MatchString(q):
		return "operations"
	case input.Context == "business" && has(q, "расход", "потрат", "отчёт", "отчет") && has(q, "компани", "месяц", "период"):
		return "report"
	case input.Context == "business" && has(q, "лимит") && has(q, "остат", "компани", "сотрудник", "персональн"):
		return "limits"
	}
	return ""
}

func personalQuestion(q string) bool {
	return has(q, "мои ", "мой ", "моя ", "моих ", "моей ", "у меня", "мне ")
}

func pointExpiryQuestion(q string) bool {
	return has(q, "сгор", "долго действ", "срок") && has(q, "балл", "кэшб")
}

func passageMatches(query, passage string, keywords []string) bool {
	query, passage = strings.ToLower(query), strings.ToLower(passage)
	if pointExpiryQuestion(query) {
		return has(passage, "шесть календарных месяцев") && has(passage, "балл")
	}
	for _, keyword := range keywords {
		if strings.Contains(query, keyword) && strings.Contains(passage, keyword) {
			return true
		}
	}
	return false
}
