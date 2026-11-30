package subscription

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"postcode-challenge/backend/internal/auth"
	"postcode-challenge/backend/internal/calc"
)

func TestCalculatorPostgres(t *testing.T) {
	f := setup(t)
	r := chi.NewRouter()
	Routes(r, f.service)
	if err := calc.Routes(r, auth.MountAdmin(r, f.service.Pool), f.service.Pool); err != nil {
		t.Fatal(err)
	}
	f.router = r
	body := map[string]any{
		"audience": "b2c", "people_count": 1,
		"quantities": map[string]int{"shipping": 2, "packaging": 1, "protection": 1},
	}
	for _, tc := range []struct {
		name, method, path, session string
		csrf                        bool
		body                        any
		status                      int
	}{
		{"anonymous", http.MethodGet, "/calc/catalog", "", false, nil, 401},
		{"public catalog", http.MethodGet, "/demand/calc/catalog", "", false, nil, 200},
		{"public calculation", http.MethodPost, "/demand/calc", "", true, body, 200},
		{"public calculation without csrf", http.MethodPost, "/demand/calc", "", false, body, 403},
		{"no csrf", http.MethodPost, "/calc", f.session, false, body, 403},
		{"invalid quantity", http.MethodPost, "/calc", f.session, true, map[string]any{"audience": "b2c", "people_count": 1, "quantities": map[string]int{"shipping": -1}}, 400},
		{"customer economics", http.MethodGet, "/admin/economics", f.session, false, nil, 403},
	} {
		t.Run(tc.name, func(t *testing.T) {
			response := f.request(tc.method, tc.path, "", tc.session, tc.csrf, tc.body)
			if response.Code != tc.status {
				t.Fatalf("status %d, want %d: %s", response.Code, tc.status, response.Body.String())
			}
		})
	}
	response := f.request(http.MethodPost, "/calc", "", f.session, true, body)
	var quote calc.PremiumQuote
	if response.Code != 200 || json.Unmarshal(response.Body.Bytes(), &quote) != nil || len(quote.Plans) != 3 ||
		quote.Recommended == nil || *quote.Recommended != "start" || quote.Plans[0].Net != 3100 {
		t.Fatalf("personal calculation: %d %s", response.Code, response.Body.String())
	}
	response = f.request(http.MethodPost, "/calc", "", f.session, true, map[string]any{"audience": "b2b", "people_count": 6, "quantities": map[string]int{}})
	if response.Code != 200 || json.Unmarshal(response.Body.Bytes(), &quote) != nil || len(quote.Plans) != 1 ||
		quote.Plans[0].Code != "business" || quote.Plans[0].Subscription != 145000 {
		t.Fatalf("business calculation: %d %s", response.Code, response.Body.String())
	}
	if _, err := f.db.Exec(t.Context(), "UPDATE users SET role='platform_admin' WHERE id=$1", f.user); err != nil {
		t.Fatal(err)
	}
	response = f.request(http.MethodGet, "/admin/economics?churn_bps=0", "", f.session, false, nil)
	if response.Code != 400 {
		t.Fatalf("invalid scenario: %d %s", response.Code, response.Body.String())
	}
	response = f.request(http.MethodGet, "/admin/economics?format=csv&partner_cpa_minor=1000", "", f.session, false, nil)
	if response.Code != 200 || !strings.HasPrefix(response.Header().Get("Content-Type"), "text/csv") ||
		!strings.Contains(response.Body.String(), "partner_revenue_minor") || !strings.Contains(response.Body.String(), "business,149000,") {
		t.Fatalf("CSV economics: %d %s", response.Code, response.Body.String())
	}
	response = f.request(http.MethodGet, "/admin/economics?format=json", "", f.session, false, nil)
	var economics struct{ Items []calc.Economics }
	if response.Code != 200 || json.Unmarshal(response.Body.Bytes(), &economics) != nil || len(economics.Items) != 4 ||
		response.Header().Get("Content-Disposition") != `attachment; filename="economics.json"` {
		t.Fatalf("JSON economics: %d %s", response.Code, response.Body.String())
	}
}
