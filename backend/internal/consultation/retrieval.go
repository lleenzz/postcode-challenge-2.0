package consultation

import (
	"regexp"
	"slices"
	"strings"
	"unicode"
)

var excludedFactClause = regexp.MustCompile(`(?:^|[,:;.!?]\s*|\sа\s+)\s*(?:не\s+[^,;.!?]+|[^,;.!?]+?\s+не\s+(?:нуж[а-яё]*|интересу[а-яё]*|показыва[а-яё]*|включа[а-яё]*|надо))($|[,;.!?])`)

type ruleFact struct {
	Detail string     `json:"detail"`
	Match  [][]string `json:"match"`
}

func ruleSentences(candidate rule) []string {
	return strings.SplitAfter(candidate.Text, ". ")
}

func (fact ruleFact) matches(words []string) bool {
	return len(fact.Match) > 0 && !slices.ContainsFunc(fact.Match, func(group []string) bool {
		return !matchesBasketTerms(words, group)
	})
}

// Keep an action that applies to another object from selecting this rule.
// Remove only the matching phrase so a separate request for the rule remains.
func (candidate rule) relevantWords(words []string) []string {
	if len(candidate.IgnorePhrases) == 0 {
		return words
	}
	result := make([]string, 0, len(words))
	for len(words) > 0 {
		index := slices.IndexFunc(candidate.IgnorePhrases, func(phrase []string) bool {
			return len(phrase) > 0 && len(phrase) <= len(words) &&
				slices.EqualFunc(words[:len(phrase)], phrase, strings.HasPrefix)
		})
		if index >= 0 {
			words = words[len(candidate.IgnorePhrases[index]):]
			continue
		}
		result = append(result, words[0])
		words = words[1:]
	}
	return result
}

func answerRuleFacts(rules []rule, query string) (answer, bool) {
	words := strings.FieldsFunc(excludedFactClause.ReplaceAllString(query, " "), func(r rune) bool { return !unicode.IsLetter(r) })
	result := answer{Kind: "answer"}
	var texts []string
	for _, candidate := range rules {
		sentences := ruleSentences(candidate)
		queryWords := candidate.relevantWords(words)
		for i, fact := range candidate.Facts {
			if i >= len(sentences) || !fact.matches(queryWords) {
				continue
			}
			texts = append(texts, strings.TrimSpace(sentences[i]))
			if !slices.Contains(result.Sources, candidate.source) {
				result.Sources = append(result.Sources, candidate.source)
			}
		}
	}
	result.Text = strings.Join(texts, " ")
	return result, len(texts) > 0
}

type excerpt struct {
	Text string `json:"text"`
	rule rule
}

// Rules are embedded, reviewed product documentation. The outbound shape
// carries only public sentences. Dates, roles and account state stay in Go.
func retrieve(rules []rule, query string) []excerpt {
	ranked := slices.Clone(rules)
	words := strings.Fields(query)
	score := func(candidate rule) int {
		n := 0
		for _, keyword := range candidate.Keywords {
			if strings.Contains(query, keyword) {
				n++
			}
		}
		queryWords := candidate.relevantWords(words)
		for _, fact := range candidate.Facts {
			if fact.matches(queryWords) {
				n += 2
			}
		}
		return n
	}
	slices.SortStableFunc(ranked, func(a, b rule) int { return score(b) - score(a) })
	var result []excerpt
	for _, candidate := range ranked {
		for _, part := range ruleSentences(candidate) {
			if sentence := strings.TrimSpace(part); sentence != "" {
				result = append(result, excerpt{Text: sentence, rule: candidate})
			}
		}
	}
	return result[:min(32, len(result))]
}

func groundedAnswer(rules []rule, model classification) (answer, bool) {
	ruleID := model.Intent
	if ruleID == "duration" {
		ruleID = "offer"
	}
	var sentences []string
	var sources []source
	for _, passage := range model.grounded {
		if passage.rule.ID != ruleID {
			continue
		}
		// Require the exact source version and eligibility for this turn.
		if !slices.ContainsFunc(rules, func(r rule) bool {
			return r.source == passage.rule.source && r.EffectiveFrom == passage.rule.EffectiveFrom && r.EffectiveTo == passage.rule.EffectiveTo
		}) {
			continue
		}
		if !slices.Contains(sentences, passage.Text) {
			sentences = append(sentences, passage.Text)
		}
		if !slices.Contains(sources, passage.rule.source) {
			sources = append(sources, passage.rule.source)
		}
	}
	if len(sentences) == 0 {
		return answer{}, false
	}
	// Numeric, account and calculator intents use their domain paths.
	switch model.Intent {
	case "offer", "duration", "cancellation", "signup", "login", "password", "activation", "pause", "family", "employees", "payment", "preorder", "points_rules", "benefits_rules":
		return answer{Kind: "answer", Text: strings.Join(sentences, " "), Sources: sources}, true
	default:
		return answer{}, false
	}
}
