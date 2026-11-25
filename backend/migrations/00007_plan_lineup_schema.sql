-- +goose Up
ALTER TABLE plans
    ADD COLUMN audience text NOT NULL DEFAULT 'b2c' CHECK (audience IN ('b2c', 'b2b')),
    ADD COLUMN billing_period text NOT NULL DEFAULT 'month' CHECK (billing_period IN ('month', 'year')),
    ADD COLUMN trial_days integer CHECK (trial_days BETWEEN 0 AND 365),
    ADD COLUMN seats_included integer NOT NULL DEFAULT 1 CHECK (seats_included > 0),
    ADD COLUMN extra_seat_price_kopecks bigint CHECK (extra_seat_price_kopecks >= 0),
    ADD COLUMN is_active boolean GENERATED ALWAYS AS (enabled) STORED;

ALTER TABLE plan_bonuses
    ADD COLUMN discount_percent integer CHECK (discount_percent BETWEEN 0 AND 100),
    ADD COLUMN monthly_cap_kopecks bigint CHECK (monthly_cap_kopecks >= 0),
    ADD COLUMN monthly_count_limit integer CHECK (monthly_count_limit > 0),
    ADD COLUMN extra_days integer CHECK (extra_days > 0),
    ADD COLUMN period text NOT NULL DEFAULT 'month' CHECK (period = 'month'),
    ADD COLUMN params_json jsonb NOT NULL DEFAULT '{}' CHECK (jsonb_typeof(params_json) = 'object');

-- +goose Down
ALTER TABLE plan_bonuses
    DROP COLUMN params_json,
    DROP COLUMN period,
    DROP COLUMN extra_days,
    DROP COLUMN monthly_count_limit,
    DROP COLUMN monthly_cap_kopecks,
    DROP COLUMN discount_percent;

ALTER TABLE plans
    DROP COLUMN is_active,
    DROP COLUMN extra_seat_price_kopecks,
    DROP COLUMN seats_included,
    DROP COLUMN trial_days,
    DROP COLUMN billing_period,
    DROP COLUMN audience;
