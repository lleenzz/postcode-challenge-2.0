package consultation

import (
	"bytes"
	"context"
	"encoding/json"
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
var basketTokens = regexp.MustCompile(`(?i)(?:https?://|www\.)[^\s]+|[^\s@]+@[^\s@]+|[+\-][0-9]+|[\p{L}\p{N}]+|[,.;]`)

var basketVocabulary = map[string]string{
	"отправляю": "отправляю", "отправляем": "отправляю", "отправил": "отправил", "отправлял": "отправил",
	"отправляете": "отправляю",
	"получаю":     "получаю", "получаем": "получаю", "получил": "получил", "получала": "получил",
	"получения": "получение", "получений": "получение", "полученных": "получение", "входящих": "входящих",
	"исходящих": "исходящих", "входящие": "входящие", "исходящие": "исходящие",
	"продлеваю": "продлеваю", "продлевал": "продлеваю", "продление": "продление", "продления": "продление",
	"хранение": "хранение", "хранения": "хранение", "день": "день", "дня": "дня", "дней": "дней",
	"платно": "платно", "платных": "платных", "платную": "платных", "бесплатно": "бесплатно",
	"каждый": "каждый", "ежемесячно": "ежемесячно", "месяцев": "месяцев",
	"пользуюсь": "пользуюсь", "понадобилось": "понадобилось",
	"вызываю": "вызываю", "доставок": "доставок", "возвратов": "возвратов",
	"осторожно": "осторожно", "отметок": "отметок", "сотрудников": "сотрудник", "мест": "мест",
	"выгоднее": "выгоднее", "подойдет": "подойдет", "порекомендуй": "порекомендуй",
	"или": "или", "либо": "либо", "иначе": "иначе", "вместо": "вместо", "без": "без",
}

var basketNumberWords = map[string]int{"ноль": 0, "один": 1, "одна": 1, "одно": 1, "два": 2, "две": 2,
	"три": 3, "четыре": 4, "пять": 5, "шесть": 6, "семь": 7, "восемь": 8, "девять": 9, "десять": 10}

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
	for _, token := range basketTokens.FindAllString(strings.ReplaceAll(question, "ё", "е"), -1) {
		value, knownNumber := basketNumberWords[token]
		if !knownNumber {
			number, err := strconv.Atoi(token)
			value, knownNumber = number, err == nil
		}
		if knownNumber {
			values = append(values, value)
			words = append(words, "q"+strconv.Itoa(len(values)))
			continue
		}
		if word := basketWord(token, approved, terms); word != "" {
			words = append(words, word)
		}
	}
	return strings.Join(words, " "), values
}

func basketWord(token string, approved map[string]string, terms []basketTerm) string {
	for _, glossary := range []map[string]string{basketVocabulary, vocabulary, approved} {
		if word := glossary[token]; word != "" {
			return word
		}
	}
	if has(",.;", token) {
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
	if calculatorVolumeOnly(q) || calculatorContinuation(input, q) || operationPattern.MatchString(q) || outsideProduct(q) {
		return answer{}, false, nil
	}
	local := localIntent(input, q)
	wantsQuote := local == "calculator" || calculatorQuestion(q)
	if !wantsQuote && local != "" {
		return answer{}, false, nil
	}
	safe, _ := classifierText(q)
	if externalContext(safe) {
		return answer{}, false, nil
	}
	audience, plan, _ := ruleContext(input, time.Now())
	services := calc.ConsultationServices(audience)
	query, values := basketText(q, services, s.basketTerms)
	if len(values) == 0 {
		return answer{}, false, nil
	}
	monthlyDescription := len(values) > 1 && monthlyVolumePattern.MatchString(q) &&
		slices.ContainsFunc(s.basketTerms, func(term basketTerm) bool {
			return matchesBasketTerms(strings.Fields(query), term.Terms)
		})
	if !wantsQuote && !quantityPattern.MatchString(q) && input.Previous != "calculator" && !monthlyDescription {
		return answer{}, false, nil
	}
	reply := replyTo("clarification", "Укажите отдельно объём каждой платной услуги за месяц. Если вы только получаете посылки, укажите, были ли платные услуги при получении, например продление хранения.", "calculator", "demo-v1", "Калькулятор выгоды", calculatorURL)
	if len(values) > maxBasketQuantities || len(query) > 1600 {
		return reply, true, nil
	}
	selection, ok := localBasket(q, query, s.basketTerms, services, len(values))
	if !ok && s.baskets != nil {
		selection, ok = s.baskets(ctx, query, services, len(values))
	}
	if !ok || !selection.Monthly {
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
	reply.Kind = "answer"
	var inputs []string
	for _, service := range services {
		if quantity, used := volumes[service.Code]; used {
			inputs = append(inputs, fmt.Sprintf("%s — %d", service.Name, quantity))
		}
	}
	if len(inputs) == 0 {
		inputs = append(inputs, "платных услуг для расчёта не указано")
	}
	if annualPattern.MatchString(q) || input.Previous == "calculator" && input.PreviousAnnual {
		reply.Text = annualSavings(quote, plan)
	} else {
		reply.Text = monthlySavings(quote)
	}
	reply.Text += "\nВ расчёте за месяц: " + strings.Join(inputs, ", ") + "."
	if slices.Contains(selection.Assignments, 0) {
		reply.Text += " Числа без соответствующей платной услуги, включая обычное получение посылок, в расчёт не входят."
	}
	return reply, true, nil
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
