-- +goose Up
ALTER TABLE tariff_versions
    ADD COLUMN extra_seat_base_budget_kopecks bigint,
    ADD COLUMN extra_seat_extra_budget_kopecks bigint,
    ADD COLUMN extra_seat_account_cost_kopecks bigint;

-- Prototype assumptions. Family budgets scale by one fifth of the included pool.
-- The business base increment is capped below the marginal margin ceiling.
UPDATE tariff_versions
SET extra_seat_base_budget_kopecks = 1900,
    extra_seat_extra_budget_kopecks = 5100,
    extra_seat_account_cost_kopecks = 240
WHERE code = 'family' AND version = 1;

UPDATE tariff_versions
SET extra_seat_base_budget_kopecks = 11000,
    extra_seat_extra_budget_kopecks = 35200,
    extra_seat_account_cost_kopecks = 1200
WHERE code = 'business' AND version = 1;

ALTER TABLE tariff_versions ADD CONSTRAINT tariff_extra_seat_margin CHECK (
    (
        extra_seat_price_kopecks IS NULL
        AND extra_seat_base_budget_kopecks IS NULL
        AND extra_seat_extra_budget_kopecks IS NULL
        AND extra_seat_account_cost_kopecks IS NULL
    ) OR (
        extra_seat_price_kopecks IS NOT NULL
        AND extra_seat_base_budget_kopecks IS NOT NULL
        AND extra_seat_extra_budget_kopecks IS NOT NULL
        AND extra_seat_account_cost_kopecks IS NOT NULL
        AND extra_seat_base_budget_kopecks >= 0
        AND extra_seat_extra_budget_kopecks >= 0
        AND extra_seat_account_cost_kopecks >= 0
        AND extra_seat_base_budget_kopecks <= floor(extra_seat_price_kopecks::numeric
            * net_revenue_bps * (10000 - reserve_bps) / 100000000) - extra_seat_account_cost_kopecks
        AND extra_seat_base_budget_kopecks < floor(extra_seat_price_kopecks::numeric
            * net_revenue_bps / 10000) - extra_seat_account_cost_kopecks
    )
);

-- +goose Down
ALTER TABLE tariff_versions
    DROP CONSTRAINT tariff_extra_seat_margin,
    DROP COLUMN extra_seat_account_cost_kopecks,
    DROP COLUMN extra_seat_extra_budget_kopecks,
    DROP COLUMN extra_seat_base_budget_kopecks;
