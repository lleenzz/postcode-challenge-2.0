-- +goose Up
ALTER TABLE invoices ADD COLUMN billing_month date, ADD COLUMN paid_at timestamptz,
    ADD COLUMN payment_key text;
ALTER TABLE invoices ADD UNIQUE (company_id,billing_month), ADD UNIQUE (company_id,payment_key);
GRANT SELECT, INSERT ON invoices,api_keys TO postpremium_api;
GRANT UPDATE (status,paid_at,payment_key) ON invoices TO postpremium_api;
GRANT UPDATE (revoked_at) ON api_keys TO postpremium_api;
GRANT USAGE ON SEQUENCE invoices_id_seq,api_keys_id_seq TO postpremium_api;

-- +goose Down
REVOKE USAGE ON SEQUENCE invoices_id_seq,api_keys_id_seq FROM postpremium_api;
REVOKE UPDATE (revoked_at) ON api_keys FROM postpremium_api;
REVOKE UPDATE (status,paid_at,payment_key) ON invoices FROM postpremium_api;
REVOKE SELECT, INSERT ON invoices,api_keys FROM postpremium_api;
ALTER TABLE invoices DROP COLUMN payment_key,DROP COLUMN paid_at,DROP COLUMN billing_month;
