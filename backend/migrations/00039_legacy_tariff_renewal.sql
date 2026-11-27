-- +goose Up
-- The previous API renews personal subscriptions at plans.price_kopecks
-- with subscriptions.mock_token. Give each paid amount its own disabled plan.
-- +goose StatementBegin
CREATE FUNCTION tariff_legacy_renewal_projection() RETURNS trigger
LANGUAGE plpgsql SECURITY DEFINER SET search_path = pg_catalog, public, pg_temp
AS $$
DECLARE
    snapshot bigint;
    legacy_code text;
BEGIN
    SELECT price_minor_snapshot INTO snapshot
    FROM subscriptions
    WHERE id=NEW.subscription_id AND user_id IS NOT NULL;
    IF snapshot IS NULL OR snapshot <= 0 THEN
        RETURN NEW;
    END IF;
    legacy_code := 'tariff-versioned-renewal-' || snapshot;
    INSERT INTO plans(code,name,price_kopecks,enabled)
    VALUES(legacy_code,'Версионированный тариф',snapshot,false)
    ON CONFLICT (code) DO NOTHING;
    UPDATE subscriptions SET mock_token=NEW.mock_token,
        plan_id=(SELECT id FROM plans WHERE code=legacy_code)
    WHERE id=NEW.subscription_id;
    RETURN NEW;
END;
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION tariff_legacy_renewal_projection() FROM PUBLIC;
CREATE TRIGGER tariff_legacy_renewal_options
AFTER INSERT ON versioned_subscription_options
FOR EACH ROW EXECUTE FUNCTION tariff_legacy_renewal_projection();

INSERT INTO plans(code,name,price_kopecks,enabled)
SELECT DISTINCT 'tariff-versioned-renewal-' || s.price_minor_snapshot,
       'Версионированный тариф',s.price_minor_snapshot,false
FROM subscriptions s JOIN versioned_subscription_options v ON v.subscription_id=s.id
WHERE s.user_id IS NOT NULL AND s.price_minor_snapshot>0
ON CONFLICT (code) DO NOTHING;

UPDATE subscriptions s SET plan_id=p.id,mock_token=v.mock_token
FROM versioned_subscription_options v, plans p
WHERE s.id=v.subscription_id AND s.user_id IS NOT NULL
  AND p.code='tariff-versioned-renewal-' || s.price_minor_snapshot;

-- +goose Down
DROP TRIGGER tariff_legacy_renewal_options ON versioned_subscription_options;
DROP FUNCTION tariff_legacy_renewal_projection();
UPDATE subscriptions s SET plan_id=original.id
FROM plans fallback, plans original
WHERE s.plan_id=fallback.id AND fallback.code LIKE 'tariff-versioned-renewal-%'
  AND original.code='tariff-versioned';
DELETE FROM plans WHERE code LIKE 'tariff-versioned-renewal-%';
