-- +goose Up
CREATE TABLE standard_price_variants (
    variant text PRIMARY KEY CHECK (variant IN ('A', 'B')),
    price_kopecks bigint NOT NULL CHECK (price_kopecks BETWEEN 1 AND 1000000),
    is_assumption boolean NOT NULL DEFAULT true CHECK (is_assumption)
);
INSERT INTO standard_price_variants (variant, price_kopecks) VALUES ('A', 2900), ('B', 4900);

CREATE TABLE demand_visits (
    id uuid PRIMARY KEY,
    variant text NOT NULL REFERENCES standard_price_variants (variant),
    price_kopecks bigint NOT NULL,
    utm jsonb NOT NULL DEFAULT '{}',
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE demand_user_visits (
    user_id bigint PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
    visit_id uuid NOT NULL REFERENCES demand_visits (id) ON DELETE CASCADE
);

ALTER TABLE preorders ADD COLUMN plan_code text REFERENCES plans (code);
ALTER TABLE preorders ADD COLUMN visit_id uuid REFERENCES demand_visits (id) ON DELETE SET NULL;
ALTER TABLE funnel_events ADD COLUMN visit_id uuid REFERENCES demand_visits (id) ON DELETE CASCADE;
ALTER TABLE funnel_events ADD COLUMN plan_code text REFERENCES plans (code);
CREATE UNIQUE INDEX funnel_events_visit_step_idx ON funnel_events (visit_id, event_type) WHERE visit_id IS NOT NULL;

GRANT SELECT ON standard_price_variants TO postpremium_api;
GRANT SELECT, INSERT ON demand_visits, demand_user_visits, funnel_events, preorders TO postpremium_api;
GRANT USAGE ON SEQUENCE funnel_events_id_seq, preorders_id_seq TO postpremium_api;

-- +goose Down
REVOKE USAGE ON SEQUENCE funnel_events_id_seq, preorders_id_seq FROM postpremium_api;
REVOKE SELECT, INSERT ON funnel_events, preorders FROM postpremium_api;
DROP INDEX funnel_events_visit_step_idx;
ALTER TABLE funnel_events DROP COLUMN plan_code, DROP COLUMN visit_id;
ALTER TABLE preorders DROP COLUMN visit_id, DROP COLUMN plan_code;
DROP TABLE demand_user_visits, demand_visits, standard_price_variants;
