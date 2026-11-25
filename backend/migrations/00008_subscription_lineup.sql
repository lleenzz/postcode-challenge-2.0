-- +goose Up
CREATE TABLE lineup_business_backup AS
SELECT id, audience, price_kopecks, trial_days, seats_included, extra_seat_price_kopecks, is_assumption
FROM plans WHERE code = 'business' AND audience = 'b2c';

INSERT INTO plans (code, name, price_kopecks) VALUES ('premium', 'Премиум', 2900)
ON CONFLICT (code) DO NOTHING;

INSERT INTO bonuses (code, name, details, is_assumption)
VALUES ('shipping_discount', 'Скидка на отправления', '{"percent":10,"monthly_limit":3}', true)
ON CONFLICT (code) DO NOTHING;

INSERT INTO plans (code, name, audience, price_kopecks, trial_days, seats_included, extra_seat_price_kopecks, is_assumption)
VALUES ('standard', 'Стандарт', 'b2c', 2900, NULL, 1, NULL, true),
       ('pro', 'Про', 'b2c', 14900, NULL, 1, NULL, true),
       ('ultra', 'Ультра', 'b2c', 39900, NULL, 4, NULL, true),
       ('business', 'Бизнес', 'b2b', 149000, 30, 5, 25000, true)
ON CONFLICT (code) DO UPDATE
SET audience = excluded.audience,
    price_kopecks = excluded.price_kopecks,
    trial_days = excluded.trial_days,
    seats_included = excluded.seats_included,
    extra_seat_price_kopecks = excluded.extra_seat_price_kopecks,
    is_assumption = excluded.is_assumption
WHERE plans.code = 'business' AND plans.audience = 'b2c';

INSERT INTO bonuses (code, name, details, is_assumption)
VALUES ('priority_booking', 'Приоритетная запись', '{"monthly_limit":0}', true),
       ('extended_storage', 'Продлённое хранение', '{"monthly_limit":0}', true),
       ('sms_push', 'SMS и push-уведомления', '{"monthly_limit":0}', true),
       ('gosuslugi_copies', 'Копии и сканы для Госуслуг', '{"monthly_limit":0}', true),
       ('packaging_discount', 'Скидка на упаковку', '{"monthly_limit":0}', true),
       ('courier_discount', 'Льготный вызов курьера', '{"monthly_limit":0}', true),
       ('free_redirect', 'Бесплатная переадресация или возврат', '{"monthly_limit":0}', true),
       ('press_discount', 'Скидка на подписку на прессу', '{"monthly_limit":0}', true),
       ('partner_offers', 'Партнёрские предложения', '{"monthly_limit":0}', true),
       ('cashback_points', 'Возврат баллами', '{"monthly_limit":0}', true),
       ('family_access', 'Семейный доступ', '{"monthly_limit":0}', true),
       ('monthly_report', 'Ежемесячный отчёт об экономии', '{"monthly_limit":0}', true),
       ('priority_support', 'Приоритетная линия поддержки', '{"monthly_limit":0}', true),
       ('po_box_or_fulfillment', 'Абонентский ящик или микрофулфилмент', '{"monthly_limit":0}', true)
ON CONFLICT (code) DO NOTHING;

WITH rules(plan_code, bonus_code, percent, cap, count_limit, extra_days, params) AS (
    VALUES
        ('standard', 'priority_booking',    NULL, NULL, 3, NULL, '{}'),
        ('standard', 'extended_storage',    NULL, NULL, 1, 7, '{}'),
        ('standard', 'packaging_discount',   5,    3000, NULL, NULL, '{"scope":"small_packaging_and_envelopes"}'),
        ('standard', 'cashback_points',     1,    NULL, NULL, NULL, '{"pending_terms":["monthly_cap_kopecks"]}'),
        ('standard', 'partner_offers',      NULL, NULL, NULL, NULL, '{"package":"standard"}'),
        ('pro',      'priority_booking',    NULL, NULL, 10, NULL, '{}'),
        ('pro',      'extended_storage',    NULL, NULL, 3, 14, '{}'),
        ('pro',      'shipping_discount',   10,   15000, NULL, NULL, '{}'),
        ('pro',      'packaging_discount',  15,   10000, NULL, NULL, '{}'),
        ('pro',      'courier_discount',    50,   NULL, 1, NULL, '{"pending_terms":["monthly_cap_kopecks"]}'),
        ('pro',      'cashback_points',     3,    NULL, NULL, NULL, '{"pending_terms":["monthly_cap_kopecks"]}'),
        ('ultra',    'priority_booking',    NULL, NULL, 30, NULL, '{}'),
        ('ultra',    'extended_storage',    NULL, NULL, 10, 30, '{}'),
        ('ultra',    'shipping_discount',   20,   50000, NULL, NULL, '{}'),
        ('ultra',    'packaging_discount',  100,  NULL, 10, NULL, '{"pending_terms":["monthly_cap_kopecks"]}'),
        ('ultra',    'courier_discount',    100,  NULL, 3, NULL, '{"pending_terms":["monthly_cap_kopecks","discount_after_free_calls"]}'),
        ('ultra',    'cashback_points',     5,    NULL, NULL, NULL, '{"pending_terms":["monthly_cap_kopecks"]}'),
        ('ultra',    'family_access',       NULL, NULL, NULL, NULL, '{"shared_limits":true}'),
        ('ultra',    'monthly_report',      NULL, NULL, NULL, NULL, '{"export":"csv"}'),
        ('ultra',    'priority_support',    NULL, NULL, NULL, NULL, '{}'),
        ('business', 'priority_booking',    NULL, NULL, 40, NULL, '{}'),
        ('business', 'extended_storage',    NULL, NULL, 20, 30, '{}'),
        ('business', 'shipping_discount',   15,   300000, NULL, NULL, '{}'),
        ('business', 'courier_discount',    20,   150000, NULL, NULL, '{}'),
        ('business', 'packaging_discount',  20,   100000, NULL, NULL, '{}'),
        ('business', 'partner_offers',      NULL, NULL, NULL, NULL, '{"package":"business"}'),
        ('business', 'po_box_or_fulfillment', NULL, NULL, NULL, NULL, '{"choices":["po_box","fulfillment"],"po_boxes":1,"pending_terms":["fulfillment_discount","monthly_cap_kopecks"]}')
    UNION ALL
    SELECT plan_code, 'sms_push', NULL, NULL, NULL, NULL, '{}'
    FROM (VALUES ('standard'), ('pro'), ('ultra')) AS personal(plan_code)
    UNION ALL
    SELECT plan_code, 'gosuslugi_copies', NULL, NULL, 5, NULL, '{}'
    FROM (VALUES ('standard'), ('pro'), ('ultra')) AS personal(plan_code)
    UNION ALL
    SELECT plan_code, benefit.code, NULL, NULL, benefit.count_limit, NULL, benefit.params
    FROM (VALUES ('pro'), ('ultra')) AS paid(plan_code)
    CROSS JOIN (VALUES
        ('free_redirect', 1, '{"pending_terms":["monthly_cap_kopecks"]}'),
        ('press_discount', NULL, '{"pending_terms":["discount_percent","monthly_cap_kopecks"]}'),
        ('partner_offers', NULL, '{"package":"extended"}')
    ) AS benefit(code, count_limit, params)
)
INSERT INTO plan_bonuses (plan_id, bonus_id, discount_percent, monthly_cap_kopecks, monthly_count_limit, extra_days, params_json)
SELECT p.id, b.id, rules.percent, rules.cap, rules.count_limit, rules.extra_days, rules.params::jsonb
FROM rules
JOIN plans AS p ON p.code = rules.plan_code
JOIN bonuses AS b ON b.code = rules.bonus_code
ON CONFLICT (plan_id, bonus_id) DO UPDATE
SET discount_percent = excluded.discount_percent,
    monthly_cap_kopecks = excluded.monthly_cap_kopecks,
    monthly_count_limit = excluded.monthly_count_limit,
    extra_days = excluded.extra_days,
    params_json = excluded.params_json
WHERE plan_bonuses.discount_percent IS NULL
  AND plan_bonuses.monthly_cap_kopecks IS NULL
  AND plan_bonuses.monthly_count_limit IS NULL
  AND plan_bonuses.extra_days IS NULL
  AND plan_bonuses.params_json = '{}';

UPDATE subscriptions AS s
SET plan_id = standard.id
FROM plans AS premium CROSS JOIN plans AS standard
WHERE s.plan_id = premium.id AND s.user_id IS NOT NULL
  AND premium.code = 'premium' AND standard.code = 'standard';

-- Keep writes by the previous application release mapped to the new Standard offer.
-- +goose StatementBegin
CREATE FUNCTION map_legacy_subscription_plan() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF NEW.user_id IS NOT NULL AND EXISTS (
        SELECT 1 FROM plans WHERE id = NEW.plan_id AND code = 'premium'
    ) THEN
        SELECT id INTO NEW.plan_id FROM plans WHERE code = 'standard';
    END IF;
    RETURN NEW;
END;
$$;
-- +goose StatementEnd

CREATE TRIGGER map_legacy_subscription_plan
    BEFORE INSERT OR UPDATE OF plan_id ON subscriptions
    FOR EACH ROW EXECUTE FUNCTION map_legacy_subscription_plan();

ALTER TABLE plans ADD CONSTRAINT plans_id_code_key UNIQUE (id, code);
ALTER TABLE bonuses ADD CONSTRAINT bonuses_id_code_key UNIQUE (id, code);

ALTER TABLE plan_bonuses ADD COLUMN plan_code text, ADD COLUMN bonus_code text;

UPDATE plan_bonuses AS pb
SET plan_code = p.code, bonus_code = b.code
FROM plans AS p, bonuses AS b WHERE p.id = pb.plan_id AND b.id = pb.bonus_id;

ALTER TABLE plan_bonuses
    ALTER COLUMN plan_code SET NOT NULL,
    ALTER COLUMN bonus_code SET NOT NULL,
    ADD CONSTRAINT plan_bonuses_discount_requires_cap CHECK (
        discount_percent IS NULL OR monthly_cap_kopecks IS NOT NULL OR params_json ? 'pending_terms'
    ),
    ADD CONSTRAINT plan_bonuses_plan_code_fkey FOREIGN KEY (plan_id, plan_code)
        REFERENCES plans (id, code) ON UPDATE CASCADE,
    ADD CONSTRAINT plan_bonuses_bonus_code_fkey FOREIGN KEY (bonus_id, bonus_code)
        REFERENCES bonuses (id, code) ON UPDATE CASCADE;

-- +goose StatementBegin
CREATE FUNCTION set_plan_bonus_codes() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    SELECT code INTO NEW.plan_code FROM plans WHERE id = NEW.plan_id;
    SELECT code INTO NEW.bonus_code FROM bonuses WHERE id = NEW.bonus_id;
    RETURN NEW;
END;
$$;
-- +goose StatementEnd

CREATE TRIGGER plan_bonus_codes
    BEFORE INSERT OR UPDATE OF plan_id, bonus_id ON plan_bonuses
    FOR EACH ROW EXECUTE FUNCTION set_plan_bonus_codes();

ALTER TABLE payments_mock
    ADD COLUMN kind text NOT NULL DEFAULT 'charge' CHECK (kind IN ('charge', 'credit'));

ALTER TABLE usage_history
    ADD COLUMN subtotal_kopecks bigint NOT NULL DEFAULT 0 CHECK (subtotal_kopecks >= 0);

-- +goose Down
DROP TRIGGER map_legacy_subscription_plan ON subscriptions;
DROP FUNCTION map_legacy_subscription_plan();
ALTER TABLE plan_bonuses DROP CONSTRAINT plan_bonuses_discount_requires_cap;
DROP TRIGGER plan_bonus_codes ON plan_bonuses;
DROP FUNCTION set_plan_bonus_codes();
ALTER TABLE plan_bonuses DROP COLUMN plan_code, DROP COLUMN bonus_code;
ALTER TABLE plans DROP CONSTRAINT plans_id_code_key;
ALTER TABLE bonuses DROP CONSTRAINT bonuses_id_code_key;

ALTER TABLE usage_history DROP COLUMN subtotal_kopecks;
ALTER TABLE payments_mock DROP COLUMN kind;

UPDATE plans AS p
SET audience = b.audience, price_kopecks = b.price_kopecks, trial_days = b.trial_days,
    seats_included = b.seats_included, extra_seat_price_kopecks = b.extra_seat_price_kopecks,
    is_assumption = b.is_assumption
FROM lineup_business_backup AS b WHERE p.id = b.id;
DROP TABLE lineup_business_backup;

UPDATE subscriptions AS s
SET plan_id = premium.id
FROM plans AS premium CROSS JOIN plans AS standard
WHERE s.plan_id = standard.id AND s.user_id IS NOT NULL
  AND premium.code = 'premium' AND standard.code = 'standard';

-- Keep catalogue rows that can be referenced by subscription and usage history.
