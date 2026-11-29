package calc

import (
	"bytes"
	_ "embed"
	"encoding/csv"
	"encoding/json"
	"io"
	"mime"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"postcode-challenge/backend/internal/auth"
	"postcode-challenge/backend/internal/demand"
)

// catalogData remains the legacy calculator catalog used by consultation
// forecasts. The public calculator below has its own current server catalog.
//
//go:embed catalog.json
var catalogData []byte

func Routes(r chi.Router, pool *pgxpool.Pool) error {
	catalogHandler := func(w http.ResponseWriter, r *http.Request) {
		audience := r.URL.Query().Get("audience")
		if audience != "" && audience != "b2c" && audience != "b2b" {
			fail(w, 400, "invalid_request", "Invalid calculator audience")
			return
		}
		write(w, 200, map[string]any{"items": PremiumCatalog(audience), "limit": 6, "offset": 0})
	}
	calculation := func(w http.ResponseWriter, r *http.Request) {
		var input struct {
			Audience    string          `json:"audience"`
			Quantities  map[string]*int `json:"quantities"`
			PeopleCount int             `json:"people_count"`
			Seats       int             `json:"seats"` // backwards-compatible alias for the previous public request
		}
		media, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if media != "application/json" {
			fail(w, 415, "invalid_content_type", "Expected JSON request")
			return
		}
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
		decoder.DisallowUnknownFields()
		if decoder.Decode(&input) != nil || decoder.Decode(new(any)) != io.EOF || input.Quantities == nil ||
			(input.Audience != "b2c" && input.Audience != "b2b") {
			fail(w, 400, "invalid_request", "Invalid calculation request")
			return
		}
		if input.PeopleCount == 0 {
			input.PeopleCount = input.Seats
		}
		if input.PeopleCount == 0 && input.Audience == "b2c" {
			input.PeopleCount = 1
		}
		if input.PeopleCount < 1 || input.PeopleCount > MaxQuantity {
			fail(w, 400, "invalid_request", "Invalid people count")
			return
		}
		catalog := PremiumCatalog(input.Audience)
		quantities := make(map[string]int, len(input.Quantities))
		for code, quantity := range input.Quantities {
			valid := false
			for _, service := range catalog {
				valid = valid || service.Code == code
			}
			if !valid || quantity == nil || *quantity < 0 || *quantity > MaxQuantity {
				fail(w, 400, "invalid_request", "Invalid service or quantity")
				return
			}
			quantities[code] = *quantity
		}
		if input.Quantities["packaging"] != nil && *input.Quantities["packaging"] > quantities["shipping"] ||
			input.Quantities["protection"] != nil && *input.Quantities["protection"] > quantities["shipping"] {
			fail(w, 400, "invalid_request", "Packaging and protection cannot exceed shipments")
			return
		}
		for _, quantity := range quantities {
			if quantity > 0 {
				demand.RecordCalculation(r.Context(), pool, r)
				break
			}
		}
		quote := CalculatePremium(input.Audience, input.PeopleCount, quantities)
		quote.Hint = PremiumHint(input.Audience, input.PeopleCount, quantities)
		write(w, 200, quote)
	}
	r.Group(func(r chi.Router) {
		r.Use(auth.RequireRoles(pool, "customer", "company_admin", "company_user", "platform_admin"))
		r.Get("/calc/catalog", catalogHandler)
		r.Post("/calc", calculation)
		r.Get("/calc/subscription", subscriptionCatalogHandler)
		r.With(auth.ProtectMutation).Post("/calc/subscription", subscriptionCalculator(pool))
	})
	r.Group(func(r chi.Router) {
		r.Use(auth.LimitPublic(120, time.Minute))
		r.Get("/demand/calc/catalog", catalogHandler)
		r.Get("/demand/calc/subscription", subscriptionCatalogHandler)
		r.With(auth.ProtectMutation).Post("/demand/calc/subscription", subscriptionCalculator(pool))
		r.Get("/tariffs", tariffCatalogHandler[tariffVersion](pool, currentTariffs))
		r.Get("/tariffs/{code}/quote", seatQuoteHandler(pool))
		r.Get("/categories", tariffCatalogHandler[tariffCategory](pool, currentCategories))
		r.Get("/economy/services", tariffCatalogHandler[tariffService](pool, currentServices))
		r.With(auth.ProtectMutation).Post("/demand/calc", calculation)
		r.With(auth.ProtectMutation).Post("/economy/calculate", economyHandler(pool))
	})
	r.With(auth.RequireRoles(pool, "platform_admin")).Get("/admin/economics", economicsHandler(pool))
	return nil
}

func write(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func fail(w http.ResponseWriter, status int, code, message string) {
	write(w, status, map[string]any{"error": map[string]string{"code": code, "message": message}})
}

type parameter struct {
	name     string
	value    *int64
	min, max int64
}

func economicsHandler(pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scenario := Scenario{Activation: 3000, AverageCheck: 50000, Frequency: 4, Churn: 500, CAC: 20000, Acquiring: 70, PartnerConversion: 500, AtCap: 1000}
		parameters := []parameter{
			{"activation_bps", &scenario.Activation, 0, 10000},
			{"average_check_minor", &scenario.AverageCheck, 0, 10000000},
			{"monthly_frequency", &scenario.Frequency, 0, 10000},
			{"churn_bps", &scenario.Churn, 1, 10000},
			{"cac_minor", &scenario.CAC, 1, 10000000},
			{"acquiring_bps", &scenario.Acquiring, 0, 10000},
			{"partner_cpa_minor", &scenario.CPA, 0, 10000000},
			{"partner_conversion_bps", &scenario.PartnerConversion, 0, 10000},
			{"at_cap_bps", &scenario.AtCap, 0, 10000},
		}
		query := r.URL.Query()
		format := query.Get("format")
		if format != "" && format != "json" && format != "csv" {
			fail(w, 400, "invalid_request", "Unknown export format")
			return
		}
		delete(query, "format")
		for _, field := range parameters {
			values, exists := query[field.name]
			if !exists {
				continue
			}
			value, err := strconv.ParseInt(values[0], 10, 64)
			if err != nil || len(values) != 1 || value < field.min || value > field.max {
				fail(w, 400, "invalid_request", "Invalid scenario parameter: "+field.name)
				return
			}
			*field.value = value
			delete(query, field.name)
		}
		if len(query) > 0 {
			fail(w, 400, "invalid_request", "Unknown scenario parameter")
			return
		}
		plans, err := loadPlans(r.Context(), pool, "")
		if err != nil {
			fail(w, 500, "internal_error", "Could not load plans")
			return
		}
		rows := make([]Economics, 0, len(plans))
		for _, plan := range plans {
			rows = append(rows, Model(plan, scenario))
		}
		if format == "csv" {
			exportCSV(w, rows)
			return
		}
		if format == "json" {
			w.Header().Set("Content-Disposition", `attachment; filename="economics.json"`)
		}
		write(w, 200, map[string]any{"items": rows, "limit": 4, "offset": 0})
	}
}

func exportCSV(w http.ResponseWriter, rows []Economics) {
	var output bytes.Buffer
	writer := csv.NewWriter(&output)
	columns := []string{"code", "price_minor", "activation_bps", "average_check_minor", "monthly_frequency", "churn_bps", "cac_minor", "acquiring_bps", "partner_cpa_minor", "partner_conversion_bps", "at_cap_bps", "acquiring_minor", "partner_revenue_minor", "benefit_cost_minor", "margin_minor", "ltv_minor", "ltv_cac", "is_assumption"}
	_ = writer.Write(columns)
	for _, row := range rows {
		fields := []string{row.Code}
		for _, value := range []int64{row.Price, row.Activation, row.AverageCheck, row.Frequency, row.Churn, row.CAC, row.Acquiring, row.CPA, row.PartnerConversion, row.AtCap, row.AcquiringCost, row.PartnerRevenue, row.BenefitCost, row.Margin, row.LTV} {
			fields = append(fields, strconv.FormatInt(value, 10))
		}
		fields = append(fields, strconv.FormatFloat(row.LTVCAC, 'f', 2, 64), strconv.FormatBool(row.Assumption))
		_ = writer.Write(fields)
	}
	writer.Flush()
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="economics.csv"`)
	_, _ = w.Write(output.Bytes())
}
