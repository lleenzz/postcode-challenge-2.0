-- +goose Up
CREATE TABLE consents (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id bigint NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    purpose text NOT NULL CHECK (length(trim(purpose)) > 0),
    version text NOT NULL CHECK (length(trim(version)) > 0),
    granted_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (user_id, purpose, version)
);

-- +goose Down
DROP TABLE consents;
