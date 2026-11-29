package economy

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
)

const PaidPeriodDuration = 30 * 24 * time.Hour

var (
	ErrInvalidPeriod  = errors.New("invalid tariff period options")
	ErrPeriodConflict = errors.New("budget period overlaps an existing period")
)

type PeriodOptions struct {
	SubscriptionID int64
	StartsAt       time.Time
	TariffCode     string
	TariffVersion  int
	Seats          int
	ConfirmedPrice int64
	Categories     []string
}

type Period struct {
	ID int64
	SeatQuote
	StartsAt, EndsAt time.Time
}

// OpenPaidPeriodInTx validates the agreed price and snapshots limits and categories in the
// payment transaction. The caller must authorize the subscription.
func OpenPaidPeriodInTx(ctx context.Context, tx pgx.Tx, input PeriodOptions) (Period, error) {
	categories := slices.Clone(input.Categories)
	slices.Sort(categories)
	if input.SubscriptionID <= 0 || input.StartsAt.IsZero() {
		return Period{}, ErrInvalidPeriod
	}
	var company bool
	err := tx.QueryRow(ctx, "SELECT company_id IS NOT NULL FROM subscriptions WHERE id = $1 FOR UPDATE",
		input.SubscriptionID).Scan(&company)
	if errors.Is(err, pgx.ErrNoRows) {
		return Period{}, ErrInvalidPeriod
	}
	if err != nil {
		return Period{}, fmt.Errorf("lock subscription for budget period: %w", err)
	}
	quote, err := validatePeriodOffer(ctx, tx, input, company, false)
	if err != nil {
		return Period{}, err
	}

	// Match the database precision before comparing a retry against stored timestamps.
	start := input.StartsAt.UTC().Truncate(time.Microsecond)
	result := Period{SeatQuote: quote, StartsAt: start, EndsAt: start.Add(PaidPeriodDuration)}
	var existing struct {
		Period
		code       string
		version    int
		categories []string
	}
	err = tx.QueryRow(ctx, `
SELECT id, tariff_code, tariff_version, starts_at, ends_at, selected_categories, base_limit_kopecks, extra_limit_kopecks
FROM tariff_budget_periods
WHERE subscription_id = $1 AND starts_at < $3 AND ends_at > $2
ORDER BY starts_at LIMIT 1`, input.SubscriptionID, result.StartsAt, result.EndsAt).
		Scan(&existing.ID, &existing.code, &existing.version, &existing.StartsAt, &existing.EndsAt,
			&existing.categories, &existing.BaseBudgetKopecks, &existing.ExtraBudgetKopecks)
	if err == nil {
		if existing.code != input.TariffCode || existing.version != input.TariffVersion ||
			!existing.StartsAt.Equal(result.StartsAt) || !existing.EndsAt.Equal(result.EndsAt) ||
			existing.BaseBudgetKopecks != result.BaseBudgetKopecks || existing.ExtraBudgetKopecks != result.ExtraBudgetKopecks ||
			!slices.Equal(existing.categories, categories) {
			return Period{}, ErrPeriodConflict
		}
		result.ID = existing.ID
		return result, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return Period{}, fmt.Errorf("find overlapping budget period: %w", err)
	}
	err = tx.QueryRow(ctx, `
INSERT INTO tariff_budget_periods
    (subscription_id, tariff_code, tariff_version, starts_at, ends_at, base_limit_kopecks, extra_limit_kopecks, selected_categories, seats)
VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9) RETURNING id`, input.SubscriptionID, input.TariffCode, input.TariffVersion,
		result.StartsAt, result.EndsAt, result.BaseBudgetKopecks, result.ExtraBudgetKopecks, categories, input.Seats).Scan(&result.ID)
	if err != nil {
		return Period{}, fmt.Errorf("insert budget period: %w", err)
	}
	return result, nil
}

func ValidatePeriodOffer(ctx context.Context, tx pgx.Tx, input PeriodOptions, company bool) (SeatQuote, error) {
	return validatePeriodOffer(ctx, tx, input, company, true)
}

func validatePeriodOffer(ctx context.Context, tx pgx.Tx, input PeriodOptions, company, requireOfferRules bool) (SeatQuote, error) {
	categories := slices.Clone(input.Categories)
	slices.Sort(categories)
	if input.TariffVersion < 1 || len(categories) == 0 || len(categories) > 6 ||
		len(slices.Compact(categories)) != len(categories) {
		return SeatQuote{}, ErrInvalidPeriod
	}
	var policy SeatPolicy
	var mode string
	var limit int
	err := tx.QueryRow(ctx, "SELECT audience, category_limit, "+SeatPolicyColumns+
		" FROM tariff_versions WHERE code = $1 AND version = $2", input.TariffCode, input.TariffVersion).
		Scan(append([]any{&mode, &limit}, policy.Destinations()...)...)
	if errors.Is(err, pgx.ErrNoRows) {
		return SeatQuote{}, ErrInvalidPeriod
	}
	if err != nil {
		return SeatQuote{}, fmt.Errorf("read budget period tariff: %w", err)
	}
	quote, ok := policy.Quote(input.Seats)
	if !ok || company != (mode == "b2b") || len(categories) > limit || quote.PriceKopecks != input.ConfirmedPrice {
		return SeatQuote{}, ErrInvalidPeriod
	}

	var count int
	err = tx.QueryRow(ctx, `SELECT count(*) FROM tariff_categories c
		WHERE c.code = ANY($1) AND (NOT $2 OR c.available_to_business)
		AND (NOT $5 OR EXISTS (
			SELECT 1 FROM tariff_services s JOIN tariff_offer_rules r ON r.service_code = s.code
			WHERE s.category_code = c.code AND r.tariff_code = $3 AND r.tariff_version = $4
		))`, categories, company, input.TariffCode, input.TariffVersion, requireOfferRules).Scan(&count)
	if err != nil {
		return SeatQuote{}, fmt.Errorf("validate budget period categories: %w", err)
	}
	if count != len(categories) {
		return SeatQuote{}, ErrInvalidPeriod
	}
	return quote, nil
}
