-- +goose Up
ALTER TABLE tariff_budget_periods ADD COLUMN seats integer NOT NULL DEFAULT 1 CHECK (seats BETWEEN 1 AND 10000);
ALTER TABLE tariff_offer_rules
    ADD COLUMN first_operation integer NOT NULL DEFAULT 1 CHECK (first_operation > 0),
    ADD COLUMN max_uses integer CHECK (max_uses > 0),
    ADD COLUMN extra_seat_uses integer NOT NULL DEFAULT 0 CHECK (extra_seat_uses >= 0);

INSERT INTO tariff_versions (
    code, version, name, audience, price_kopecks, base_budget_kopecks, extra_budget_kopecks,
    included_seats, extra_seat_price_kopecks, category_limit, net_revenue_bps, reserve_bps,
    account_cost_kopecks, extra_seat_base_budget_kopecks, extra_seat_extra_budget_kopecks,
    extra_seat_account_cost_kopecks
)
SELECT code, 2, name, audience, price_kopecks, base_budget_kopecks, extra_budget_kopecks,
    included_seats, extra_seat_price_kopecks, category_limit, net_revenue_bps, 1800,
    account_cost_kopecks,
    CASE code WHEN 'family' THEN 2000 WHEN 'business' THEN 11500 END,
    CASE code WHEN 'family' THEN 5000 WHEN 'business' THEN 18500 END,
    extra_seat_account_cost_kopecks
FROM tariff_versions WHERE version = 1;

INSERT INTO tariff_layer1_rules
SELECT tariff_code, 2, fast_track_limit, minutes_per_fast_track, parcels_per_courier, source
FROM tariff_layer1_rules WHERE tariff_version = 1;

INSERT INTO tariff_offer_rules (
    tariff_code, tariff_version, code, service_code, budget, rate_bps, operation_cap_kopecks, source
)
SELECT t.code, 2, r.service, r.service, 'base',
    CASE WHEN t.audience = 'b2b' THEN r.business_rate ELSE r.personal_rate END,
    t.base_budget_kopecks + 10000 * COALESCE(t.extra_seat_base_budget_kopecks, 0),
    'Бизнес-обоснование обновлённое, категории скидок'
FROM tariff_versions t
CROSS JOIN (VALUES
    ('shipping', 500, 500), ('packaging', 3000, 1500), ('storage_extension', 5000, 5000),
    ('courier', 2000, 1500), ('protection', 3000, 3000), ('return', 5000, 2000)
) AS r(service, personal_rate, business_rate)
WHERE t.version = 2;

INSERT INTO tariff_services VALUES ('fragile', 'protection_returns', 'Платная отметка «Осторожно»');

INSERT INTO tariff_offer_rules (
    tariff_code, tariff_version, code, service_code, budget, fixed_kopecks,
    operation_cap_kopecks, first_operation, max_uses, extra_seat_uses, source
)
SELECT t.code, 2, r.code, r.service, 'extra',
    CASE WHEN t.code = 'business' THEN r.business_discount ELSE r.personal_discount END,
    CASE WHEN t.code = 'business' THEN r.business_discount ELSE r.personal_discount END,
    CASE WHEN r.service = 'shipping' THEN CASE WHEN t.code = 'business' THEN 11 ELSE 2 END ELSE 1 END,
    CASE t.code WHEN 'start' THEN r.start_uses WHEN 'premium' THEN r.premium_uses
                WHEN 'family' THEN r.family_uses ELSE r.business_uses END,
    CASE t.code WHEN 'family' THEN r.family_extra WHEN 'business' THEN r.business_extra ELSE 0 END,
    'Бизнес-обоснование обновлённое, специальные предложения'
FROM tariff_versions t
CROSS JOIN (VALUES
    ('repeat_shipping', 'shipping', 2000, 3000, 1, 4, 6, 35, 1, 5),
    ('shipment_packaging', 'packaging', 1000, 1000, 1, 3, 5, 20, 0, 0),
    ('delivery_offer', 'courier', 3000, 5000, 1, 2, 3, 15, 1, 1),
    ('fragile_offer', 'fragile', 1500, 0, 1, 2, 3, 0, 0, 0)
) AS r(code, service, personal_discount, business_discount, start_uses, premium_uses,
       family_uses, business_uses, family_extra, business_extra)
WHERE t.version = 2 AND (t.code <> 'business' OR r.business_uses > 0);

-- Economics are stored on the new offers so historical rates stay intact.
ALTER TABLE tariff_offer_rules ADD COLUMN expected_margin_kopecks bigint;
UPDATE tariff_offer_rules r
SET expected_margin_kopecks = v.margin
FROM (VALUES
    ('repeat_shipping', false, 6000), ('repeat_shipping', true, 3600),
    ('shipment_packaging', false, 3500), ('shipment_packaging', true, 2500),
    ('delivery_offer', false, 6000), ('delivery_offer', true, 6000),
    ('fragile_offer', false, 3000)
) v(code, business, margin)
WHERE r.tariff_version = 2 AND r.code = v.code AND (r.tariff_code = 'business') = v.business;

-- +goose Down
ALTER TABLE tariff_budget_periods DROP COLUMN seats;
ALTER TABLE tariff_offer_rules DROP COLUMN expected_margin_kopecks;
DELETE FROM tariff_offer_rules WHERE tariff_version = 2;
DELETE FROM tariff_services WHERE code = 'fragile';
DELETE FROM tariff_layer1_rules WHERE tariff_version = 2;
DELETE FROM tariff_versions WHERE version = 2;
ALTER TABLE tariff_offer_rules DROP COLUMN first_operation, DROP COLUMN max_uses, DROP COLUMN extra_seat_uses;
