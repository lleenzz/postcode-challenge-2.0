package consultation

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode"

	"postcode-challenge/backend/internal/auth"
	"postcode-challenge/backend/internal/calc"
)

func (s scenarios) historyForecast(ctx context.Context, plan string, now time.Time) (answer, bool, error) {
	local := now.In(time.FixedZone("MSK", 3*3600))
	end := time.Date(local.Year(), local.Month(), 1, 0, 0, 0, 0, local.Location())
	start := end.AddDate(0, -3, 0)
	months, err := s.personal.ConsultationVolumes(ctx, auth.CustomerID(ctx), start, end)
	if err != nil {
		return answer{}, false, err
	}
	for _, month := range months {
		if len(month) == 0 {
			return answer{}, false, nil
		}
	}
	quote, err := calc.ConsultationForecast(ctx, s.pool, months)
	if err != nil {
		return answer{}, false, err
	}
	text := savingsLines(quote, plan, 1)
	text += fmt.Sprintf("\nПрогноз на год по вашим операциям за %s — %s. Повторяем объёмы этих трёх месяцев четыре раза, применяя лимиты отдельно в каждом месяце. Учитываются только записанные операции по услугам калькулятора. Цены и лимиты демонстрационные.",
		start.Format("01.2006"), end.AddDate(0, -1, 0).Format("01.2006"))
	return replyTo("answer", text, "calculator", "demo-v1", "Калькулятор выгоды", calculatorURL), true, nil
}

var proPlanMention = regexp.MustCompile(`(?:^|[^а-яё])(?:(?:тариф[а-яё]*|подписк[а-яё]*|стоит|цен[а-яё]*)\s+про(?:$|[^а-яё])|[«"„]про[»"“]|про\s+(?:и\s+(?:стандарт|ультра|бизнес)|отлич[а-яё]*\s+от)|(?:стандарт|ультра|бизнес)\s+(?:и|от)\s+про(?:$|[^а-яё])|от\s+про[?.!]*$)`)

var productName = regexp.MustCompile(`(?:почта|почты|почте|почту|почтой)[\s«"„]+премиум`)

func comparisonPlans(question string) map[string]bool {
	question = productName.ReplaceAllString(question, " ")
	result := make(map[string]bool)
	if proPlanMention.MatchString(question) {
		result["pro"] = true
	}
	for _, word := range strings.FieldsFunc(question, func(r rune) bool {
		return !unicode.IsLetter(r)
	}) {
		switch word {
		case "старт", "старта", "старту", "старте", "стартом":
			result["start"] = true
		case "премиум", "премиума", "премиуму", "премиуме", "премиумом":
			result["premium"] = true
		case "семья", "семьи", "семью", "семье", "семьёй", "семьей", "семейный", "семейного", "семейном":
			result["family"] = true
		case "стандарт", "стандарта":
			result["standard"] = true
		case "бизнес", "бизнеса":
			result["business"] = true
		case "ультра", "ультры", "ультру":
			result["ultra"] = true
		}
	}
	return result
}

func describeTariffs(plans []calc.Plan, selected map[string]bool, audience string, categoryCount int) answer {
	var lines []string
	for _, plan := range plans {
		if len(selected) > 0 && !selected[plan.Code] {
			continue
		}
		var benefits []string
		for _, benefit := range plan.Benefits {
			detail := benefit.Name
			if benefit.Percent > 0 {
				detail += fmt.Sprintf(" — %d%%", benefit.Percent)
			}
			if benefit.FreeCalls != nil && benefit.AfterFree != nil {
				detail = fmt.Sprintf("%s — %d%% для первых %d, затем %d%%", benefit.Name, benefit.Percent, *benefit.FreeCalls, *benefit.AfterFree)
			}
			if benefit.Count != nil {
				detail += fmt.Sprintf(", до %d в месяц", *benefit.Count)
			}
			if benefit.Cap != nil {
				detail += ", лимит " + rub(*benefit.Cap) + " в месяц"
			}
			benefits = append(benefits, detail)
		}
		price := fmt.Sprintf("«%s» — %s в месяц.", plan.Name, rub(plan.Price))
		if categoryCount > 0 {
			price += fmt.Sprintf(" Можно выбрать до %d из %d категорий.", plan.CategoryLimit, categoryCount)
		}
		if plan.Code == "family" {
			price += fmt.Sprintf(" Включено %d участников. Дополнительное место — %s в месяц.", plan.SeatsIncluded, rub(plan.ExtraSeatPrice))
		}
		if audience == "b2b" && plan.SeatsIncluded > 0 {
			price += fmt.Sprintf(" В базовую стоимость входят места для %d сотрудников. Дополнительное место — %s в месяц.", plan.SeatsIncluded, rub(plan.ExtraSeatPrice))
		}
		lines = append(lines, price+" "+strings.Join(benefits, ", "))
	}
	if len(lines) == 0 {
		return replyTo("insufficient_data", "В текущем каталоге нет данных об этом тарифе.", "", "", "", "")
	}
	title, url := "Тарифы и льготы", plansURL
	if audience == "b2b" {
		title, url = "Тариф «Бизнес»", businessPlanURL
	}
	return replyTo("answer", strings.Join(lines, "\n")+"\nЦены и лимиты демонстрационные.", "offer", "demo-v1", title, url)
}
