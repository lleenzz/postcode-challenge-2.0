package calc

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"postcode-challenge/backend/internal/economy"
)

func forecastTariffs(ctx context.Context, tx pgx.Tx, mode string) ([]tariffRules, error) {
	rows, err := tx.Query(ctx, `
SELECT code, name, version, category_limit, `+economy.SeatPolicyColumns+`,
       r.fast_track_limit, coalesce(r.minutes_per_fast_track,0),
       coalesce(r.parcels_per_courier,1), coalesce(r.source,'')
FROM (SELECT DISTINCT ON (code) * FROM tariff_versions ORDER BY code, version DESC) AS latest
LEFT JOIN tariff_layer1_rules r ON r.tariff_code=latest.code AND r.tariff_version=latest.version
WHERE audience = $1 ORDER BY price_kopecks, code`, mode)
	if err != nil {
		return nil, fmt.Errorf("query forecast tariffs: %w", err)
	}
	items, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (tariffRules, error) {
		var item tariffRules
		dest := append([]any{&item.code, &item.name, &item.version, &item.limit}, item.policy.Destinations()...)
		err := row.Scan(append(dest, &item.layer1.fastTrackLimit, &item.layer1.minutesPerVisit,
			&item.layer1.parcelsPerCall, &item.layer1.source)...)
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
