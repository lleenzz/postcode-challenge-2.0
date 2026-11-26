package consultation

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"postcode-challenge/backend/internal/auth"
)

//go:embed rules.json
var knowledge []byte

type source struct {
	ID      string `json:"id"`
	Version string `json:"version"`
	Title   string `json:"title"`
	URL     string `json:"url"`
}

type rule struct {
	source
	Keywords []string `json:"keywords"`
	Text     string   `json:"text"`
}

type answer struct {
	Kind    string   `json:"kind"`
	Text    string   `json:"text"`
	Sources []source `json:"sources"`
}

func Routes(r chi.Router, pool *pgxpool.Pool) error {
	var rules []rule
	if err := json.Unmarshal(knowledge, &rules); err != nil {
		return fmt.Errorf("load consultation rules: %w", err)
	}
	handler := endpoint(rules, auth.RequireCustomer(pool),
		auth.RequireRoles(pool, "customer", "company_admin", "company_user", "platform_admin"))
	r.With(auth.LimitPublic(30, time.Minute), auth.ProtectMutation).Post("/consultation", handler)
	return nil
}

type request struct {
	Question string `json:"question"`
	Context  string `json:"context"`
}

type requestKey struct{}

func endpoint(rules []rule, personal, business func(http.Handler) http.Handler) http.HandlerFunc {
	send := func(w http.ResponseWriter, status int, value any) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(value)
	}
	invalid := func(w http.ResponseWriter, status int, code, message string) {
		send(w, status, map[string]any{"error": map[string]string{"code": code, "message": message}})
	}
	respond := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		input, _ := r.Context().Value(requestKey{}).(request)
		send(w, 200, search(rules, input.Question, input.Context))
	})
	personalHandler, businessHandler := personal(respond), business(respond)
	return func(w http.ResponseWriter, r *http.Request) {
		var input request
		media, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if media != "application/json" {
			invalid(w, 415, "invalid_content_type", "Expected JSON request")
			return
		}
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192))
		decoder.DisallowUnknownFields()
		if decoder.Decode(&input) != nil || decoder.Decode(new(any)) != io.EOF {
			invalid(w, 400, "invalid_request", "Invalid consultation request")
			return
		}
		input.Question = strings.TrimSpace(input.Question)
		if input.Question == "" || utf8.RuneCountInString(input.Question) > 1000 {
			invalid(w, 400, "invalid_request", "Invalid question length")
			return
		}
		r = r.WithContext(context.WithValue(r.Context(), requestKey{}, input))
		switch input.Context {
		case "public":
			respond.ServeHTTP(w, r)
		case "personal":
			personalHandler.ServeHTTP(w, r)
		case "business":
			businessHandler.ServeHTTP(w, r)
		default:
			invalid(w, 400, "invalid_request", "Invalid consultation context")
		}
	}
}

func search(rules []rule, question, scope string) answer {
	query := strings.ToLower(question)
	for _, keyword := range []string{"мой ", "моя ", "мои ", "моей ", "у меня", "операци", "остаток", "балл", "отчёт", "отчет", "счёт", "счет"} {
		if strings.Contains(query, keyword) {
			if scope == "public" {
				return answer{"insufficient_data", "Войдите в кабинет, чтобы перейти к данным аккаунта.", []source{
					{"login", "demo-v1", "Войти", "/auth/login"},
				}}
			}
			return answer{"insufficient_data", "Данные аккаунта пока недоступны в чате. Посмотрите их в кабинете.", []source{
				{"cabinet", "demo-v1", "Открыть кабинет", map[string]string{"personal": "/profile", "business": "/business"}[scope]},
			}}
		}
	}
	var best rule
	bestScore := 0
	for _, candidate := range rules {
		score := 0
		for _, keyword := range candidate.Keywords {
			if strings.Contains(query, keyword) {
				score++
			}
		}
		if score > bestScore {
			best, bestScore = candidate, score
		}
	}
	if bestScore == 0 {
		return answer{"clarification", "Что вас интересует: условия тарифа, отмена подписки или расчёт выгоды?", []source{}}
	}
	return answer{"answer", best.Text, []source{best.source}}
}
