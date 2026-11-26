package calc

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

func ConsultationQuote(ctx context.Context, pool *pgxpool.Pool, audience string, quantities map[string]int, seats int) (Quote, error) {
	catalog, plans, err := consultationCatalog(ctx, pool, audience)
	if err != nil {
		return Quote{}, err
	}
	return Calculate(catalog, plans, quantities, seats), nil
}

// ConsultationForecast repeats the supplied seasonal pattern, applying each
// month's limits independently. The returned amounts cover twelve months.
func ConsultationForecast(ctx context.Context, pool *pgxpool.Pool, months [3]map[string]int) (Quote, error) {
	catalog, plans, err := consultationCatalog(ctx, pool, "b2c")
	if err != nil {
		return Quote{}, err
	}
	return forecast(catalog, plans, months), nil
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

func consultationCatalog(ctx context.Context, pool *pgxpool.Pool, audience string) ([]Service, []Plan, error) {
	var catalog []Service
	if err := json.Unmarshal(catalogData, &catalog); err != nil {
		return nil, nil, fmt.Errorf("load consultation calculator catalog: %w", err)
	}
	plans, err := loadPlans(ctx, pool, audience)
	return catalog, plans, err
}

func ConsultationPlans(ctx context.Context, pool *pgxpool.Pool, audience string) ([]Plan, error) {
	return loadPlans(ctx, pool, audience)
}
