package consultation

import (
	"encoding/json"
	"fmt"
)

const (
	plansURL             = "/#plans-title"
	preorderURL          = "/#preorder"
	loginURL             = "/auth/login"
	signupURL            = "/auth/register"
	passwordURL          = "/auth/forgot-password" // #nosec G101 -- public navigation route.
	cancellationTermsURL = "/terms#cancellation"
	offerTermsURL        = "/terms#offer"
	pointsTermsURL       = "/terms#points-rules"
	benefitTermsURL      = "/terms#benefit-rules"
	companyTermsURL      = "/terms#company-rules"
	businessPlanURL      = "/plans/business"
	profileURL           = "/profile"
	subscriptionURL      = "/profile/subscription"
	familyURL            = "/profile/subscription?tab=family"
	historyURL           = "/profile/history"
	benefitsURL          = "/profile/benefits"
	cashbackURL          = "/profile/cashback"
	businessURL          = "/business"
	employeesURL         = "/business/employees"
	invoicesURL          = "/business/invoices"
	limitsURL            = "/business/limits"
	reportsURL           = "/business/reports"
	calculatorURL        = "/calculator/versioned"
)

// Rules refer to destinations by name so catalog and account answers share the same routes.
var ruleDestinations = map[string]string{
	"benefitTerms":      benefitTermsURL,
	"calculator":        calculatorURL,
	"cancellationTerms": cancellationTermsURL,
	"companyTerms":      companyTermsURL,
	"employees":         employeesURL,
	"family":            familyURL,
	"login":             loginURL,
	"offerTerms":        offerTermsURL,
	"password":          passwordURL,
	"pointsTerms":       pointsTermsURL,
	"preorder":          preorderURL,
	"signup":            signupURL,
	"subscription":      subscriptionURL,
}

func (r *rule) UnmarshalJSON(data []byte) error {
	type fields rule
	var record struct {
		fields
		Destination string `json:"destination"`
	}
	if err := json.Unmarshal(data, &record); err != nil {
		return fmt.Errorf("decode consultation rule: %w", err)
	}
	url, ok := ruleDestinations[record.Destination]
	if !ok {
		return fmt.Errorf("unknown consultation destination %q", record.Destination)
	}
	*r = rule(record.fields)
	r.URL = url
	return nil
}
