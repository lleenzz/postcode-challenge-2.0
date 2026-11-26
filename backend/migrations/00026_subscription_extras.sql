-- +goose Up
CREATE TABLE subscription_extra_choices (
    subscription_id bigint NOT NULL REFERENCES subscriptions ON DELETE CASCADE,
    period_start timestamptz NOT NULL,
    code text NOT NULL CHECK (code IN ('packaging','storage','courier','protection','returns')),
    PRIMARY KEY (subscription_id, period_start, code)
);
CREATE TABLE subscription_extra_usage (
    subscription_id bigint NOT NULL REFERENCES subscriptions ON DELETE CASCADE,
    period_start timestamptz NOT NULL,
    user_id bigint REFERENCES users ON DELETE SET NULL,
    request_key text NOT NULL,
    code text NOT NULL CHECK (code IN ('packaging','storage','courier','protection','returns','meeting')),
    saved_minor bigint NOT NULL CHECK (saved_minor > 0),
    occurred_at timestamptz NOT NULL,
    UNIQUE (user_id, request_key)
);
CREATE INDEX subscription_extra_usage_period ON subscription_extra_usage(subscription_id, period_start);
CREATE TABLE subscription_demo_receipts (
    user_id bigint NOT NULL REFERENCES users ON DELETE CASCADE,
    reference text NOT NULL,
    subscription_id bigint NOT NULL REFERENCES subscriptions ON DELETE CASCADE,
    period_start timestamptz NOT NULL,
    PRIMARY KEY (user_id, reference)
);
CREATE INDEX subscription_demo_receipts_period ON subscription_demo_receipts(subscription_id, period_start);
CREATE TABLE subscription_family_members (
    owner_id bigint NOT NULL REFERENCES users ON DELETE CASCADE,
    member_id bigint PRIMARY KEY REFERENCES users ON DELETE CASCADE,
    CHECK (owner_id <> member_id)
);
CREATE INDEX subscription_family_owner ON subscription_family_members(owner_id);
CREATE TABLE subscription_family_invites (
    owner_id bigint PRIMARY KEY REFERENCES users ON DELETE CASCADE,
    token_hash bytea NOT NULL UNIQUE,
    expires_at timestamptz NOT NULL
);
CREATE TABLE company_extra_choices (
    company_id bigint NOT NULL REFERENCES companies ON DELETE CASCADE,
    month_start date NOT NULL,
    service text NOT NULL CHECK (service IN ('packaging','courier')),
    PRIMARY KEY (company_id, month_start)
);
ALTER TABLE company_usage ADD COLUMN extra_saved_minor bigint NOT NULL DEFAULT 0
    CHECK (extra_saved_minor BETWEEN 0 AND saved_minor);
GRANT SELECT, INSERT, DELETE ON subscription_extra_choices, subscription_family_members, subscription_family_invites, company_extra_choices TO postpremium_api;
GRANT SELECT, INSERT ON subscription_extra_usage, subscription_demo_receipts TO postpremium_api;

-- +goose Down
ALTER TABLE company_usage DROP COLUMN extra_saved_minor;
DROP TABLE company_extra_choices;
DROP TABLE subscription_family_invites;
DROP TABLE subscription_family_members;
DROP TABLE subscription_demo_receipts;
DROP TABLE subscription_extra_usage;
DROP TABLE subscription_extra_choices;
