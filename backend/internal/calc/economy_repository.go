package calc

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"postcode-challenge/backend/internal/economy"
)

func forecastTariffs(ctx context.Context, tx pgx.Tx, mode string) ([]tariffRules, error) {
	rows, err := tx.Query(ctx, `
SELECT code, version, category_limit, `+seatPolicyColumns+`
FROM (SELECT DISTINCT ON (code) * FROM tariff_versions ORDER BY code, version DESC) AS latest
WHERE audience = $1 ORDER BY price_kopecks, code`, mode)
	if err != nil {
		return nil, fmt.Errorf("query forecast tariffs: %w", err)
	}
	items, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (tariffRules, error) {
		var item tariffRules
		err := row.Scan(append([]any{&item.code, &item.version, &item.limit}, item.policy.destinations()...)...)
		return item, err
	})
	if err != nil {
		return nil, fmt.Errorf("read forecast tariffs: %w", err)
	}
	return items, nil
}

func forecastServices(ctx context.Context, tx pgx.Tx, mode string) (map[string]struct{}, error) {
	rows, err := tx.Query(ctx, `
SELECT s.code FROM tariff_services s JOIN tariff_categories c ON c.code = s.category_code
WHERE $1 <> 'b2b' OR c.available_to_business`, mode)
	if err != nil {
		return nil, fmt.Errorf("query forecast services: %w", err)
	}
	codes, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, fmt.Errorf("read forecast services: %w", err)
	}
	services := make(map[string]struct{}, len(codes))
	for _, code := range codes {
		services[code] = struct{}{}
	}
	return services, nil
}

func forecastRules(ctx context.Context, tx pgx.Tx, tariff tariffRules, mode string) (map[string]serviceRules, error) {
	rows, err := tx.Query(ctx, `
SELECT s.code, s.category_code, r.code, r.budget, r.fixed_kopecks, r.rate_bps,
       r.operation_cap_kopecks, COALESCE(e.margin_kopecks, 0),
       COALESCE(e.incremental_bps, 0), COALESCE(e.operation_cost_kopecks, 0)
FROM tariff_offer_rules r
JOIN tariff_services s ON s.code = r.service_code
JOIN tariff_categories c ON c.code = s.category_code
LEFT JOIN tariff_service_economics e ON e.service_code = s.code AND e.audience = $3
WHERE r.tariff_code = $1 AND r.tariff_version = $2 AND ($3 <> 'b2b' OR c.available_to_business)
ORDER BY s.code, r.code`, tariff.code, tariff.version, mode)
	if err != nil {
		return nil, fmt.Errorf("query forecast rules: %w", err)
	}
	defer rows.Close()
	rules := make(map[string]serviceRules)
	for rows.Next() {
		var code, category string
		var offer economy.Offer
		if err := rows.Scan(&code, &category, &offer.Code, &offer.Budget, &offer.FixedKopecks, &offer.RateBPS,
			&offer.OperationCapKopecks, &offer.MarginKopecks, &offer.IncrementalBPS, &offer.OperationCostKopecks); err != nil {
			return nil, fmt.Errorf("read forecast rule: %w", err)
		}
		item := rules[code]
		item.category = category
		item.offers = append(item.offers, offer)
		rules[code] = item
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read forecast rules: %w", err)
	}
	return rules, nil
}
