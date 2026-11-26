-- +goose Up
CREATE TABLE company_limit_pools (
  company_id bigint PRIMARY KEY REFERENCES companies ON DELETE CASCADE,
  monthly_minor bigint NOT NULL CHECK (monthly_minor BETWEEN 0 AND 100000000),
  version bigint NOT NULL DEFAULT 1 CHECK (version > 0)
);
CREATE TABLE company_departments (
  company_id bigint NOT NULL REFERENCES company_limit_pools ON DELETE CASCADE,
  name text NOT NULL CHECK (length(name) BETWEEN 1 AND 80),
  monthly_minor bigint NOT NULL CHECK (monthly_minor BETWEEN 0 AND 100000000),
  PRIMARY KEY (company_id, name)
);
CREATE TABLE company_employee_limits (
  company_id bigint NOT NULL,
  user_id bigint NOT NULL,
  department text,
  monthly_minor bigint NOT NULL CHECK (monthly_minor BETWEEN 0 AND 100000000),
  PRIMARY KEY (company_id, user_id),
  FOREIGN KEY (company_id, user_id) REFERENCES company_members ON DELETE CASCADE,
  FOREIGN KEY (company_id, department) REFERENCES company_departments ON DELETE CASCADE,
  FOREIGN KEY (company_id) REFERENCES company_limit_pools ON DELETE CASCADE
);
GRANT SELECT, INSERT, UPDATE ON company_limit_pools TO postpremium_api;
GRANT SELECT, INSERT, DELETE ON company_departments,company_employee_limits TO postpremium_api;

-- +goose Down
DROP TABLE company_employee_limits;
DROP TABLE company_departments;
DROP TABLE company_limit_pools;
