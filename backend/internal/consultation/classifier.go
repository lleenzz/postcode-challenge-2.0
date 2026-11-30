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

// A name after a subscription or tariff can identify another service. Keep the
// distinction without sending the original name.
var namedLatinSubscription = regexp.MustCompile(`(?i)(?:подпис[а-яё]*|тариф[а-яё]*)[ 	«"]+([a-z][a-z-]+)`)

// Words sent to the classifier are chosen from this vocabulary. Unknown
// words, including names and identifiers missed by the regexp, stay in Go.
var vocabulary = map[string]string{
	"стоят": "стоит", "подписке": "подписка", "пароля": "пароль", "забыла": "забыл", "сотрудника": "сотрудник", "родственника": "родственник", "семейную": "семейный", "отмены": "отмена", "спишет": "спишут",
	"старт": "старт", "старта": "старт", "семьи": "семья", "семью": "семья", "pro": "про", "ultra": "ультра", "standard": "стандарт", "premium": "премиум", "business": "бизнес",
	"netflix": "сторонний сервис", "нетфликс": "сторонний сервис", "кинопоиск": "сторонний сервис",
	"оператора": "оператор", "мобильного": "мобильный", "мобильной": "мобильный", "связи": "связь",
	"университет": "университет", "поступления": "поступление", "поступить": "поступление", "егэ": "егэ", "мгу": "университет",
	"банковском": "банковский", "банковский": "банковский", "банка": "банк",
	"счете": "счёт", "счету": "счёт", "счетом": "счёт",
	"сгорают": "сгорают", "начисляются": "начисляются", "начисляют": "начисляются",
	"часть": "часть", "покупки": "покупка", "оплатить": "оплатить", "баллами": "баллами",
	"паузу": "пауза", "приостановка": "приостановить",
	"демооплата": "демооплата", "демооплаты": "демооплата", "имитируется": "имитация",
	"семейных": "семейный", "льгот": "льготы", "работает": "работает",

	"что": "что", "как": "как", "за": "за", "на": "на", "не": "не", "а": "а", "и": "и", "если": "если",
	"получу": "получу", "получит": "получит", "получаем": "получаем", "дает": "дает",
	"предлагает": "предлагает", "положено": "положено", "возможности": "возможности",
	"заплачу": "заплачу", "заплатить": "заплатить", "сумма": "сумма", "выйдет": "выйдет",
	"набежит": "набежит", "двенадцать": "двенадцать", "оформлении": "оформление", "при": "при", "платят": "платят",

	"предзапись": "предзапись", "предзаписи": "предзапись", "предзаписаться": "предзапись",
	"заказ": "заказ", "заказа": "заказ", "чек": "чек", "операцию": "операция",
	"дополнительная": "дополнительная", "дополнительную": "дополнительная", "применена": "применена",
	"выгоду": "выгода", "дают": "дают", "у": "у", "меня": "меня", "через": "через",
	"процент": "процент", "процентом": "процент", "каким": "каким", "оплаты": "оплата", "закрыть": "покрыть", "вообще": "вообще", "начисления": "начисление", "накопленные": "накопленные", "осталось": "осталось", "покупку": "покупка", "ими": "ими", "отключения": "отключить", "автопродления": "продление",
	"до": "до", "когда": "когда", "в": "в", "или": "или", "но": "но", "после": "после",
	"истекут": "истекут", "пропадут": "пропадут", "числа": "число", "дата": "дата", "дату": "дата", "какого": "какого", "накопил": "накопил", "покрыть": "покрыть",
	"покажи": "покажи", "сводку": "сводка", "расходов": "расходы",
	"потратила": "потратил", "расход": "расходы", "бюджет": "бюджет", "выставлен": "выставлен",

	"какеи": "какие", "подписок": "подписка", "корпоративная": "корпоративный",
	"корпоративную": "корпоративный", "корпоративной": "корпоративный",
	"включает": "включает", "включают": "включает", "входит": "входит", "входят": "входит",
	"каждая": "каждая", "каждого": "каждая", "состав": "состав", "обойдется": "обойдется",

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
	"чем": "чем", "про": "про", "отличается": "отличается", "разница": "разница", "отличаются": "отличаются", "различия": "разница", "подороже": "подороже", "дешевле": "дешевле",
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
	"сколько": "сколько", "какие": "какие", "условия": "условия", "срок": "срок", "действует": "действует", "период": "период", "спишут": "спишут", "автоматически": "автоматически", "условиях": "условия",
	"подписка": "подписка", "подписки": "подписка", "подписку": "подписку",
	"отменить": "отменить", "отминить": "отменить", "атменить": "отменить",
	"отмена": "отмена", "отключить": "отключить", "продление": "продление",
	"списание": "списание", "автопродление": "продление", "отказаться": "отказаться",
	"выгода": "выгода", "выгодно": "выгодно", "выгодго": "выгодно", "выгодна": "выгодно", "окупается": "окупается", "окупится": "окупается", "экономия": "экономия", "сэкономлю": "сэкономлю",
	"калькулятор": "калькулятор", "посылка": "посылка", "посылок": "посылок",
	"посылки": "посылки", "письма": "письма", "отправление": "отправление",
	"отправка": "отправка", "доставка": "доставка", "доставку": "доставку",
	"рассчитать": "рассчитать", "посчитать": "посчитать", "посчитай": "посчитать", "отправлениях": "отправление", "сравнить": "сравнить",
	"баллы": "баллы", "баллов": "баллы", "остаток": "остаток", "лимит": "лимит",
	"операция": "операция", "операции": "операция", "начисление": "начисление",
	"моих": "мои", "моей": "моя", "действуют": "действует", "долго": "долго", "мои": "мои", "мой": "мой", "моя": "моя", "отчет": "отчёт", "счет": "счёт",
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
	for _, match := range namedLatinSubscription.FindAllStringSubmatch(withoutIDs, -1) {
		if vocabulary[strings.ToLower(match[1])] == "" {
			safe = append(safe, "сторонний сервис")
			break
		}
	}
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
	Detail    string `json:"detail,omitempty"`
	FromModel bool   `json:"-"`
	Plan      string `json:"plan,omitempty"`
	Intent    string `json:"intent"`
	Period    string `json:"period,omitempty"`
	Service   string `json:"service,omitempty"`
	Passages  []int  `json:"passages,omitempty"`
	grounded  []excerpt
}

type classifyIntent func(context.Context, string) classification

func newClassifier(log zerolog.Logger) func([]rule) classifyIntent {
	client := classifierClient()
	return func(rules []rule) classifyIntent {
		return func(ctx context.Context, text string) classification {
			start := time.Now()
			passages := retrieve(rules, text)
			intent, result := classify(ctx, client, classifierURL, text, passages...)
			log.Debug().Str("result", result).Dur("duration", time.Since(start)).Msg("consultation classifier")
			return intent
		}
	}
}

func classifierClient() *http.Client {
	return &http.Client{
		// Allow separate budgets for the cold OAuth exchange and completion.
		Timeout: 9 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
		Transport: &http.Transport{MaxIdleConnsPerHost: 2, IdleConnTimeout: 30 * time.Second},
	}
}

func classify(ctx context.Context, client *http.Client, url, text string, passages ...excerpt) (classification, string) {
	body, err := json.Marshal(struct {
		Text     string    `json:"text"`
		Passages []excerpt `json:"passages,omitempty"`
	}{text, passages})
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
	case "offer", "cancellation", "calculator", "account", "report", "operations", "invoices", "limits", "points", "points_expiry", "benefits", "points_rules", "benefits_rules", "plans", "plan_details", "compare", "duration", "price", "signup", "login", "password", "activation", "pause", "family", "employees", "payment", "preorder", "off_topic", "unclear":
	default:
		return classification{}, "invalid_response"
	}
	if result.Plan != "" && !validQuotePlan(result.Plan) || result.Period == "month" && result.Intent != "price" {
		return classification{}, "invalid_response"
	}

	switch result.Detail {
	case "", "expiry_rule", "next_expiry", "earn", "spend_cap", "pause", "resume", "cashback_order", "extra_usage", "cancel_steps", "renewal_effect", "remaining_benefits":
	default:
		return classification{}, "invalid_response"
	}

	switch result.Period {
	case "", "month", "current_month", "previous_month", "year":
	default:
		return classification{}, "invalid_response"
	}
	switch result.Service {
	case "", "shipping", "packaging", "courier", "redirect", "press", "fulfillment":
		if len(result.Passages) > 4 {
			return classification{}, "invalid_response"
		}
		seen := make(map[int]bool)
		for _, index := range result.Passages {
			if index < 1 || index > len(passages) || seen[index] {
				return classification{}, "invalid_response"
			}
			seen[index] = true
			result.grounded = append(result.grounded, passages[index-1])
		}
		return result, "classified"
	default:
		return classification{}, "invalid_response"
	}
}
