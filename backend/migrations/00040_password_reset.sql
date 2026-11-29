-- +goose Up
CREATE TABLE password_reset_codes (
    user_id bigint PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
    code_hash bytea NOT NULL CHECK (octet_length(code_hash) = 32),
    password_fingerprint bytea NOT NULL CHECK (octet_length(password_fingerprint) = 32),
    issued_at timestamptz NOT NULL,
    expires_at timestamptz NOT NULL CHECK (expires_at > issued_at),
    attempts smallint NOT NULL DEFAULT 0 CHECK (attempts BETWEEN 0 AND 5)
);

GRANT SELECT, INSERT, UPDATE, DELETE ON password_reset_codes TO postpremium_api;

-- +goose Down
DROP TABLE password_reset_codes;
