package consultation

import (
	"slices"
	"strings"
)

type excerpt struct {
	Text string `json:"text"`
	rule rule
}

// Rules are embedded, reviewed product documentation. The outbound shape
// carries only public sentences. Dates, roles and account state stay in Go.
func retrieve(rules []rule, query string) []excerpt {
	ranked := slices.Clone(rules)
	score := func(candidate rule) int {
		n := 0
		for _, keyword := range candidate.Keywords {
			if strings.Contains(query, keyword) {
				n++
			}
		}
		return n
	}
	slices.SortStableFunc(ranked, func(a, b rule) int { return score(b) - score(a) })
	var result []excerpt
	for _, candidate := range ranked {
		for _, part := range strings.SplitAfter(candidate.Text, ". ") {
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
