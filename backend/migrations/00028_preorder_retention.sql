-- +goose Up
CREATE INDEX preorders_retention_idx ON preorders (created_at, id);
GRANT DELETE ON preorders TO postpremium_api;

-- +goose Down
REVOKE DELETE ON preorders FROM postpremium_api;
DROP INDEX preorders_retention_idx;
