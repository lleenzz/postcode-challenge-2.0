package consultation

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"postcode-challenge/backend/internal/calc"
)

//go:embed basket_terms.json
var basketTermsData []byte

type basketTerm struct {
	Service  string   `json:"service"`
	Terms    []string `json:"terms"`
	Context  []string `json:"context"`
	Units    []string `json:"units"`
	Excluded bool     `json:"excluded"`
	Seats    bool     `json:"seats"`
	Generic  bool     `json:"generic"`
}

func loadBasketTerms() ([]basketTerm, error) {
	var terms []basketTerm
	if err := json.Unmarshal(basketTermsData, &terms); err != nil {
		return nil, fmt.Errorf("load consultation basket terms: %w", err)
	}
	return terms, nil
}

func matchesBasketTerms(words, terms []string) bool {
	return slices.ContainsFunc(words, func(word string) bool {
		return slices.ContainsFunc(terms, func(stem string) bool { return strings.HasPrefix(word, stem) })
	})
}

func (term basketTerm) complete(words []string) bool {
	return (len(term.Context) == 0 || matchesBasketTerms(words, term.Context)) &&
		(len(term.Units) == 0 || slices.ContainsFunc(words, func(word string) bool { return slices.Contains(term.Units, word) }))
}

func (term basketTerm) index(services []calc.ConsultationService) (int, bool) {
	switch {
	case term.Seats:
		return -1, true
	case term.Excluded:
		return 0, true
	default:
		index := slices.IndexFunc(services, func(service calc.ConsultationService) bool { return service.Code == term.Service })
		return index + 1, index >= 0
	}
}

var (
	nonMonthlyRate  = regexp.MustCompile(`(?i)(?:^|[^а-яё])(?:(?:в|за|на|каждый|каждую)\s+(?:день|сутки|недел[а-яё]*|год)|ежеднев[а-яё]*|еженедел[а-яё]*|ежегод[а-яё]*)(?:$|[^а-яё])`)
	basketSentences = regexp.MustCompile(`[.?!;]\s*`)
	uncertainAmount = regexp.MustCompile(`(?:[0-9]\s*[-–—/]\s*[0-9]|[0-9][,.][0-9]|(?:^|\s)(?:или|либо|примерно|около|порядка|между|минимум|максимум|почти)(?:\s|$)|от\s+[0-9]+\s+до\s+[0-9]+)`)
)

func basketAmbiguous(question string) bool {
	// The comparison horizon may be annual. A frequency inside the
	// description of the basket must still be monthly.
	for _, sentence := range basketSentences.Split(question, -1) {
		for _, clause := range strings.Split(sentence, ",") {
			if basketQuoteQuestion(clause) && !basketActivity.MatchString(clause) {
				continue
			}
			if nonMonthlyRate.MatchString(clause) {
				return true
			}
		}
	}
	return uncertainAmount.MatchString(question)
}

var basketActivity = regexp.MustCompile(`(?:отправ|получ|входящ|исходящ|упаков|курьер|достав|хранен|возврат|осторожно)`)

func localBasket(q, query string, terms []basketTerm, services []calc.ConsultationService, count int) (basketClassification, bool) {
	return parseBasket(q, query, terms, services, count, monthlyVolumePattern.MatchString(q))
}

func parseBasket(q, query string, terms []basketTerm, services []calc.ConsultationService, count int, monthly bool) (basketClassification, bool) {
	if !monthly || basketAmbiguous(q) {
		return basketClassification{}, false
	}
	candidates, ok := basketCandidates(query, terms, services, count)
	if !ok {
		return basketClassification{}, false
	}
	selection := basketClassification{Assignments: make([]int, count), Monthly: true}
	for marker, options := range candidates {
		if len(options) != 1 {
			return basketClassification{}, false
		}
		selection.Assignments[marker] = options[0]
	}
	return selection, true
}

func verifyBasket(query string, terms []basketTerm, services []calc.ConsultationService, proposed basketClassification, count int) bool {
	candidates, ok := basketCandidates(query, terms, services, count)
	if !ok || !proposed.Monthly || len(proposed.Assignments) != count {
		return false
	}
	for marker, index := range proposed.Assignments {
		options := candidates[marker]
		// Receiving and paid services can describe the same parcel. Without
		// a separate amount for the paid service, asking is safer.
		if !slices.Contains(options, index) || len(options) > 1 && slices.Contains(options, 0) {
			return false
		}
		for _, option := range options {
			if !slices.Contains(proposed.Assignments, option) {
				return false
			}
		}
	}
	return true
}

func basketCandidates(query string, terms []basketTerm, services []calc.ConsultationService, count int) ([][]int, bool) {
	candidates := make([][]int, count)
	var rejected []int
	for _, rawClause := range strings.FieldsFunc(query, func(r rune) bool { return strings.ContainsRune(",.;!?:", r) }) {
		words := strings.Fields(rawClause)
		for len(words) > 0 {
			start := words[0]
			boundary := slices.IndexFunc(words[1:], func(word string) bool {
				return word == "и" || word == "а" || word == "без"
			})
			end := len(words)
			if boundary >= 0 {
				end = boundary + 1
			}
			clause := words[:end]
			words = words[end:]

			var markers []int
			for _, word := range clause {
				if position, err := strconv.Atoi(strings.TrimPrefix(word, "q")); strings.HasPrefix(word, "q") && err == nil && position > 0 && position <= count {
					markers = append(markers, position-1)
				}
			}
			negated := slices.Contains(clause, "не") || slices.Contains(clause, "без") || slices.Contains(clause, "бесплатно") ||
				slices.Contains(clause, "нет") && (start == "нет" || clause[len(clause)-1] == "нет")
			var options, generic []int
			for _, term := range terms {
				if matchesBasketTerms(clause, term.Terms) {
					index, known := term.index(services)
					if !known || !term.complete(clause) {
						if !negated {
							return nil, false
						}
						continue
					}
					if term.Generic {
						generic = append(generic, index)
						continue
					}
					if !slices.Contains(options, index) {
						options = append(options, index)
					}
				}
			}
			if len(options) == 0 {
				options = generic
			}
			if len(options) == 0 && len(markers) == 1 && len(rejected) == 1 && start == "а" {
				options = rejected
			}
			rejected = nil
			switch {
			case len(markers) == 0:
				if !negated && slices.ContainsFunc(options, func(index int) bool { return index != 0 }) {
					return nil, false
				}
			case len(markers) > 1:
				return nil, false
			case negated && len(options) != 0:
				rejected = options
				candidates[markers[0]] = []int{0}
			default:
				candidates[markers[0]] = options
			}
		}
	}
	return candidates, true
}
