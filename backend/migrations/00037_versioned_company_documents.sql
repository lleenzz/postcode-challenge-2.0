-- +goose Up
ALTER TABLE invoices ADD COLUMN subscription_id bigint UNIQUE REFERENCES subscriptions(id) ON DELETE SET NULL;
INSERT INTO invoices(company_id,subscription_id,amount_kopecks,status,created_at,paid_at)
SELECT s.company_id,s.id,s.price_minor_snapshot,'paid',min(p.starts_at),min(p.starts_at)
FROM subscriptions s JOIN tariff_budget_periods p ON p.subscription_id=s.id
WHERE s.company_id IS NOT NULL AND p.tariff_code='business' AND s.price_minor_snapshot>0
GROUP BY s.id;

-- +goose Down
DELETE FROM invoices WHERE subscription_id IS NOT NULL;
ALTER TABLE invoices DROP COLUMN subscription_id;
