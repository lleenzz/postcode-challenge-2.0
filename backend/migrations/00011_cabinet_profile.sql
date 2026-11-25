-- +goose Up
ALTER TABLE users ADD COLUMN display_name text NOT NULL DEFAULT '' CHECK (char_length(display_name) <= 80);
GRANT UPDATE (display_name, password_hash) ON users TO postpremium_api;
GRANT DELETE ON users TO postpremium_api;
ALTER TABLE consents ADD COLUMN revoked_at timestamptz;
GRANT UPDATE (revoked_at) ON consents TO postpremium_api;
CREATE TABLE erased_account_payment_totals (
    currency text NOT NULL,
    kind text NOT NULL,
    status text NOT NULL,
    payment_count bigint NOT NULL,
    amount_minor bigint NOT NULL,
    PRIMARY KEY (currency, kind, status)
);
GRANT SELECT, INSERT, UPDATE ON erased_account_payment_totals TO postpremium_api;

-- +goose Down
REVOKE UPDATE (revoked_at) ON consents FROM postpremium_api;
ALTER TABLE consents DROP COLUMN revoked_at;
DROP TABLE erased_account_payment_totals;
REVOKE DELETE ON users FROM postpremium_api;
REVOKE UPDATE (display_name, password_hash) ON users FROM postpremium_api;
ALTER TABLE users DROP COLUMN display_name;
