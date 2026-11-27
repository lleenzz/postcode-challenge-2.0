package calc

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"postcode-challenge/backend/internal/economy"
)

func forecastTariffs(ctx context.Context, tx pgx.Tx, mode string) ([]tariffRules, error) {
	rows, err := tx.Query(ctx, `
SELECT code, version, category_limit, `+economy.SeatPolicyColumns+`
FROM (SELECT DISTINCT ON (code) * FROM tariff_versions ORDER BY code, version DESC) AS latest
WHERE audience = $1 ORDER BY price_kopecks, code`, mode)
	if err != nil {
		return nil, fmt.Errorf("query forecast tariffs: %w", err)
	}
	items, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (tariffRules, error) {
		var item tariffRules
		err := row.Scan(append([]any{&item.code, &item.version, &item.limit}, item.policy.Destinations()...)...)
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
