-- +goose Up
CREATE TABLE tariff_budget_periods (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    subscription_id bigint NOT NULL REFERENCES subscriptions (id) ON DELETE CASCADE,
    tariff_code text NOT NULL,
    tariff_version integer NOT NULL,
    starts_at timestamptz NOT NULL,
    ends_at timestamptz NOT NULL,
    base_limit_kopecks bigint NOT NULL CHECK (base_limit_kopecks >= 0),
    extra_limit_kopecks bigint NOT NULL CHECK (extra_limit_kopecks >= 0),
    base_used_kopecks bigint NOT NULL DEFAULT 0 CHECK (base_used_kopecks BETWEEN 0 AND base_limit_kopecks),
    extra_used_kopecks bigint NOT NULL DEFAULT 0 CHECK (extra_used_kopecks BETWEEN 0 AND extra_limit_kopecks),
    FOREIGN KEY (tariff_code, tariff_version) REFERENCES tariff_versions (code, version),
    UNIQUE (subscription_id, starts_at),
    UNIQUE (id, tariff_code, tariff_version),
    CHECK (ends_at > starts_at)
);

CREATE TABLE tariff_budget_operations (
    period_id bigint NOT NULL,
    operation_key text NOT NULL CHECK (char_length(btrim(operation_key)) BETWEEN 1 AND 128),
    tariff_code text NOT NULL,
    tariff_version integer NOT NULL,
    service_code text NOT NULL REFERENCES tariff_services (code),
    offer_code text,
    budget text CHECK (budget IN ('base', 'extra')),
    price_kopecks bigint NOT NULL CHECK (price_kopecks > 0),
    ordinary_discount_kopecks bigint NOT NULL CHECK (ordinary_discount_kopecks BETWEEN 0 AND price_kopecks),
    premium_discount_kopecks bigint NOT NULL CHECK (premium_discount_kopecks BETWEEN 0 AND price_kopecks - ordinary_discount_kopecks),
    completed_at timestamptz NOT NULL,
    refunded_at timestamptz,
    restored_budget boolean NOT NULL DEFAULT false,
    PRIMARY KEY (period_id, operation_key),
    FOREIGN KEY (period_id, tariff_code, tariff_version)
        REFERENCES tariff_budget_periods (id, tariff_code, tariff_version) ON DELETE CASCADE,
    FOREIGN KEY (tariff_code, tariff_version, offer_code)
        REFERENCES tariff_offer_rules (tariff_code, tariff_version, code),
    CHECK (
        (premium_discount_kopecks = 0 AND budget IS NULL AND offer_code IS NULL)
        OR (premium_discount_kopecks > 0 AND budget IS NOT NULL AND offer_code IS NOT NULL)
    ),
    CHECK (refunded_at IS NULL OR refunded_at >= completed_at),
    CHECK (NOT restored_budget OR (refunded_at IS NOT NULL AND premium_discount_kopecks > 0))
);

GRANT SELECT, INSERT ON tariff_budget_periods, tariff_budget_operations TO postpremium_api;
GRANT UPDATE (base_used_kopecks, extra_used_kopecks) ON tariff_budget_periods TO postpremium_api;
GRANT UPDATE (refunded_at, restored_budget) ON tariff_budget_operations TO postpremium_api;
GRANT USAGE ON SEQUENCE tariff_budget_periods_id_seq TO postpremium_api;

-- +goose Down
DROP TABLE tariff_budget_operations;
DROP TABLE tariff_budget_periods;
