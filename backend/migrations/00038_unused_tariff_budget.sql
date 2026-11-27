-- +goose Up
CREATE TABLE tariff_storage_vouchers (
    period_id bigint PRIMARY KEY REFERENCES tariff_budget_periods(id) ON DELETE CASCADE,
    user_id bigint NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    amount_kopecks bigint NOT NULL CHECK (amount_kopecks > 0),
    expires_at timestamptz NOT NULL,
    order_id bigint UNIQUE REFERENCES cashback_orders(id) ON DELETE SET NULL
);
CREATE INDEX tariff_storage_vouchers_user ON tariff_storage_vouchers(user_id,expires_at);
GRANT SELECT, INSERT, UPDATE (order_id) ON tariff_storage_vouchers TO postpremium_api;

-- +goose Down
DROP TABLE tariff_storage_vouchers;
