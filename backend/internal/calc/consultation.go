package calc

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func ConsultationQuote(ctx context.Context, pool *pgxpool.Pool, audience string, quantities map[string]int, seats int) (Quote, error) {
	if seats == 0 {
		seats = 1
	}
	var catalog []Service
	if err := json.Unmarshal(catalogData, &catalog); err != nil {
		return Quote{}, fmt.Errorf("load consultation calculator catalog: %w", err)
	}
	codes := map[string]string{"shipping_discount": "shipping", "packaging_discount": "packaging",
		"courier_discount": "courier", "free_redirect": "return"}
	operations := make([]plannedOperation, 0, len(quantities))
	for _, service := range catalog {
		if code := codes[service.Code]; code != "" && quantities[service.Code] > 0 {
			operations = append(operations, plannedOperation{Service: code, Quantity: quantities[service.Code], Price: service.Price})
		}
	}
	plans, err := ConsultationPlans(ctx, pool, audience)
	if err != nil {
		return Quote{}, err
	}
	quote := Quote{Explanation: "При указанном объёме ни один тариф не даёт положительной экономии."}
	modes := []string{audience}
	if audience == "b2c" {
		modes = append(modes, "family")
	}
	var best int64
	for _, mode := range modes {
		items, err := estimateEconomy(ctx, pool, economyInput{Mode: mode, Seats: seats, Operations: operations})
		if err != nil {
			return Quote{}, err
		}
		for _, item := range items {
			for _, plan := range plans {
				if plan.Code != item.Code {
					continue
				}
				quote.Plans = append(quote.Plans, Estimate{Code: plan.Code, Name: plan.Name, Price: item.PriceKopecks,
					Total: item.Base + item.Extra, Net: item.Net, Assumption: plan.Assumption})
				if item.Net > best {
					best = item.Net
					quote.Recommended = &plan.Code
					quote.Explanation = "Наибольшая чистая выгода у тарифа «" + plan.Name + "»."
				}
			}
		}
	}
	return quote, nil
}

// ConsultationForecast repeats the supplied seasonal pattern, applying each
// month's limits independently. The returned amounts cover twelve months.
func ConsultationForecast(ctx context.Context, pool *pgxpool.Pool, months [3]map[string]int) (Quote, error) {
	totals := Quote{}
	for _, volumes := range months {
		month, err := ConsultationQuote(ctx, pool, "b2c", volumes, 0)
		if err != nil {
			return Quote{}, err
		}
		if len(totals.Plans) == 0 {
			for _, plan := range month.Plans {
				totals.Plans = append(totals.Plans, Estimate{Code: plan.Code, Name: plan.Name, Assumption: plan.Assumption})
			}
		}
		for i, plan := range month.Plans {
			totals.Plans[i].Price += plan.Price * 4
			totals.Plans[i].Net += plan.Net * 4
			totals.Plans[i].Total += plan.Total * 4
		}
	}
	return totals, nil
}

func forecast(catalog []Service, plans []Plan, months [3]map[string]int) Quote {
	result := Quote{Plans: make([]Estimate, len(plans))}
	for i, plan := range plans {
		result.Plans[i] = Estimate{Code: plan.Code, Name: plan.Name, Assumption: plan.Assumption}
	}
	for _, volumes := range months {
		for i, plan := range Calculate(catalog, plans, volumes, 0).Plans {
			total := &result.Plans[i]
			total.Price += plan.Price * 4
			total.Total += plan.Total * 4
			total.Net += plan.Net * 4
		}
	}
	return result
}

func ConsultationPlans(ctx context.Context, pool *pgxpool.Pool, audience string) ([]Plan, error) {
	ctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	rows, err := pool.Query(ctx, `
SELECT code, name, price_kopecks, included_seats, coalesce(extra_seat_price_kopecks, 0),
       is_assumption, base_budget_kopecks, extra_budget_kopecks, category_limit
FROM (SELECT DISTINCT ON (code) * FROM tariff_versions ORDER BY code, version DESC) latest
WHERE audience = $1 OR ($1 = 'b2c' AND audience = 'family')
ORDER BY price_kopecks, code`, audience)
	if err != nil {
		return nil, fmt.Errorf("query consultation tariffs: %w", err)
	}
	defer rows.Close()
	var plans []Plan
	for rows.Next() {
		var plan Plan
		var base, extra int64
		if err := rows.Scan(&plan.Code, &plan.Name, &plan.Price, &plan.SeatsIncluded, &plan.ExtraSeatPrice,
			&plan.Assumption, &base, &extra, &plan.CategoryLimit); err != nil {
			return nil, fmt.Errorf("read consultation tariff: %w", err)
		}
		plan.Benefits = []Benefit{
			{Name: fmt.Sprintf("Обычные скидки в %d из 4 категорий", plan.CategoryLimit), Cap: &base},
			{Name: "Специальные предложения", Cap: &extra},
		}
		plans = append(plans, plan)
	}
	return plans, rows.Err()
}

func ConsultationCategories(ctx context.Context, pool *pgxpool.Pool, audience string) ([]string, error) {
	ctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	categories, err := catalogPage[tariffCategory](ctx, pool, currentCategories, 100, 0)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, category := range categories {
		if audience != "b2b" || category.AvailableToBusiness {
			names = append(names, category.Name)
		}
	}
	return names, nil
}
