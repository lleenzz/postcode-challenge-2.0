-- +goose Up
UPDATE plan_bonuses AS pb
SET discount_percent = terms.percent,
    monthly_cap_kopecks = terms.cap,
    monthly_count_limit = terms.count_limit,
    params_json = (pb.params_json - 'pending_terms') || terms.params::jsonb
FROM (VALUES
    ('standard', 'cashback_points', 1, 5000, NULL, '{}'),
    ('pro', 'cashback_points', 3, 20000, NULL, '{}'),
    ('ultra', 'cashback_points', 5, 50000, NULL, '{}'),
    ('pro', 'courier_discount', 50, 40000, 1, '{}'),
    ('ultra', 'courier_discount', 100, 300000, NULL, '{"free_calls":3,"discount_after_free_calls":30}'),
    ('ultra', 'packaging_discount', 100, 100000, 10, '{}'),
    ('pro', 'free_redirect', 100, 50000, 1, '{}'),
    ('ultra', 'free_redirect', 100, 50000, 1, '{}'),
    ('pro', 'press_discount', 10, 10000, NULL, '{}'),
    ('ultra', 'press_discount', 10, 10000, NULL, '{}'),
    ('business', 'po_box_or_fulfillment', 10, 100000, NULL, '{}')
) AS terms(plan_code, bonus_code, percent, cap, count_limit, params)
WHERE (pb.plan_code, pb.bonus_code) = (terms.plan_code, terms.bonus_code)
  AND pb.params_json ? 'pending_terms';

-- +goose Down
UPDATE plan_bonuses AS pb
SET discount_percent = terms.percent,
    monthly_cap_kopecks = NULL,
    monthly_count_limit = terms.count_limit,
    params_json = (pb.params_json - 'free_calls' - 'discount_after_free_calls')
        || jsonb_build_object('pending_terms', to_jsonb(string_to_array(terms.pending, ',')))
FROM (VALUES
    ('standard', 'cashback_points', 1, NULL, 'monthly_cap_kopecks'),
    ('pro', 'cashback_points', 3, NULL, 'monthly_cap_kopecks'),
    ('ultra', 'cashback_points', 5, NULL, 'monthly_cap_kopecks'),
    ('pro', 'courier_discount', 50, 1, 'monthly_cap_kopecks'),
    ('ultra', 'courier_discount', 100, 3, 'monthly_cap_kopecks,discount_after_free_calls'),
    ('ultra', 'packaging_discount', 100, 10, 'monthly_cap_kopecks'),
    ('pro', 'free_redirect', NULL, 1, 'monthly_cap_kopecks'),
    ('ultra', 'free_redirect', NULL, 1, 'monthly_cap_kopecks'),
    ('pro', 'press_discount', NULL, NULL, 'discount_percent,monthly_cap_kopecks'),
    ('ultra', 'press_discount', NULL, NULL, 'discount_percent,monthly_cap_kopecks'),
    ('business', 'po_box_or_fulfillment', NULL, NULL, 'fulfillment_discount,monthly_cap_kopecks')
) AS terms(plan_code, bonus_code, percent, count_limit, pending)
WHERE (pb.plan_code, pb.bonus_code) = (terms.plan_code, terms.bonus_code);
