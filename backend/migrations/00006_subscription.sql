-- +goose Up
CREATE ROLE postpremium_api NOLOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOREPLICATION;
CREATE TABLE subscription_policy (
    singleton boolean PRIMARY KEY DEFAULT true CHECK (singleton),
    trial_days integer NOT NULL DEFAULT 7 CHECK (trial_days BETWEEN 1 AND 365),
    pause_days integer NOT NULL DEFAULT 30 CHECK (pause_days BETWEEN 1 AND 365),
    pause_window_months integer NOT NULL DEFAULT 12 CHECK (pause_window_months BETWEEN 1 AND 120),
    retry_hours integer[] NOT NULL DEFAULT '{1,24}' CHECK (0 < ALL(retry_hours) AND cardinality(retry_hours) <= 30)
);
INSERT INTO subscription_policy DEFAULT VALUES;
ALTER TABLE plans ADD COLUMN enabled boolean NOT NULL DEFAULT true;
CREATE TABLE plan_bonuses (
    plan_id bigint REFERENCES plans ON DELETE CASCADE,
    bonus_id bigint REFERENCES bonuses ON DELETE CASCADE,
    PRIMARY KEY(plan_id,bonus_id)
);
INSERT INTO plan_bonuses SELECT p.id,b.id FROM plans p CROSS JOIN bonuses b
WHERE p.code='premium' AND b.code IN ('shipping_discount','priority_service','extra_storage','partner_offer');
ALTER TABLE bonuses ADD COLUMN exclusions text NOT NULL DEFAULT 'Только для личной подписки и в пределах расчётного периода';
ALTER TABLE bonuses ADD CONSTRAINT partner_offer_assumption CHECK (code <> 'partner_offer' OR is_assumption);
ALTER TABLE subscriptions
    ADD COLUMN period_start timestamptz,
    ADD COLUMN current_period_end timestamptz,
    ADD COLUMN pause_from timestamptz,
    ADD COLUMN pause_until timestamptz,
    ADD COLUMN price_minor_snapshot bigint CHECK (price_minor_snapshot >= 0),
    ADD COLUMN mock_token text,
    ADD COLUMN used_trial boolean NOT NULL DEFAULT false,
    ADD COLUMN awaiting_payment boolean NOT NULL DEFAULT false;
CREATE UNIQUE INDEX subscription_live ON subscriptions(user_id) WHERE status IN ('trial','active','paused') OR awaiting_payment;
CREATE UNIQUE INDEX subscription_first_trial ON subscriptions(user_id) WHERE used_trial;
CREATE INDEX subscription_due ON subscriptions(current_period_end) WHERE user_id IS NOT NULL;
ALTER TABLE subscription_events ADD COLUMN from_status text, ADD COLUMN to_status text, ADD COLUMN initiator text;
ALTER TABLE payments_mock ADD COLUMN user_id bigint REFERENCES users ON DELETE CASCADE,
    ADD COLUMN currency text NOT NULL DEFAULT 'RUB', ADD COLUMN decline_code text,
    ADD COLUMN attempts integer NOT NULL DEFAULT 1, ADD COLUMN next_attempt timestamptz,
    ADD COLUMN request_hash bytea, ADD COLUMN response_snapshot jsonb,
    ADD COLUMN price_minor_snapshot bigint CHECK(price_minor_snapshot >= 0),
    ADD UNIQUE(user_id,idempotency_key);
CREATE TABLE subscription_requests (
    user_id bigint REFERENCES users ON DELETE CASCADE, key text NOT NULL,
    request_hash bytea NOT NULL, http_status integer NOT NULL, response jsonb NOT NULL,
    PRIMARY KEY(user_id,key)
);
ALTER TABLE bonus_activations ADD COLUMN period_start timestamptz,
    ADD COLUMN used integer NOT NULL DEFAULT 0 CHECK (used >= 0),
    ADD UNIQUE(subscription_id,bonus_id,period_start);
ALTER TABLE usage_history ADD COLUMN user_id bigint REFERENCES users ON DELETE CASCADE,
    ADD COLUMN idempotency_key text, ADD COLUMN response_snapshot jsonb, ADD UNIQUE(user_id,idempotency_key);
GRANT USAGE ON SCHEMA public TO postpremium_api;
GRANT SELECT ON users,companies,company_members,plans,bonuses,plan_bonuses,subscription_policy TO postpremium_api;
GRANT INSERT ON users,consents,audit_log,subscription_events,usage_history,subscription_requests TO postpremium_api;
GRANT SELECT ON consents,subscription_events,usage_history,subscription_requests TO postpremium_api;
GRANT SELECT,INSERT,DELETE ON sessions TO postpremium_api;
GRANT SELECT,INSERT,UPDATE ON subscriptions,payments_mock,bonus_activations TO postpremium_api;
GRANT USAGE ON SEQUENCE users_id_seq,consents_id_seq,audit_log_id_seq,subscription_events_id_seq,usage_history_id_seq,
    subscriptions_id_seq,payments_mock_id_seq,bonus_activations_id_seq TO postpremium_api;

-- +goose Down
DROP OWNED BY postpremium_api;
DROP ROLE postpremium_api;
ALTER TABLE usage_history DROP COLUMN response_snapshot, DROP COLUMN idempotency_key, DROP COLUMN user_id;
ALTER TABLE bonus_activations DROP COLUMN period_start, DROP COLUMN used;
DROP TABLE subscription_requests;
ALTER TABLE payments_mock DROP COLUMN user_id, DROP COLUMN currency, DROP COLUMN decline_code, DROP COLUMN attempts,
    DROP COLUMN next_attempt, DROP COLUMN request_hash, DROP COLUMN response_snapshot, DROP COLUMN price_minor_snapshot;
ALTER TABLE subscription_events DROP COLUMN from_status, DROP COLUMN to_status, DROP COLUMN initiator;
DROP INDEX subscription_live;
DROP INDEX subscription_first_trial;
DROP INDEX subscription_due;
ALTER TABLE subscriptions DROP COLUMN period_start,DROP COLUMN current_period_end,DROP COLUMN pause_from,DROP COLUMN pause_until,
    DROP COLUMN price_minor_snapshot,DROP COLUMN mock_token,DROP COLUMN used_trial,DROP COLUMN awaiting_payment;
ALTER TABLE bonuses DROP CONSTRAINT partner_offer_assumption, DROP COLUMN exclusions;
DROP TABLE plan_bonuses;
ALTER TABLE plans DROP COLUMN enabled;
DROP TABLE subscription_policy;
