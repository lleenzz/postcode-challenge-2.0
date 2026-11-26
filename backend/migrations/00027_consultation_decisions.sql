-- +goose Up
ALTER TABLE usage_history ADD COLUMN decision_code text, ADD COLUMN rules_version text;
ALTER TABLE cashback_orders ADD COLUMN decision_code text, ADD COLUMN rules_version text;
ALTER TABLE subscription_extra_usage ADD COLUMN id bigint GENERATED ALWAYS AS IDENTITY UNIQUE,
    ADD COLUMN decision_code text, ADD COLUMN rules_version text;
GRANT USAGE ON SEQUENCE subscription_extra_usage_id_seq TO postpremium_api;
ALTER TABLE company_usage ADD COLUMN decision_code text, ADD COLUMN rules_version text;

-- +goose Down
ALTER TABLE company_usage DROP COLUMN rules_version, DROP COLUMN decision_code;
ALTER TABLE subscription_extra_usage DROP COLUMN rules_version, DROP COLUMN decision_code, DROP COLUMN id;
ALTER TABLE cashback_orders DROP COLUMN rules_version, DROP COLUMN decision_code;
ALTER TABLE usage_history DROP COLUMN rules_version, DROP COLUMN decision_code;
