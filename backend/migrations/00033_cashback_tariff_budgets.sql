-- +goose Up
ALTER TABLE tariff_budget_periods
    ADD COLUMN selected_categories text[] NOT NULL DEFAULT '{}' CHECK (cardinality(selected_categories) <= 6);

ALTER TABLE cashback_orders
    ADD COLUMN budget_period_id bigint REFERENCES tariff_budget_periods (id) ON DELETE SET NULL,
    ADD COLUMN premium_discount_kopecks bigint NOT NULL DEFAULT 0 CHECK (premium_discount_kopecks >= 0),
    DROP CONSTRAINT cashback_orders_total_check,
    ADD CONSTRAINT cashback_orders_total_check CHECK (total >= 0);

CREATE INDEX cashback_orders_budget_period_idx ON cashback_orders (budget_period_id) WHERE budget_period_id IS NOT NULL;

-- +goose Down
DROP INDEX cashback_orders_budget_period_idx;
ALTER TABLE cashback_orders
    DROP COLUMN budget_period_id,
    DROP COLUMN premium_discount_kopecks,
    DROP CONSTRAINT cashback_orders_total_check,
    ADD CONSTRAINT cashback_orders_total_check CHECK (total > 0) NOT VALID;
ALTER TABLE tariff_budget_periods DROP COLUMN selected_categories;
