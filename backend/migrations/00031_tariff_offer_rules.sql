-- +goose Up
CREATE TABLE tariff_services (
    code text PRIMARY KEY,
    category_code text NOT NULL REFERENCES tariff_categories (code),
    name text NOT NULL
);

CREATE TABLE tariff_service_economics (
    service_code text NOT NULL REFERENCES tariff_services (code),
    audience text NOT NULL CHECK (audience IN ('b2c', 'family', 'b2b')),
    margin_kopecks bigint NOT NULL CHECK (margin_kopecks >= 0),
    incremental_bps integer NOT NULL CHECK (incremental_bps BETWEEN 0 AND 10000),
    operation_cost_kopecks bigint NOT NULL CHECK (operation_cost_kopecks >= 0),
    is_assumption boolean NOT NULL DEFAULT true,
    source text NOT NULL CHECK (btrim(source) <> ''),
    PRIMARY KEY (service_code, audience)
);

CREATE TABLE tariff_offer_rules (
    tariff_code text NOT NULL,
    tariff_version integer NOT NULL,
    code text NOT NULL CHECK (btrim(code) <> ''),
    service_code text NOT NULL REFERENCES tariff_services (code),
    budget text NOT NULL CHECK (budget IN ('base', 'extra')),
    fixed_kopecks bigint NOT NULL DEFAULT 0 CHECK (fixed_kopecks >= 0),
    rate_bps integer NOT NULL DEFAULT 0 CHECK (rate_bps BETWEEN 0 AND 10000),
    operation_cap_kopecks bigint NOT NULL CHECK (operation_cap_kopecks > 0),
    is_assumption boolean NOT NULL DEFAULT true,
    source text NOT NULL CHECK (btrim(source) <> ''),
    PRIMARY KEY (tariff_code, tariff_version, code),
    FOREIGN KEY (tariff_code, tariff_version) REFERENCES tariff_versions (code, version),
    CHECK ((fixed_kopecks > 0) <> (rate_bps > 0))
);

CREATE INDEX tariff_offer_rules_by_service ON tariff_offer_rules (tariff_code, tariff_version, service_code);

INSERT INTO tariff_services VALUES
    ('shipping', 'shipping_packaging', 'Нерегулируемое отправление'),
    ('packaging', 'shipping_packaging', 'Упаковка'),
    ('storage_extension', 'pickup_storage', 'Продление хранения'),
    ('courier', 'courier_delivery', 'Курьер и сбор партии'),
    ('protection', 'protection_returns', 'Защита отправления'),
    ('return', 'protection_returns', 'Возврат отправления');

INSERT INTO tariff_service_economics (
    service_code, audience, margin_kopecks, incremental_bps, operation_cost_kopecks, source
)
SELECT params.service_code, audiences.audience, params.margin, params.incremental, 300,
       '1.pdf, раздел о фильтре антиканнибализации. Расход на операцию выбран по верхней границе диапазона.'
FROM (VALUES
    ('shipping', 15000, 4000),
    ('packaging', 5000, 7000),
    ('courier', 8000, 7500),
    ('protection', 10000, 6000),
    ('return', 6000, 6500)
) AS params(service_code, margin, incremental)
CROSS JOIN (VALUES ('b2c'), ('family'), ('b2b')) AS audiences(audience)
WHERE params.service_code <> 'shipping' OR audiences.audience <> 'b2b'
UNION ALL
SELECT 'shipping', 'b2b', 8000, 5000, 300,
       '1.pdf, раздел о фильтре антиканнибализации. Расход на операцию выбран по верхней границе диапазона.';

-- The PDF specifies rates. Budget assignment and per-operation caps are demo assumptions.
INSERT INTO tariff_offer_rules (
    tariff_code, tariff_version, code, service_code, budget, rate_bps, operation_cap_kopecks, source
)
SELECT tariff.code, tariff.version, rule.service_code, rule.service_code, rule.budget,
       CASE WHEN tariff.audience = 'b2b' AND rule.service_code = 'courier' THEN 1500 ELSE rule.rate END,
       rule.cap, '1.pdf, категории конструктора. Источник бюджета и потолок на операцию — допущения прототипа.'
FROM tariff_versions AS tariff
CROSS JOIN (VALUES
    ('shipping', 'base', 500, 1500),
    ('packaging', 'base', 3000, 1800),
    ('storage_extension', 'base', 5000, 3000),
    ('courier', 'extra', 2000, 4500),
    ('protection', 'extra', 3000, 4500),
    ('return', 'extra', 5000, 3500)
) AS rule(service_code, budget, rate, cap)
WHERE tariff.version = 1 AND tariff.code IN ('start', 'premium', 'family', 'business');

GRANT SELECT ON tariff_services, tariff_service_economics, tariff_offer_rules TO postpremium_api;

-- +goose Down
DROP TABLE tariff_offer_rules;
DROP TABLE tariff_service_economics;
DROP TABLE tariff_services;
