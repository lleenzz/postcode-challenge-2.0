package consultation

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"postcode-challenge/backend/internal/calc"
)

const basketURL = "http://ai-service:8081/classify-basket"
const maxBasketQuantities = 12

// Amounts and identifiers never leave Go. The model sees only approved words
// and position markers, which it associates with the supplied catalog.
var basketTokens = regexp.MustCompile(`(?i)(?:https?://|www\.)[^\s]+|[^\s@]+@[^\s@]+|[+\-−–][0-9]+|[\p{L}\p{N}]+|[,.;!?:]`)

var basketVocabulary = map[string]string{
	"отправляю": "отправляю", "отправляем": "отправляю", "отправил": "отправил", "отправлял": "отправил",
	"отправляете": "отправляю",
	"получаю":     "получаю", "получаем": "получаю", "получил": "получил", "получала": "получил",
	"получения": "получение", "получений": "получение", "полученных": "получение", "входящих": "входящих",
	"исходящих": "исходящих", "входящие": "входящие", "исходящие": "исходящие",
	"продлеваю": "продлеваю", "продлевал": "продлеваю", "продление": "продление", "продления": "продление",
	"хранение": "хранение", "хранения": "хранение", "день": "день", "дня": "дня", "дней": "дней",
	"платно": "платно", "платных": "платных", "платную": "платных", "бесплатно": "бесплатно",
	"каждый": "каждый", "ежемесячно": "ежемесячно", "месяцев": "месяцев", "раза": "раз", "раз": "раз",
	"пользуюсь": "пользуюсь", "понадобилось": "понадобилось",
	"вызываю": "вызываю", "доставок": "доставок", "возвратов": "возвратов",
	"осторожно": "осторожно", "отметок": "отметок", "сотрудников": "сотрудник", "мест": "мест", "нет": "нет",
	"выгоднее": "выгоднее", "подойдет": "подойдет", "порекомендуй": "порекомендуй",
	"или": "или", "либо": "либо", "иначе": "иначе", "вместо": "вместо", "без": "без",
}

var basketNumberWords = map[string]int{"ноль": 0, "один": 1, "одна": 1, "одно": 1, "одну": 1, "два": 2, "две": 2,
	"три": 3, "четыре": 4, "пять": 5, "шесть": 6, "семь": 7, "восемь": 8, "девять": 9,
	"десять": 10, "одиннадцать": 11, "двенадцать": 12, "тринадцать": 13, "четырнадцать": 14,
	"пятнадцать": 15, "шестнадцать": 16, "семнадцать": 17, "восемнадцать": 18, "девятнадцать": 19,
	"двадцать": 20, "тридцать": 30, "сорок": 40, "пятьдесят": 50, "шестьдесят": 60, "семьдесят": 70,
	"восемьдесят": 80, "девяносто": 90, "сто": 100, "двести": 200, "триста": 300, "четыреста": 400,
	"пятьсот": 500, "шестьсот": 600, "семьсот": 700, "восемьсот": 800, "девятьсот": 900, "тысяча": 1000,
}

var signedBasketNumber = strings.NewReplacer("−", "-", "–", "-")

func basketNumber(tokens []string) (value, width int) {
	number, err := strconv.Atoi(signedBasketNumber.Replace(tokens[0]))
	if err == nil {
		return number, 1
	}
	if errors.Is(err, strconv.ErrRange) {
		return calc.MaxQuantity + 1, 1
	}
	value, ok := basketNumberWords[tokens[0]]
	if !ok {
		return 0, 0
	}
	width = 1
	for step := value; width < len(tokens) && step >= 20 && step%10 == 0; width++ {
		tail := basketNumberWords[tokens[width]]
		if tail <= 0 || tail >= step || step < 100 && tail >= 10 || step < 1000 && tail >= 100 {
			break
		}
		value += tail
		step = tail
	}
	return value, width
}

type basketClassification struct {
	// One entry per marker. Positive values select a catalog service by its
	// one-based index, zero omits a number and minus one denotes seats.
	Assignments []int `json:"assignments"`
	Monthly     bool  `json:"monthly"`
}

type classifyBasket func(context.Context, string, []calc.ConsultationService, int) (basketClassification, bool)

func basketText(question string, services []calc.ConsultationService, terms []basketTerm) (string, []int) {
	approved := make(map[string]string)
	for _, service := range services {
		for _, word := range basketTokens.FindAllString(strings.ToLower(service.Name), -1) {
			approved[word] = word
		}
	}
	var words []string
	var values []int
	for tokens := basketTokens.FindAllString(strings.ReplaceAll(question, "ё", "е"), -1); len(tokens) > 0; {
		value, width := basketNumber(tokens)
		if width > 0 {
			values = append(values, value)
			words = append(words, "q"+strconv.Itoa(len(values)))
			tokens = tokens[width:]
			continue
		}
		if word := basketWord(tokens[0], approved, terms); word != "" {
			words = append(words, word)
		}
		tokens = tokens[1:]
	}
	return strings.Join(words, " "), values
}

func basketWord(token string, approved map[string]string, terms []basketTerm) string {
	for _, glossary := range []map[string]string{basketVocabulary, vocabulary, approved} {
		if word := glossary[token]; word != "" {
			return word
		}
	}
	if strings.Contains(",.;!?:", token) {
		return token
	}
	for _, term := range terms {
		for _, stem := range term.Terms {
			if strings.HasPrefix(token, stem) {
				return stem
			}
		}
	}
	return ""
}

func (s scenarios) compositeBasket(ctx context.Context, input request, q string) (answer, bool, error) {
	if operationPattern.MatchString(q) || outsideProduct(q) || outsideConsultation(q) {
		return answer{}, false, nil
	}
	shorthand := calculatorVolumeOnly(q)
	if shorthand && input.Previous != "calculator" {
		return answer{}, false, nil
	}
	safe, _ := classifierText(q)
	if externalContext(safe) {
		return answer{}, false, nil
	}
	audience, plan, _ := ruleContext(input, time.Now())
	services := calc.ConsultationServices(audience)
	terms := s.basketTerms
	if shorthand && input.Previous == "calculator" {
		terms = append(slices.Clone(terms), basketTerm{Service: "shipping", Terms: []string{"посыл"}})
	}
	query, values := basketText(q, services, terms)
	if len(values) == 0 {
		return answer{}, false, nil
	}
	words := strings.Fields(query)
	hasService := slices.ContainsFunc(terms, func(term basketTerm) bool {
		return matchesBasketTerms(words, term.Terms)
	})
	if input.Previous != "calculator" && !basketQuoteQuestion(q) {
		switch localIntent(input, q) {
		case "", "offer", "calculator":
			if !hasService || !monthlyVolumePattern.MatchString(q) {
				return answer{}, false, nil
			}
		default:
			return answer{}, false, nil
		}
	}
	reply := replyTo("clarification", "Укажите отдельно объём каждой платной услуги за месяц. Если вы только получаете посылки, укажите, были ли платные услуги при получении, например продление хранения.", "calculator", "demo-v1", "Калькулятор выгоды", calculatorURL)
	reply.Annual = annualPattern.MatchString(q) || input.Previous == "calculator" && input.PreviousAnnual
	if reply.Annual {
		reply.Plan = plan
	}
	if !hasService && input.Previous == "calculator" {
		if _, err := strconv.Atoi(signedBasketNumber.Replace(strings.Trim(q, " ?!.,"))); err == nil {
			if index := slices.IndexFunc(services, func(service calc.ConsultationService) bool {
				return service.Code == input.PreviousService
			}); index >= 0 {
				query, hasService = services[index].Code+" q1", true
				terms = append(slices.Clone(terms), basketTerm{Service: services[index].Code, Terms: []string{services[index].Code}})
			}
		}
	}
	if !hasService {
		return answer{}, false, nil
	}
	if len(values) > maxBasketQuantities || slices.ContainsFunc(values, func(n int) bool { return n < 0 || n > calc.MaxQuantity }) {
		return reply, true, nil
	}
	selection, ok := localBasket(q, query, terms, services, len(values))
	if !ok && input.Previous == "calculator" && !basketAmbiguous(q) {
		selection, ok = parseBasket(q, query, terms, services, len(values), true)
	}
	if !ok && s.baskets != nil && monthlyVolumePattern.MatchString(q) && !basketAmbiguous(q) && len(query) <= 1600 {
		// A provider may resolve an association across clauses. It can select
		// only services with lexical evidence near that amount.
		candidates, complete := basketCandidates(query, terms, services, len(values))
		if complete && !slices.ContainsFunc(candidates, func(options []int) bool { return len(options) == 0 }) {
			proposed, available := s.baskets(ctx, query, services, len(values))
			if available && verifyBasket(query, terms, services, proposed, len(values)) {
				selection, ok = proposed, true
			}
		}
	}
	if !ok {
		return reply, true, nil
	}
	volumes, seats, ok := basketQuantities(selection, values, services)
	if !ok {
		return reply, true, nil
	}
	quote, valid, err := calc.ConsultationBasket(ctx, s.pool, audience, volumes, seats)
	if err != nil {
		return answer{}, true, err
	}
	if !valid {
		return reply, true, nil
	}
	selected := selectedComparisonPlans(q)
	if len(selected) == 0 && reply.Plan != "" {
		selected[reply.Plan] = true
	}
	if len(selected) > 0 {
		quote.Plans = slices.DeleteFunc(quote.Plans, func(item calc.Estimate) bool { return !selected[item.Code] })
		if len(quote.Plans) == 0 {
			return replyTo("insufficient_data", "В калькуляторе нет выбранных тарифов.", "", "demo-v1", "Калькулятор выгоды", calculatorURL), true, nil
		}
		if quote.Recommended != nil && !selected[*quote.Recommended] {
			quote.Explanation = "При указанном объёме ни один из выбранных тарифов не даёт положительной экономии."
			best := slices.MaxFunc(quote.Plans, func(a, b calc.Estimate) int { return cmp.Compare(a.Net, b.Net) })
			if best.Net > 0 {
				quote.Explanation = "Наибольшая чистая выгода у тарифа «" + best.Name + "»."
			}
		}
	}
	reply.Kind = "answer"
	var inputs []string
	for _, service := range services {
		if quantity := volumes[service.Code]; quantity > 0 {
			inputs = append(inputs, fmt.Sprintf("%s — %d", service.Name, quantity))
		}
	}
	if len(inputs) == 0 {
		inputs = append(inputs, "платных услуг для расчёта не указано")
	}
	if reply.Annual {
		reply.Text = annualSavings(quote, "") + "\n" + quote.Explanation
	} else {
		reply.Text = monthlySavings(quote)
	}
	reply.Text += "\nВ расчёте за месяц: " + strings.Join(inputs, ", ") + "."
	if slices.Contains(selection.Assignments, 0) {
		reply.Text += " Числа без соответствующей платной услуги, включая обычное получение посылок, в расчёт не входят."
	}
	return reply, true, nil
}

func basketQuoteQuestion(q string) bool {
	return calculatorQuestion(q) ||
		has(q, "подпис", "тариф") && has(q, "дешев", "выбр", "подобрать", "сравн", "посчит", "рассчит", "сколько заплач")
}

func basketQuantities(selection basketClassification, values []int, services []calc.ConsultationService) (map[string]int, int, bool) {
	if len(selection.Assignments) != len(values) {
		return nil, 0, false
	}
	volumes, seats := make(map[string]int), 1
	explicitSeats := false
	for i, choice := range selection.Assignments {
		number := values[i]
		switch {
		case choice == 0:
		case number < 0 || number > calc.MaxQuantity:
			return nil, 0, false
		case choice == -1 && !explicitSeats && number > 0:
			seats, explicitSeats = number, true
		case choice > 0 && choice <= len(services):
			code := services[choice-1].Code
			volumes[code] += number
			if volumes[code] > calc.MaxQuantity {
				return nil, 0, false
			}
		default:
			return nil, 0, false
		}
	}
	return volumes, seats, true
}

func newBasketClassifier(client *http.Client) classifyBasket {
	return func(ctx context.Context, query string, services []calc.ConsultationService, quantityCount int) (basketClassification, bool) {
		payload, err := json.Marshal(struct {
			Text          string                     `json:"text"`
			Services      []calc.ConsultationService `json:"services"`
			QuantityCount int                        `json:"quantity_count"`
		}{query, services, quantityCount})
		if err != nil {
			return basketClassification{}, false
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, basketURL, bytes.NewReader(payload))
		if err != nil {
			return basketClassification{}, false
		}
		req.Header.Set("Content-Type", "application/json")
		res, err := client.Do(req)
		if err != nil {
			return basketClassification{}, false
		}
		defer func() { _ = res.Body.Close() }()
		if res.StatusCode != http.StatusOK {
			return basketClassification{}, false
		}
		var result basketClassification
		decoder := json.NewDecoder(io.LimitReader(res.Body, 1024))
		decoder.DisallowUnknownFields()
		if decoder.Decode(&result) != nil || decoder.Decode(new(any)) != io.EOF {
			return basketClassification{}, false
		}
		return result, true
	}
}
