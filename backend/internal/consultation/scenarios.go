package consultation

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"postcode-challenge/backend/internal/auth"
	"postcode-challenge/backend/internal/calc"
	"postcode-challenge/backend/internal/corp"
	"postcode-challenge/backend/internal/subscription"
)

type scenarios struct {
	pool        *pgxpool.Pool
	personal    *subscription.Service
	baskets     classifyBasket
	basketTerms []basketTerm
}

var serviceCode = map[string]string{
	"shipping": "shipping_discount", "packaging": "packaging_discount", "courier": "courier_discount",
	"redirect": "free_redirect", "press": "press_discount", "fulfillment": "po_box_or_fulfillment",
}

var (
	quantityPattern      = regexp.MustCompile(`(?i)(?:^|[\s,;])([0-9]{1,6}|один|одна|одно|два|две|три|четыре|пять|шесть|семь|восемь|девять|десять)\s*(посыл[а-яё]*|отправлен[а-яё]*|упаков[а-яё]*|конверт[а-яё]*|(?:вызов[а-яё]*\s+)?кур(?:[ьъ]ер|еьер|ьир)[а-яё]*|переадрес[а-яё]*|возврат[а-яё]*|фулфилмент[а-яё]*|газет[а-яё]*|журнал[а-яё]*|сотрудник[а-яё]*)`)
	operationPattern     = regexp.MustCompile(`(?i)(?:операци[а-яё]*|заказ[а-яё]*|чек[а-яё]*|сч[её]т[а-яё]*)\s*(?:номер\s*|[№#]\s*)?([0-9]{1,19})(?:[^0-9]|$)`)
	annualPattern        = regexp.MustCompile(`(?i)(?:^|[^а-яё])(?:на год|за год|в год|годов[а-яё]*|12 месяц[а-яё]*|двенадцать месяц[а-яё]*)(?:[^а-яё]|$)`)
	monthlyVolumePattern = regexp.MustCompile(`(?i)(?:в месяц|за месяц|каждый месяц|ежемесячно)`)
	monthPattern         = regexp.MustCompile(`\b[2-9][0-9]{3}-(?:0[1-9]|1[0-2])\b`)
	preorderQuestion     = regexp.MustCompile(`(?:^|[^а-яё])пред[ -]?запис[а-яё]*`)
)

func has(text string, words ...string) bool {
	for _, word := range words {
		if strings.Contains(text, word) {
			return true
		}
	}
	return false
}

func calculatorQuestion(q string) bool {
	return has(q, "выгод", "эконом", "окуп") &&
		has(q, "подпис", "премиум", "тариф", "посыл", "курьер", "переадрес")
}

func quantities(text string) (map[string]int, int, bool) {
	result := map[string]int{}
	seats := 0
	for _, item := range quantityPattern.FindAllStringSubmatch(text, -1) {
		n, err := strconv.Atoi(item[1])
		if err != nil {
			n = map[string]int{"один": 1, "одна": 1, "одно": 1, "два": 2, "две": 2, "три": 3, "четыре": 4, "пять": 5, "шесть": 6, "семь": 7, "восемь": 8, "девять": 9, "десять": 10}[item[1]]
		}
		if n > calc.MaxQuantity {
			return nil, 0, false
		}
		code := ""
		switch service := strings.ToLower(item[2]); {
		case has(service, "посыл", "отправлен"):
			code = "shipping_discount"
		case has(service, "упаков", "конверт"):
			code = "packaging_discount"
		case strings.HasPrefix(service, "кур") || strings.Contains(service, " кур"):
			code = "courier_discount"
		case has(service, "переадрес", "возврат"):
			code = "free_redirect"
		case has(service, "газет", "журнал"):
			code = "press_discount"
		case has(service, "фулфилмент"):
			code = "po_box_or_fulfillment"
		case has(service, "сотрудник"):
			seats += n
			if seats > calc.MaxQuantity {
				return nil, 0, false
			}
			continue
		}
		result[code] += n
		if result[code] > calc.MaxQuantity {
			return nil, 0, false
		}
	}
	return result, seats, true
}

func requestedMonth(text string, now time.Time) (string, bool) {
	if value := monthPattern.FindString(text); value != "" {
		return value, true
	}
	now = now.In(time.FixedZone("MSK", 3*3600))
	switch {
	case has(text, "прошл", "предыдущ") && has(text, "месяц"):
		return now.AddDate(0, 0, 1-now.Day()).AddDate(0, -1, 0).Format("2006-01"), true
	case has(text, "этот месяц", "текущ"):
		return now.Format("2006-01"), true
	default:
		return now.Format("2006-01"), false
	}
}

func consultationMonth(q, period string, now time.Time) (string, bool) {
	if explicit := monthPattern.FindString(q); explicit != "" {
		return explicit, true
	}
	switch period {
	case "previous_month":
		return requestedMonth("прошлый месяц", now)
	case "current_month":
		return requestedMonth("текущий месяц", now)
	default:
		return requestedMonth(q, now)
	}
}

func replyTo(kind, body, topic, version, title, url string) answer {
	result := answer{Kind: kind, Text: body, Topic: topic, Sources: []source{}}
	if url != "" {
		result.Sources = append(result.Sources, source{topic, version, title, url})
	}
	return result
}

func rub(value int64) string {
	sign := ""
	if value < 0 {
		sign = "−"
		value = -value
	}
	return fmt.Sprintf("%s%d,%02d ₽", sign, value/100, value%100)
}

func date(value *time.Time) string {
	if value == nil {
		return ""
	}
	return value.In(time.FixedZone("MSK", 3*3600)).Format("02.01.2006")
}

func ruleContext(input request, now time.Time) (string, string, string) {
	q := strings.ToLower(input.Question)
	mentioned := comparisonPlans(q)
	audience, plan := "b2c", ""
	switch {
	case mentioned["business"], input.Context == "business" && len(mentioned) == 0,
		has(q, "корпоратив", "фулфилмент", "сотрудник"):
		audience, plan = "b2b", "business"
	case len(mentioned) == 1:
		for code := range mentioned {
			plan = code
		}
	}
	if input.Previous == "calculator" && input.PreviousAnnual && plan == "" && quantityPattern.MatchString(q) {
		plan = input.PreviousPlan
		if plan == "business" {
			audience = "b2b"
		}
	}
	on := now.In(time.FixedZone("MSK", 3*3600)).Format("2006-01-02")
	if month, explicit := requestedMonth(q, now); input.Context == "public" && explicit && month < on[:7] && has(q, "тариф", "стоил", "услови") {
		on = month + "-01"
	}
	return audience, plan, on
}

func (s scenarios) respond(ctx context.Context, rules []rule, provider classifyIntent, input request) (answer, error) {
	q := strings.ToLower(input.Question)
	if result, handled, err := s.compositeBasket(ctx, input, q); handled {
		return result, err
	}
	model, query, response := interpret(ctx, provider, input)
	if response != nil {
		return *response, nil
	}
	now := time.Now()
	annual := model.Period == "year" || model.Period != "month" && annualPattern.MatchString(q)
	compared := comparisonPlans(q)
	if !model.FromModel && len(compared) >= 2 && !has(q, "выгод", "эконом", "окуп") && has(q, "отлич", "разниц", "сравн", "различ") {
		model.Intent = "compare"
	}
	explicitMonthly := monthlyVolumePattern.MatchString(q)
	continuation := input.Previous == "calculator" && input.PreviousAnnual && calculatorContinuation(input, q)
	annual = annual || continuation
	if continuation {
		model.Intent = "calculator"
	}
	var operation int64
	if match := operationPattern.FindStringSubmatch(q); len(match) != 0 {
		if value, err := strconv.ParseInt(match[1], 10, 64); err == nil {
			operation = value
		}
	}
	if input.Context == "business" {
		switch model.Intent {
		case "account", "report", "operations", "invoices", "limits":
			return s.business(ctx, q, input, operation, model)
		}
	}
	month, hasPeriod := consultationMonth(q, model.Period, now)
	if input.Context == "personal" && (model.Intent == "account" || model.Intent == "operations" ||
		model.Intent == "points" || model.Intent == "benefits") {
		if model.Intent == "operations" && operation == 0 && !hasPeriod {
			return replyTo("clarification", "Какую операцию проверить? Укажите её номер или месяц.", "operations", "", "", ""), nil
		}
		if model.Period == "year" && model.Detail != "next_expiry" {
			return replyTo("clarification", "За какой месяц показать данные из истории?", model.Intent, "", "", ""), nil
		}
		if hasPeriod && operation == 0 && model.Intent != "account" && model.Detail != "next_expiry" {
			return s.personalPeriod(ctx, month, model.Intent == "points")
		}
		return s.personalReply(ctx, q, operation, model)
	}
	audience, plan, ruleDate := ruleContext(input, now)
	if model.Intent == "price" && model.Plan == "" && len(compared) > 1 && has(q, "не ") {
		return replyTo("clarification", "Для какого тарифа посчитать стоимость?", "", "", "", ""), nil
	}
	if input.Previous == "price" && model.Intent == "price" && !model.FromModel && model.Period != "" && len(compared) == 0 {
		for _, code := range input.PreviousPlans {
			compared[code] = true
		}
	}
	if model.Intent == "price" && len(compared) > 1 && !has(q, "не ") {
		model.Plan = ""
		plan = ""
	}
	if isCatalogIntent(model.Intent) && model.Plan != "" && model.Intent != "plans" {
		plan = model.Plan
		compared = map[string]bool{plan: true}
		audience = "b2c"
		if plan == "business" {
			audience = "b2b"
		}
	}

	historicalTerms := ruleDate[:7] < now.In(time.FixedZone("MSK", 3*3600)).Format("2006-01")
	rules = applicableRules(rules, audience, plan, ruleDate)
	if historicalTerms && len(rules) == 0 {
		return replyTo("insufficient_data", "В базе знаний нет правил за "+month+".", "", "", "", ""), nil
	}
	if annual && model.Intent == "calculator" {
		volumes, seats, valid := quantities(q)
		wantHistory := valid && len(volumes) == 0 && seats == 0 && input.Context == "personal" && audience == "b2c"
		if wantHistory {
			forecast, available, err := s.historyForecast(ctx, plan, now)
			if err != nil || available {
				return forecast, err
			}
		}
		result, err := s.annualComparison(ctx, q, audience, plan, explicitMonthly, continuation)
		if err == nil && wantHistory {
			result.Text += "\nВ вашей истории недостаточно данных за три завершённых месяца."
		}
		return result, err
	}
	if model.Intent == "plan_details" || model.Intent == "plan_categories" {
		if historicalTerms {
			return replyTo("insufficient_data", "В каталоге доступен только текущий состав тарифов.", "", "", "", ""), nil
		}
		plans, err := calc.ConsultationPlans(ctx, s.pool, audience)
		if err != nil {
			return answer{}, err
		}
		if model.Intent == "plan_categories" {
			for _, selected := range plans {
				if !compared[selected.Code] {
					continue
				}
				categories, err := calc.ConsultationCategories(ctx, s.pool, audience)
				if err != nil {
					return answer{}, err
				}
				if len(categories) == 0 {
					break
				}
				body := fmt.Sprintf("В тарифе «%s» можно выбрать до %d из %d категорий. Доступны %s.",
					selected.Name, selected.CategoryLimit, len(categories), strings.Join(categories, ", "))
				if selected.Assumption {
					body += " Условия демонстрационные."
				}
				return replyTo("answer", body, "", "demo-v1", "Категории тарифа «"+selected.Name+"»", "/plans/"+selected.Code+"#tariff-categories"), nil
			}
			return replyTo("insufficient_data", "В текущем каталоге нет списка категорий для этого тарифа.", "", "", "", ""), nil
		}
		return describeTariffs(plans, compared, audience), nil
	}
	if model.Intent == "compare" && !historicalTerms {
		if len(compared) < 2 {
			return replyTo("clarification", "Какие два тарифа сравнить?", "", "", "", ""), nil
		}
		if compared["business"] {
			return replyTo("insufficient_data", "«Бизнес» — корпоративный тариф со стоимостью, которая зависит от числа сотрудников. Консультант сравнивает личные тарифы между собой. Условия для компании доступны в разделе корпоративного тарифа.", "", "demo-v1", "Условия для бизнеса", companyTermsURL), nil
		}
		plans, err := calc.ConsultationPlans(ctx, s.pool, "b2c")
		if err != nil {
			return answer{}, err
		}
		return compareTariffs(plans, compared), nil
	}
	if model.Intent == "calculator" && operation == 0 && !has(q, "мои ", "моя ", "мой ", "у меня", "балл", "остаток") {
		volumes, seats, valid := quantities(q)
		if !valid {
			return replyTo("clarification", "Укажите до 10 000 единиц каждой услуги за месяц.", "calculator", "", "", ""), nil
		}
		if input.Previous == "calculator" && input.PreviousService != "" {
			if n, err := strconv.Atoi(strings.Trim(q, " ?!.,")); err == nil {
				if n < 0 || n > calc.MaxQuantity {
					return replyTo("clarification", "Укажите до 10 000 единиц услуги за месяц.", "calculator", "", "", ""), nil
				}
				volumes[serviceCode[input.PreviousService]] = n
			}
		}
		if len(volumes) > 0 || seats > 0 {
			if seats > 0 || has(q, "бизнес", "компани") || volumes["po_box_or_fulfillment"] > 0 {
				audience = "b2b"
			}
			if audience == "b2b" && (volumes["free_redirect"] > 0 || volumes["press_discount"] > 0) {
				return replyTo("clarification", "Сравниваем личные или корпоративный тариф? Укажите услуги для выбранной аудитории.", "calculator", "", "", ""), nil
			}
			quote, err := calc.ConsultationQuote(ctx, s.pool, audience, volumes, seats)
			if err != nil {
				return answer{}, err
			}
			return replyTo("answer", monthlySavings(quote), "calculator", "demo-v1", "Калькулятор выгоды", calculatorURL), nil
		}
	}
	result := resolveConsultation(rules, model, query, input.Context)
	if len(result.Sources) > 0 && result.Sources[0].ID == "calculator" {
		result.Kind = "clarification"
		if result.Service == "" {
			for _, item := range []struct{ service, keyword string }{
				{"shipping", "посыл"}, {"shipping", "отправлен"}, {"packaging", "упаков"}, {"courier", "курьер"},
				{"redirect", "переадрес"}, {"press", "газет"}, {"fulfillment", "фулфилмент"},
			} {
				if has(q, item.keyword) {
					result.Service = item.service
					break
				}
			}
		}
		service := map[string]string{"shipping": "отправлений", "packaging": "упаковок", "courier": "вызовов курьера", "redirect": "переадресаций", "press": "подписок на прессу", "fulfillment": "услуг фулфилмента"}[result.Service]
		result.Topic = "calculator"
		if service != "" {
			result.Text = "Сколько " + service + " у вас за месяц?"
		} else {
			result.Text = "Какой объём услуг за месяц рассчитать? Например, «5 посылок и 2 вызова курьера»."
		}
	}
	if len(result.Sources) > 0 && result.Sources[0].ID == "offer" &&
		(model.Intent == "price" || model.Intent == "plans") {
		if historicalTerms {
			return replyTo("insufficient_data", "В каталоге доступны только текущие тарифы и цены.", "", "", "", ""), nil
		}
		seats := 0
		if audience == "b2b" && model.Intent == "price" {
			var valid bool
			_, seats, valid = quantities(q)
			if !valid {
				return replyTo("clarification", "Укажите до 10 000 сотрудников.", "", "", "", ""), nil
			}
		}
		quote, err := calc.ConsultationQuote(ctx, s.pool, audience, nil, seats)
		if err != nil {
			return answer{}, err
		}
		if model.Intent == "price" {
			result.Topic = "price"
			result.Annual = annual
			result.Plan = plan
			if len(compared) > 1 {
				filtered := make([]calc.Estimate, 0, len(compared))
				for _, item := range quote.Plans {
					if compared[item.Code] {
						filtered = append(filtered, item)
						result.Plans = append(result.Plans, item.Code)
					}
				}
				quote.Plans = filtered
			}
		}
		if annual && model.Intent == "price" {
			result.Text = annualPrices(quote.Plans, plan)
		} else {
			result.Text = tariffAnswer(quote.Plans, model.Intent, plan)
		}
		if audience == "b2b" && model.Intent == "price" && seats == 0 {
			result.Text += "\nЭто базовая стоимость. Для точной суммы укажите число сотрудников."
		}
		if audience == "b2c" {
			result.Sources = []source{{"offer", "demo-v1", "Тарифы и льготы", plansURL}}
		} else {
			result.Sources = []source{{"offer", "demo-v1", "Тариф «Бизнес»", businessPlanURL}}
		}
	}
	return result, nil
}

func (s scenarios) annualComparison(ctx context.Context, question, audience, plan string, monthly, continuing bool) (answer, error) {
	volumes, seats, valid := quantities(question)
	result := replyTo("clarification", "", "calculator", "demo-v1", "Калькулятор выгоды", calculatorURL)
	result.Annual, result.Plan = true, plan
	if !valid {
		result.Text = "Укажите до 10 000 единиц каждой услуги за месяц."
		return result, nil
	}
	if monthly || continuing && !annualPattern.MatchString(question) {
		if len(volumes) > 0 || seats > 0 {
			if seats > 0 || volumes["po_box_or_fulfillment"] > 0 {
				audience = "b2b"
			}
			if audience == "b2b" && (volumes["free_redirect"] > 0 || volumes["press_discount"] > 0) {
				result.Text = "Какие услуги нужно учесть для корпоративного тарифа?"
				return result, nil
			}
			quote, err := calc.ConsultationQuote(ctx, s.pool, audience, volumes, seats)
			if err != nil {
				return answer{}, err
			}
			result.Kind, result.Annual, result.Plan = "answer", false, ""
			result.Text = annualSavings(quote, plan)
			return result, nil
		}
	}
	quote, err := calc.ConsultationQuote(ctx, s.pool, audience, nil, 0)
	if err != nil {
		return answer{}, err
	}
	result.Text = annualPrices(quote.Plans, plan) +
		"\nЧтобы посчитать вашу выгоду за год, укажите обычный объём услуг за месяц. Например, «5 посылок и 2 вызова курьера»."
	return result, nil
}

func annualPrices(plans []calc.Estimate, code string) string {
	var lines []string
	for _, plan := range plans {
		if code == "" || plan.Code == code {
			lines = append(lines, fmt.Sprintf("%s — %s за 12 месяцев.", plan.Name, rub(plan.Price*12)))
		}
	}
	if len(lines) == 0 {
		return "В текущем каталоге нет данных об этом тарифе."
	}
	return strings.Join(lines, "\n") + "\nОценка за 12 ежемесячных платежей по текущим демонстрационным ценам."
}

func annualSavings(quote calc.Quote, code string) string {
	return savingsLines(quote, code, 12) + "\nПрогноз при одинаковом объёме услуг каждый месяц. Цены и лимиты демонстрационные."
}

func monthlySavings(quote calc.Quote) string {
	var lines []string
	for _, plan := range quote.Plans {
		lines = append(lines, fmt.Sprintf("%s — подписка %s, итог после оплаты %s.", plan.Name, rub(plan.Price), rub(plan.Net)))
	}
	return "Сравнение за месяц. Цены и лимиты — демодопущения.\n" + strings.Join(lines, "\n") + "\n" + quote.Explanation
}

func savingsLines(quote calc.Quote, code string, multiplier int64) string {
	var lines []string
	for _, plan := range quote.Plans {
		if code != "" && plan.Code != code {
			continue
		}
		net := "подписка окупается без дополнительной экономии"
		if plan.Net > 0 {
			net = "экономия после оплаты " + rub(plan.Net*multiplier)
		} else if plan.Net < 0 {
			net = "подписка дороже полученных льгот на " + rub(-plan.Net*multiplier)
		}
		lines = append(lines, fmt.Sprintf("%s — подписка %s за год, льготы на %s, %s.", plan.Name, rub(plan.Price*multiplier), rub(plan.Total*multiplier), net))
	}
	if len(lines) == 0 {
		return "В текущем каталоге нет данных об этом тарифе."
	}
	return strings.Join(lines, "\n")
}

func tariffAnswer(plans []calc.Estimate, intent, code string) string {
	items := make([]string, 0, len(plans))
	for _, plan := range plans {
		if intent == "plans" {
			items = append(items, plan.Name)
		} else if code == "" || plan.Code == code {
			items = append(items, plan.Name+" — "+rub(plan.Price)+" в месяц.")
		}
	}
	if len(items) == 0 {
		return "В текущем каталоге нет данных об этом тарифе."
	}
	if intent == "plans" {
		return "Доступные тарифы: «" + strings.Join(items, "», «") + "»."
	}
	return strings.Join(items, "\n") + "\nЦены демонстрационные."
}

var decisions = map[string]string{
	"bonus_applied":           "Применена льгота по тарифу.",
	"bonus_cap":               "Применена льгота по тарифу. После этой операции денежный лимит исчерпан.",
	"bonus_zero":              "По результату расчёта скидка составила 0 ₽.",
	"extra_applied":           "Применена выбранная льгота в пределах доступного лимита.",
	"meeting_applied":         "Применено предложение «Почта.Встреча».",
	"points_no_rate":          "Для этого заказа не действовала ставка начисления баллов.",
	"points_earned":           "Баллы начислены на оплаченную сумму в пределах лимита.",
	"points_cap":              "Доступный лимит начисления баллов исчерпан.",
	"points_spent_and_earned": "Часть заказа оплачена баллами. Начисление рассчитано на оплаченную деньгами сумму.",
	"company_extra":           "Применена выбранная дополнительная льгота компании.",
	"company_discount":        "Применена скидка по корпоративному тарифу.",
	"company_both":            "Применены корпоративная скидка и выбранная дополнительная льгота.",
	"company_no_rule":         "У корпоративного тарифа нет базовой скидки для этой услуги.",
	"company_cap":             "Денежный лимит корпоративной скидки исчерпан.",
	"points_rounded":          "После округления начисление на оплаченную сумму равно нулю.",
	"company_no_discount":     "По результату расчёта корпоративная скидка составила 0 ₽.",
}

func decision(code, version string) string {
	if message := decisions[code]; message != "" && version == "demo-v1" {
		return message
	}
	return "Точная причина неизвестна: в истории нет применимой версии правила."
}

func (s scenarios) personalReply(ctx context.Context, q string, operation int64, model classification) (answer, error) {
	user := auth.CustomerID(ctx)
	if operation > 0 {
		points := model.Detail == "cashback_order" || model.Intent == "points" ||
			model.Detail == "" && has(q, "заказ") || !model.FromModel && has(q, "балл", "кэшб")
		kind := "usage"
		if points {
			kind = "points"
		} else if model.Detail == "extra_usage" || model.Detail == "" && has(q, "дополнительная операция", "дополнительную операцию") ||
			!model.FromModel && has(q, "семейн", "дополнительн", "встреча") {
			kind = "extra"
		}
		item, found, err := s.personal.ConsultationOperation(ctx, user, operation, kind)
		if err != nil {
			return answer{}, err
		}
		url, title := historyURL, "История использования"
		if points {
			url, title = cashbackURL, "Баллы и история заказов"
		} else if kind == "extra" {
			url, title = benefitsURL, "Дополнительные льготы"
		}
		if !found {
			return replyTo("insufficient_data", "Операция недоступна. Проверьте номер и тип операции в кабинете.", "operation", "", title, url), nil
		}
		body := fmt.Sprintf("Операция №%d. %s", operation, decision(item.Decision, item.Version))
		if points {
			body += fmt.Sprintf(" Начислено %s, списано %s в эквиваленте баллов.", rub(item.Earned), rub(item.Spent))
			if item.Refunded != nil {
				body += " Заказ возвращён " + date(item.Refunded) + "."
			} else if item.Expiry != nil && item.Earned > 0 {
				body += " Срок начисления до " + date(item.Expiry) + "."
			}
		} else {
			body += " Экономия " + rub(item.Saved) + "."
		}
		result := replyTo("answer", body, "operation", item.Version, title, url)
		result.Operation = operation
		if item.Version == "demo-v1" {
			rulesURL := benefitTermsURL
			if points {
				rulesURL = pointsTermsURL
			}
			result.Sources = append(result.Sources, source{"decision", item.Version, "Правила операции", rulesURL})
		}
		return result, nil
	}
	facts, err := s.personal.Consultation(ctx, user)
	if err != nil {
		return answer{}, err
	}
	if model.Intent == "points" {
		body := "Доступно баллов на " + rub(facts.Points) + "."
		if facts.PointsExpiry != nil {
			body += " Ближайшее сгорание " + date(facts.PointsExpiry) + "."
		}
		if model.Detail == "next_expiry" {
			if facts.PointsExpiry == nil {
				return replyTo("insufficient_data", "В кабинете нет ближайшей даты сгорания баллов.", "points", "demo-v1", "Баллы и история заказов", cashbackURL), nil
			}
			body = "Ближайшая дата сгорания баллов — " + date(facts.PointsExpiry) + "."
		}
		return replyTo("answer", body, "points", "demo-v1", "Баллы и история заказов", cashbackURL), nil
	}
	plan := facts.PlanName
	if plan == "" {
		plan = map[string]string{"standard": "Стандарт", "pro": "Про", "ultra": "Ультра"}[facts.Plan]
	}
	status := map[string]string{"trial": "пробный период", "active": "активен", "paused": "на паузе", "cancelled": "продление отключено", "expired": "истёк", "pending": "ожидает оплаты"}[facts.Status]
	body := "У вас нет собственной подписки."
	if plan != "" {
		body = fmt.Sprintf("Тариф «%s», статус: %s.", plan, status)
		if facts.End != nil {
			body += " Конец периода " + date(facts.End) + "."
		}
	}
	if model.Intent == "account" {
		return replyTo("answer", body, "account", "demo-v1", "Подписка", subscriptionURL), nil
	}
	if facts.Shared {
		body += " Общий остаток выбранных семейных льгот: " + rub(facts.SharedRemaining) + "."
	}
	for _, benefit := range facts.Benefits {
		if !benefit.Available {
			continue
		}
		body += "\n" + benefit.Name
		if benefit.Remaining != nil {
			body += fmt.Sprintf(" · осталось %d", *benefit.Remaining)
		}
		if benefit.RemainingCap != nil {
			body += " · доступно " + rub(*benefit.RemainingCap)
		}
	}
	return replyTo("answer", body, "benefits", "demo-v1", "Льготы и лимиты", benefitsURL), nil
}

func (s scenarios) personalPeriod(ctx context.Context, month string, points bool) (answer, error) {
	start, err := time.ParseInLocation("2006-01", month, time.FixedZone("MSK", 3*3600))
	if err != nil {
		return answer{}, err
	}
	facts, err := s.personal.ConsultationPeriod(ctx, auth.CustomerID(ctx), start, start.AddDate(0, 1, 0), points)
	if err != nil {
		return answer{}, err
	}
	if points {
		body := fmt.Sprintf("За %s по своим невозвращённым операциям: начислено %s, списано %s в эквиваленте баллов.", month, rub(facts.Earned), rub(facts.Spent))
		return replyTo("answer", body, "points", "demo-v1", "Баллы и история заказов", cashbackURL), nil
	}
	body := fmt.Sprintf("За %s: ваших операций %d, экономия %s.", month, facts.Operations, rub(facts.Saved))
	return replyTo("answer", body, "benefits", "demo-v1", "История использования", historyURL), nil
}

func (s scenarios) business(ctx context.Context, q string, input request, operation int64, model classification) (answer, error) {
	if input.Company == 0 {
		return replyTo("clarification", "Какую компанию проверить? Выберите её в корпоративном кабинете.", "", "", "", ""), nil
	}
	month, _ := consultationMonth(q, model.Period, time.Now())
	topic := model.Intent
	if topic == "account" {
		return replyTo("clarification", "Что проверить по компании: операции, лимиты, счета или отчёт за месяц?", "", "", "", ""), nil
	}

	if model.Period == "year" && (topic == "report" || topic == "operations" || topic == "invoices") {
		return replyTo("clarification", "За какой месяц проверить данные выбранной компании?", topic, "", "", ""), nil
	}
	result, err := corp.Consultation(ctx, s.pool, input.Company, auth.CustomerID(ctx), topic, month, operation)
	if err != nil {
		return answer{}, err
	}
	if !result.Allowed {
		return replyTo("insufficient_data", "Эти данные недоступны для вашей роли в выбранной компании.", "", "", "", ""), nil
	}
	switch topic {
	case "invoices":
		if !result.Found {
			return replyTo("insufficient_data", "Счёт не найден в выбранной компании.", topic, "", "Счета", invoicesURL), nil
		}
		state := map[string]string{"issued": "выставлен", "paid": "оплачен (имитация)"}[result.InvoiceStatus]
		return replyTo("answer", fmt.Sprintf("Счёт №%d на %s, статус: %s.", result.InvoiceID, rub(result.Charged), state), topic, "demo-v1", "Счета", invoicesURL), nil
	case "limits":
		body := "Персональный лимит не задан."
		if result.EmployeeRemaining != nil {
			body = "Остаток персонального лимита: " + rub(*result.EmployeeRemaining) + "."
		}
		if result.CompanyRemaining != nil {
			body += " Остаток общего лимита: " + rub(*result.CompanyRemaining) + "."
		}
		if result.Role == "company_user" {
			return replyTo("answer", body, topic, "demo-v1", "Корпоративный кабинет", businessURL), nil
		}
		return replyTo("answer", body, topic, "demo-v1", "Лимиты", limitsURL), nil
	case "report", "operations":
		url, title := reportsURL, "Отчёты"
		if result.Role == "company_user" || topic == "operations" {
			url, title = businessURL, "Корпоративный кабинет"
		}
		if !result.Found {
			return replyTo("insufficient_data", "Операция недоступна. Проверьте номер в выбранной компании.", topic, "", title, url), nil
		}
		if operation > 0 {
			body := fmt.Sprintf("Операция №%d. Расход %s, экономия %s. %s", operation, rub(result.Charged), rub(result.Saved), decision(result.Decision, result.Version))
			response := replyTo("answer", body, topic, result.Version, title, url)
			response.Operation = operation
			if result.Version == "demo-v1" {
				response.Sources = append(response.Sources, source{"decision", result.Version, "Правила операции", companyTermsURL})
			}
			return response, nil
		}
		body := fmt.Sprintf("За %s: операций %d, расходы %s, экономия %s.", month, result.Operations, rub(result.Charged), rub(result.Saved))
		return replyTo("answer", body, topic, "demo-v1", title, url), nil
	default:
		return replyTo("clarification", "Что проверить по компании: операции, лимиты, счета или отчёт за месяц?", "", "", "", ""), nil
	}
}
