-- +goose Up
CREATE TABLE subscriptions (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id bigint REFERENCES users (id) ON DELETE CASCADE,
    company_id bigint REFERENCES companies (id) ON DELETE CASCADE,
    plan_id bigint NOT NULL REFERENCES plans (id),
    status text NOT NULL CHECK (status IN ('trial', 'active', 'paused', 'cancelled', 'expired')),
    created_at timestamptz NOT NULL DEFAULT now(),
    CHECK (num_nonnulls(user_id, company_id) = 1)
);
CREATE INDEX subscriptions_user_idx ON subscriptions (user_id);
CREATE INDEX subscriptions_company_idx ON subscriptions (company_id);

CREATE TABLE subscription_events (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    subscription_id bigint NOT NULL REFERENCES subscriptions (id) ON DELETE CASCADE,
    event_type text NOT NULL,
    occurred_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX subscription_events_subscription_idx ON subscription_events (subscription_id, occurred_at);

CREATE TABLE bonus_activations (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    subscription_id bigint NOT NULL REFERENCES subscriptions (id) ON DELETE CASCADE,
    bonus_id bigint NOT NULL REFERENCES bonuses (id),
    activated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX bonus_activations_subscription_idx ON bonus_activations (subscription_id, bonus_id);

CREATE TABLE usage_history (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    activation_id bigint NOT NULL REFERENCES bonus_activations (id) ON DELETE CASCADE,
    quantity integer NOT NULL CHECK (quantity > 0),
    saved_kopecks bigint NOT NULL CHECK (saved_kopecks >= 0),
    occurred_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX usage_history_activation_idx ON usage_history (activation_id, occurred_at);

CREATE TABLE payments_mock (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    subscription_id bigint NOT NULL REFERENCES subscriptions (id) ON DELETE CASCADE,
    idempotency_key text NOT NULL,
    amount_kopecks bigint NOT NULL CHECK (amount_kopecks >= 0),
    status text NOT NULL CHECK (status IN ('pending', 'success', 'fail')),
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (subscription_id, idempotency_key)
);

CREATE TABLE invoices (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    company_id bigint NOT NULL REFERENCES companies (id) ON DELETE CASCADE,
    amount_kopecks bigint NOT NULL CHECK (amount_kopecks >= 0),
    status text NOT NULL CHECK (status IN ('issued', 'paid')),
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX invoices_company_idx ON invoices (company_id, created_at);

CREATE TABLE preorders (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    email text,
    phone text,
    created_at timestamptz NOT NULL DEFAULT now(),
    CHECK (num_nonnulls(email, phone) >= 1)
);
CREATE UNIQUE INDEX preorders_email_idx ON preorders (email);
CREATE UNIQUE INDEX preorders_phone_idx ON preorders (phone);
ALTER TABLE consents ALTER COLUMN user_id DROP NOT NULL;
ALTER TABLE consents ADD COLUMN preorder_id bigint REFERENCES preorders (id) ON DELETE CASCADE;
ALTER TABLE consents ADD CONSTRAINT consents_one_subject CHECK (num_nonnulls(user_id, preorder_id) = 1);
ALTER TABLE consents ADD CONSTRAINT consents_preorder_purpose_version_key UNIQUE (preorder_id, purpose, version);

CREATE TABLE funnel_events (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id bigint REFERENCES users (id) ON DELETE SET NULL,
    event_type text NOT NULL,
    occurred_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX funnel_events_type_idx ON funnel_events (event_type, occurred_at);

CREATE TABLE audit_log (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    actor_id bigint REFERENCES users (id) ON DELETE SET NULL,
    company_id bigint REFERENCES companies (id) ON DELETE CASCADE,
    action text NOT NULL,
    occurred_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX audit_log_company_idx ON audit_log (company_id, occurred_at);

CREATE TABLE api_keys (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    company_id bigint NOT NULL REFERENCES companies (id) ON DELETE CASCADE,
    token_hash bytea NOT NULL UNIQUE CHECK (octet_length(token_hash) = 32),
    scopes text[] NOT NULL CHECK (cardinality(scopes) > 0),
    created_at timestamptz NOT NULL DEFAULT now(),
    revoked_at timestamptz
);
CREATE INDEX api_keys_company_idx ON api_keys (company_id);

-- +goose Down
DROP TABLE api_keys;
DROP TABLE audit_log;
DROP TABLE funnel_events;
DELETE FROM consents WHERE preorder_id IS NOT NULL;
ALTER TABLE consents DROP CONSTRAINT consents_one_subject;
ALTER TABLE consents DROP COLUMN preorder_id;
ALTER TABLE consents ALTER COLUMN user_id SET NOT NULL;
DROP TABLE preorders;
DROP TABLE invoices;
DROP TABLE payments_mock;
DROP TABLE usage_history;
DROP TABLE bonus_activations;
DROP TABLE subscription_events;
DROP TABLE subscriptions;
