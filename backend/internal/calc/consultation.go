package calc

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

func ConsultationQuote(ctx context.Context, pool *pgxpool.Pool, audience string, quantities map[string]int, seats int) (Quote, error) {
	var catalog []Service
	if err := json.Unmarshal(catalogData, &catalog); err != nil {
		return Quote{}, fmt.Errorf("load consultation calculator catalog: %w", err)
	}
	plans, err := loadPlans(ctx, pool, audience)
	if err != nil {
		return Quote{}, err
	}
	return Calculate(catalog, plans, quantities, seats), nil
}
