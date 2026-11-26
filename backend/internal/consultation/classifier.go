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
}

func classifierText(question string) (string, string) {
	withoutIDs := identifiers.ReplaceAllString(question, " ")
	words := strings.FieldsFunc(strings.ReplaceAll(strings.ToLower(withoutIDs), "ё", "е"), func(r rune) bool {
		return !unicode.IsLetter(r)
	})
	safe := make([]string, 0, min(len(words), 40))
	for _, word := range words {
		if value := vocabulary[word]; value != "" {
			safe = append(safe, value)
		}
		if len(safe) == 40 {
			break
		}
	}
	return strings.Join(safe, " "), withoutIDs
}

type classifyIntent func(context.Context, string) string

func newClassifier(log zerolog.Logger) classifyIntent {
	client := &http.Client{
		Timeout: 4 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
		Transport: &http.Transport{MaxIdleConnsPerHost: 2, IdleConnTimeout: 30 * time.Second},
	}
	return func(ctx context.Context, text string) string {
		start := time.Now()
		intent, result := classify(ctx, client, classifierURL, text)
		log.Debug().Str("result", result).Dur("duration", time.Since(start)).Msg("consultation classifier")
		return intent
	}
}

func classify(ctx context.Context, client *http.Client, url, text string) (string, string) {
	body, err := json.Marshal(map[string]string{"text": text})
	if err != nil {
		return "", "encode_error"
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return "", "request_error"
	}
	req.Header.Set("Content-Type", "application/json")
	response, err := client.Do(req)
	if err != nil {
		return "", "unavailable"
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		return "", "unavailable"
	}
	var result struct {
		Intent string `json:"intent"`
	}
	decoder := json.NewDecoder(io.LimitReader(response.Body, 1024))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&result) != nil || decoder.Decode(new(any)) != io.EOF {
		return "", "invalid_response"
	}
	switch result.Intent {
	case "offer", "cancellation", "calculator", "account", "unclear":
		return result.Intent, "classified"
	default:
		return "", "invalid_response"
	}
}
