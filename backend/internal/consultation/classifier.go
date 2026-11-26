package consultation

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"
	"unicode"

	"github.com/rs/zerolog"
)

const classifierURL = "http://ai-service:8081/classify"

var identifiers = regexp.MustCompile(`(?i)(?:https?://|www\.)[^\s]+|[^\s@]+@[^\s@]+|[\p{L}]*[0-9]+[\p{L}0-9-]*`)

// Words sent to the classifier are chosen from this vocabulary. Unknown
// words, including names and identifiers missed by the regexp, stay in Go.
var vocabulary = map[string]string{
	"почта": "почта", "почты": "почта", "премиум": "премиум", "приложение": "приложение",
	"кабинет": "кабинет", "кабинете": "кабинет", "личный": "личный", "профиль": "профиль",
	"стандарт": "стандарт", "ультра": "ультра", "компания": "компания", "бизнес": "бизнес",
	"войти": "войти", "вход": "вход", "зарегистрироваться": "зарегистрироваться", "регистрация": "регистрация",
	"аккаунт": "аккаунт", "пароль": "пароль", "забыл": "забыл", "восстановить": "восстановить",
	"подключить": "подключить", "оформить": "оформить", "включить": "включить", "подключиться": "подключить",
	"пауза": "пауза", "заморозить": "заморозить", "приостановить": "приостановить", "возобновить": "возобновить",
	"делиться": "делиться", "поделиться": "поделиться", "семейный": "семейный", "семейная": "семейный", "родственник": "родственник",
	"добавить": "добавить", "пригласить": "пригласить", "сотрудников": "сотрудник", "работников": "сотрудник",
	"руководитель": "руководитель", "бухгалтер": "бухгалтер", "администратор": "администратор",
	"туда": "туда", "попасть": "попасть", "зайти": "войти", "авторизоваться": "войти",
	"сделать": "сделать", "узнать": "узнать", "найти": "найти", "посмотреть": "посмотреть", "где": "где",
	"разница": "разница", "отличаются": "отличаются", "различия": "разница", "подороже": "подороже", "дешевле": "дешевле",
	"кешбэк": "кэшбэк", "кэшбек": "кэшбэк", "кэшбэк": "кэшбэк", "кешбек": "кэшбэк",
	"вернут": "вернут", "вернулось": "вернулось", "сгорят": "сгорят", "почему": "почему",
	"платить": "платить", "плачу": "плачу", "платёж": "платёж", "платеж": "платёж", "оплата": "оплата",
	"демо": "демо", "настоящие": "настоящие", "деньги": "деньги", "карта": "карта",
	"отследить": "отслеживание", "отслеживание": "отслеживание", "трек": "отслеживание",
	"погода": "погода", "погоду": "погода", "рецепт": "рецепт", "фильм": "фильм",
	"футбол": "футбол", "анекдот": "анекдот", "стихотворение": "стихотворение", "телефон": "телефон",

	"год": "год", "года": "год", "годовая": "годовая", "годовой": "годовой", "ежемесячно": "ежемесячно",
	"виды": "виды", "видов": "виды", "варианты": "варианты", "есть": "есть",
	"тариф": "тариф", "тарифы": "тарифы", "тарифа": "тариф",
	"цена": "цена", "цене": "цена", "стоит": "стоит", "стоимость": "стоимость",
	"сколько": "сколько", "какие": "какие", "условия": "условия", "условиях": "условия",
	"подписка": "подписка", "подписки": "подписка", "подписку": "подписку",
	"отменить": "отменить", "отминить": "отменить", "атменить": "отменить",
	"отмена": "отмена", "отключить": "отключить", "продление": "продление",
	"списание": "списание", "автопродление": "продление", "отказаться": "отказаться",
	"выгода": "выгода", "выгодно": "выгодно", "экономия": "экономия", "сэкономлю": "сэкономлю",
	"калькулятор": "калькулятор", "посылка": "посылка", "посылок": "посылок",
	"посылки": "посылки", "письма": "письма", "отправление": "отправление",
	"отправка": "отправка", "доставка": "доставка", "доставку": "доставку",
	"рассчитать": "рассчитать", "посчитать": "посчитать", "сравнить": "сравнить",
	"баллы": "баллы", "баллов": "баллы", "остаток": "остаток", "лимит": "лимит",
	"операция": "операция", "операции": "операция", "начисление": "начисление",
	"мои": "мои", "мой": "мой", "моя": "моя", "отчет": "отчёт", "счет": "счёт",
	"сгорание": "сгорание", "льготы": "льготы", "месяц": "месяц", "прошлый": "прошлый",
	"текущий": "текущий", "семья": "семья", "сотрудник": "сотрудник",
	"прошлом": "прошлый", "предыдущий": "предыдущий", "прошедший": "предыдущий", "месяца": "месяц",
	"траты": "траты", "потратили": "потратили", "потратил": "потратил", "расходы": "расходы",
	"оплаченные": "оплаченные", "оплатили": "оплатили", "потрачено": "потрачено",
	"счета": "счёт", "сводка": "сводка", "отчеты": "отчёт", "лимиты": "лимит",
	"курьер": "курьер", "курьера": "курьер", "куръер": "курьер", "куреьер": "курьер", "курьир": "курьер", "конверт": "конверт",
	"упаковка": "упаковка", "переадресация": "переадресация", "фулфилмент": "фулфилмент",
	"газета": "газета", "пресса": "пресса", "бонусы": "бонусы", "сэкономили": "сэкономили", "привилегии": "льготы", "преференции": "льготы",
}

func classifierText(question string) (string, string) {
	withoutIDs := identifiers.ReplaceAllString(question, " ")
	words := strings.FieldsFunc(strings.ReplaceAll(strings.ToLower(withoutIDs), "ё", "е"), func(r rune) bool {
		return !unicode.IsLetter(r)
	})
	safe := make([]string, 0, min(len(words), 24))
	for _, word := range words {
		if value := vocabulary[word]; value != "" {
			safe = append(safe, value)
		}
		if len(safe) == 24 {
			break
		}
	}
	return strings.Join(safe, " "), withoutIDs
}

type classification struct {
	Intent  string `json:"intent"`
	Period  string `json:"period,omitempty"`
	Service string `json:"service,omitempty"`
}

type classifyIntent func(context.Context, string) classification

func newClassifier(log zerolog.Logger) classifyIntent {
	client := &http.Client{
		Timeout: 7 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
		Transport: &http.Transport{MaxIdleConnsPerHost: 2, IdleConnTimeout: 30 * time.Second},
	}
	return func(ctx context.Context, text string) classification {
		start := time.Now()
		intent, result := classify(ctx, client, classifierURL, text)
		log.Debug().Str("result", result).Dur("duration", time.Since(start)).Msg("consultation classifier")
		return intent
	}
}

func classify(ctx context.Context, client *http.Client, url, text string) (classification, string) {
	body, err := json.Marshal(map[string]string{"text": text})
	if err != nil {
		return classification{}, "encode_error"
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return classification{}, "request_error"
	}
	req.Header.Set("Content-Type", "application/json")
	response, err := client.Do(req)
	if err != nil {
		return classification{}, "unavailable"
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		return classification{}, "unavailable"
	}
	var result classification
	decoder := json.NewDecoder(io.LimitReader(response.Body, 1024))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&result) != nil || decoder.Decode(new(any)) != io.EOF {
		return classification{}, "invalid_response"
	}
	switch result.Intent {
	case "offer", "cancellation", "calculator", "account", "report", "operations", "invoices", "limits", "points", "benefits", "plans", "price", "signup", "login", "password", "activation", "pause", "family", "employees", "payment", "off_topic", "unclear":
	default:
		return classification{}, "invalid_response"
	}
	switch result.Period {
	case "", "current_month", "previous_month", "year":
	default:
		return classification{}, "invalid_response"
	}
	switch result.Service {
	case "", "shipping", "packaging", "courier", "redirect", "press", "fulfillment":
		return result, "classified"
	default:
		return classification{}, "invalid_response"
	}
}
