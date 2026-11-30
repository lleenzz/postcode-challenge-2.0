package consultation

import (
	_ "embed"
	"encoding/json"
	"fmt"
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

// A clause can be read locally when it contains exactly one amount associated
// with one supported service. The model handles amounts that need more context.
func localBasket(q, query string, terms []basketTerm, services []calc.ConsultationService, count int) (basketClassification, bool) {
	if !monthlyVolumePattern.MatchString(q) || has(" "+query+" ", " не ", " без ", " или ", " либо ", " иначе ", " вместо ") ||
		has(q, "бесплатн") {
		return basketClassification{}, false
	}
	selection := basketClassification{Assignments: make([]int, count), Monthly: true}
	var clause []string
	assigned := 0
	tokens := append(strings.Fields(query), ".")
	for _, token := range tokens {
		if !slices.Contains([]string{",", ".", ";", "и", "а"}, token) {
			clause = append(clause, token)
			continue
		}
		marker := -1
		for _, word := range clause {
			if position, err := strconv.Atoi(strings.TrimPrefix(word, "q")); strings.HasPrefix(word, "q") && err == nil {
				if marker != -1 || position < 1 || position > count {
					return basketClassification{}, false
				}
				marker = position - 1
			}
		}
		if marker >= 0 {
			matches := make(map[int]bool)
			for _, term := range terms {
				if index, known := term.index(services); known && matchesBasketTerms(clause, term.Terms) {
					if !term.complete(clause) {
						return basketClassification{}, false
					}
					matches[index] = true
				}
			}
			if len(matches) != 1 {
				return basketClassification{}, false
			}
			for index := range matches {
				selection.Assignments[marker] = index
			}
			assigned++
		}
		clause = clause[:0]
	}
	return selection, assigned == count
}
