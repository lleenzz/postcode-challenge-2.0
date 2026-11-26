-- +goose Up
ALTER TABLE company_members DROP CONSTRAINT company_members_role_check;
ALTER TABLE company_members ADD CONSTRAINT company_members_role_check
    CHECK (role IN ('company_admin', 'company_user', 'company_accountant'));

CREATE TABLE company_invites (
    company_id bigint NOT NULL REFERENCES companies ON DELETE CASCADE,
    token_hash bytea NOT NULL CHECK (octet_length(token_hash) = 32),
    email_hash bytea NOT NULL CHECK (octet_length(email_hash) = 32),
    role text NOT NULL CHECK (role IN ('company_admin', 'company_user', 'company_accountant')),
    expires_at timestamptz NOT NULL,
    PRIMARY KEY (company_id, token_hash)
);
GRANT SELECT, INSERT, DELETE ON company_invites TO postpremium_api;
GRANT UPDATE (role), DELETE ON company_members TO postpremium_api;

-- +goose Down
REVOKE UPDATE (role), DELETE ON company_members FROM postpremium_api;
DROP TABLE company_invites;
ALTER TABLE company_members DROP CONSTRAINT company_members_role_check;
DELETE FROM company_members WHERE role = 'company_accountant';
ALTER TABLE company_members ADD CONSTRAINT company_members_role_check
    CHECK (role IN ('company_admin', 'company_user'));
