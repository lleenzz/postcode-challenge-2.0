package subscription

import (
	"context"
	"database/sql"
)

func Seed(ctx context.Context, db *sql.DB) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err = tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(531047011)"); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO plan_bonuses (plan_id, bonus_id) SELECT p.id,b.id FROM plans p CROSS JOIN bonuses b WHERE p.code='premium'
		AND b.code IN ('shipping_discount','priority_service','extra_storage','partner_offer') ON CONFLICT DO NOTHING`); err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `WITH sub AS (
		INSERT INTO subscriptions(user_id,plan_id,status,period_start,current_period_end,price_minor_snapshot,mock_token)
		SELECT u.id,p.id,'active',now(),now()+interval '1 month',p.price_kopecks,'tok_success'
		FROM users u CROSS JOIN plans p WHERE u.email='customer@example.invalid' AND p.code='standard'
		AND NOT EXISTS(SELECT 1 FROM subscriptions s WHERE s.user_id=u.id)
		RETURNING id,user_id,period_start
	), activated AS (
		INSERT INTO bonus_activations(subscription_id,bonus_id,period_start,used)
		SELECT s.id,b.id,s.period_start,1 FROM sub s CROSS JOIN bonuses b WHERE b.code='priority_booking' RETURNING id,subscription_id
	), event AS (
		INSERT INTO subscription_events(subscription_id,event_type,to_status,initiator)
		SELECT id,'demo_seed','active','system' FROM sub
	)
	INSERT INTO usage_history(user_id,activation_id,quantity,saved_kopecks)
	SELECT s.user_id,a.id,1,0 FROM sub s JOIN activated a ON a.subscription_id=s.id`)
	if err != nil {
		return err
	}
	return tx.Commit()
}
