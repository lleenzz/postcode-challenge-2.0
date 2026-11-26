-- +goose Up
CREATE TABLE cashback_orders (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id bigint NOT NULL REFERENCES users ON DELETE CASCADE,
    request_key text NOT NULL,
    service text NOT NULL,
    quantity integer NOT NULL CHECK (quantity BETWEEN 1 AND 10),
    total bigint NOT NULL CHECK (total > 0),
    spent bigint NOT NULL CHECK (spent BETWEEN 0 AND total),
    requested bigint NOT NULL CHECK (requested >= 0),
    max_spend bigint NOT NULL CHECK (max_spend >= spent),
    earned bigint NOT NULL CHECK (earned >= 0),
    debt_payment bigint NOT NULL CHECK (debt_payment BETWEEN 0 AND earned),
    paid_at timestamptz NOT NULL,
    expires_at timestamptz NOT NULL,
    refunded_at timestamptz,
    refund_key text,
    UNIQUE (user_id, request_key),
    UNIQUE (user_id, refund_key),
    UNIQUE (user_id, id)
);
CREATE INDEX cashback_orders_history ON cashback_orders(user_id,id DESC);
CREATE TABLE cashback_allocations (
    user_id bigint NOT NULL,
    order_id bigint NOT NULL,
    lot_id bigint NOT NULL,
    amount bigint NOT NULL CHECK (amount > 0),
    PRIMARY KEY (user_id,order_id,lot_id),
    FOREIGN KEY (user_id,order_id) REFERENCES cashback_orders(user_id,id) ON DELETE CASCADE,
    FOREIGN KEY (user_id,lot_id) REFERENCES cashback_orders(user_id,id) ON DELETE CASCADE
);
CREATE INDEX cashback_allocations_lot ON cashback_allocations(user_id,lot_id);
GRANT SELECT, INSERT ON cashback_orders, cashback_allocations TO postpremium_api;
GRANT UPDATE(refunded_at,refund_key) ON cashback_orders TO postpremium_api;
GRANT USAGE ON SEQUENCE cashback_orders_id_seq TO postpremium_api;

-- +goose Down
DROP TABLE cashback_allocations;
DROP TABLE cashback_orders;
