-- +goose Up
INSERT INTO plans (code, name, price_kopecks, enabled)
VALUES ('tariff-versioned', 'Версионированный тариф', 0, false)
ON CONFLICT (code) DO NOTHING;

CREATE TABLE versioned_subscription_options (
    subscription_id bigint PRIMARY KEY REFERENCES subscriptions (id) ON DELETE CASCADE,
    tariff_code text NOT NULL,
    tariff_version integer NOT NULL,
    seats integer NOT NULL CHECK (seats BETWEEN 1 AND 10000),
    categories text[] NOT NULL CHECK (cardinality(categories) BETWEEN 1 AND 6),
    mock_token text NOT NULL,
    FOREIGN KEY (tariff_code, tariff_version) REFERENCES tariff_versions (code, version)
);

GRANT SELECT, INSERT ON versioned_subscription_options TO postpremium_api;
GRANT UPDATE (ends_at) ON tariff_budget_periods TO postpremium_api;

-- +goose Down
REVOKE UPDATE (ends_at) ON tariff_budget_periods FROM postpremium_api;
DROP TABLE versioned_subscription_options;
DELETE FROM plans p WHERE p.code = 'tariff-versioned'
AND NOT EXISTS (SELECT 1 FROM subscriptions s WHERE s.plan_id = p.id);
