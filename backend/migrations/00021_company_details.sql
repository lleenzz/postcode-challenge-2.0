-- +goose Up
CREATE TABLE company_details (
    company_id bigint PRIMARY KEY REFERENCES companies (id) ON DELETE CASCADE,
    inn text NOT NULL UNIQUE,
    kpp text NOT NULL,
    CHECK ((inn ~ '^[0-9]{10}$' AND kpp ~ '^[0-9]{9}$') OR
           (inn ~ '^[0-9]{12}$' AND kpp = ''))
);

GRANT SELECT, INSERT ON company_details TO postpremium_api;
GRANT INSERT ON companies, company_members TO postpremium_api;
GRANT USAGE ON SEQUENCE companies_id_seq TO postpremium_api;

-- +goose Down
REVOKE USAGE ON SEQUENCE companies_id_seq FROM postpremium_api;
REVOKE INSERT ON companies, company_members FROM postpremium_api;
DROP TABLE company_details;
