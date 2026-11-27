-- +goose Up
ALTER TABLE versioned_subscription_options ADD COLUMN next_categories text[]
    CHECK (cardinality(next_categories) BETWEEN 1 AND 6);
GRANT UPDATE (categories, next_categories) ON versioned_subscription_options TO postpremium_api;

-- +goose Down
REVOKE UPDATE (categories, next_categories) ON versioned_subscription_options FROM postpremium_api;
ALTER TABLE versioned_subscription_options DROP COLUMN next_categories;
