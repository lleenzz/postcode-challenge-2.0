-- +goose Up
GRANT UPDATE (last_seen_at) ON sessions TO postpremium_api;

-- +goose Down
REVOKE UPDATE (last_seen_at) ON sessions FROM postpremium_api;
