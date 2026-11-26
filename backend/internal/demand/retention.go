package demand

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

const preorderRetention = 30 * 24 * time.Hour

// PurgeExpiredPreorders removes one batch. Consent rows are deleted by FK cascade.
func PurgeExpiredPreorders(ctx context.Context, pool *pgxpool.Pool, now time.Time) error {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	_, err := pool.Exec(ctx, `DELETE FROM preorders WHERE id IN (
		SELECT id FROM preorders WHERE created_at <= $1
		ORDER BY created_at, id LIMIT 500
	)`, now.UTC().Add(-preorderRetention))
	if err != nil {
		return fmt.Errorf("purge expired preorders: %w", err)
	}
	return nil
}
