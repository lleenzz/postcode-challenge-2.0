-- +goose Up
CREATE TABLE company_usage (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    company_id bigint NOT NULL REFERENCES companies ON DELETE CASCADE,
    user_id bigint REFERENCES users ON DELETE SET NULL,
    department text,
    request_key text NOT NULL,
    service text NOT NULL CHECK (service IN ('shipping', 'packaging', 'courier')),
    quantity integer NOT NULL CHECK (quantity BETWEEN 1 AND 10),
    amount_minor bigint NOT NULL CHECK (amount_minor >= 0),
    saved_minor bigint NOT NULL CHECK (saved_minor >= 0),
    occurred_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE(company_id,user_id,request_key)
);
CREATE INDEX company_usage_period ON company_usage(company_id,occurred_at DESC);
GRANT SELECT, INSERT ON company_usage TO postpremium_api;
GRANT USAGE ON SEQUENCE company_usage_id_seq TO postpremium_api;

-- +goose Down
DROP TABLE company_usage;
