package economy

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

type ServiceRules struct {
	Category string
	Offers   []Offer
}

// LoadRules fetches the configured offers for a tariff version. Missing economic
// parameters yield zero margin, which prevents extra offers from being applied.
func LoadRules(ctx context.Context, tx pgx.Tx, code string, version int, service string) (map[string]ServiceRules, error) {
	rows, err := tx.Query(ctx, `
SELECT s.code, s.category_code, r.code, r.budget, r.fixed_kopecks, r.rate_bps,
       r.operation_cap_kopecks, COALESCE(r.expected_margin_kopecks, e.margin_kopecks, 0),
       CASE WHEN r.expected_margin_kopecks IS NULL THEN COALESCE(e.incremental_bps, 0) ELSE 10000 END,
       CASE WHEN r.expected_margin_kopecks IS NULL THEN COALESCE(e.operation_cost_kopecks, 0) ELSE 300 END,
       r.first_operation, COALESCE(r.max_uses, 0), r.extra_seat_uses
FROM tariff_offer_rules r
JOIN tariff_versions t ON (t.code, t.version) = (r.tariff_code, r.tariff_version)
JOIN tariff_services s ON s.code = r.service_code
JOIN tariff_categories c ON c.code = s.category_code
LEFT JOIN tariff_service_economics e ON e.service_code = s.code AND e.audience = t.audience
WHERE r.tariff_code = $1 AND r.tariff_version = $2
  AND ($3 = '' OR s.code = $3) AND (t.audience <> 'b2b' OR c.available_to_business)
ORDER BY s.code, r.code`, code, version, service)
	if err != nil {
		return nil, fmt.Errorf("query tariff rules: %w", err)
	}
	defer rows.Close()

	rules := make(map[string]ServiceRules)
	for rows.Next() {
		var serviceCode, category string
		var offer Offer
		if err := rows.Scan(&serviceCode, &category, &offer.Code, &offer.Budget, &offer.FixedKopecks, &offer.RateBPS,
			&offer.OperationCapKopecks, &offer.MarginKopecks, &offer.IncrementalBPS, &offer.OperationCostKopecks,
			&offer.FirstOperation, &offer.MaxUses, &offer.ExtraSeatUses); err != nil {
			return nil, fmt.Errorf("read tariff rule: %w", err)
		}
		item := rules[serviceCode]
		item.Category = category
		item.Offers = append(item.Offers, offer)
		rules[serviceCode] = item
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read tariff rules: %w", err)
	}
	return rules, nil
}
