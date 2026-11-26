package auth

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func listProfileConsents(pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		offset, err := strconv.Atoi(r.URL.Query().Get("offset"))
		if err != nil || offset < 0 || offset > 2147483647 {
			fail(w, 400, "invalid_offset", "Invalid offset")
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()
		var body json.RawMessage
		err = pool.QueryRow(ctx, `SELECT coalesce(jsonb_agg(
			jsonb_build_object('purpose',purpose,'version',version,'granted_at',granted_at,'revoked_at',revoked_at)
			ORDER BY granted_at DESC,id DESC),'[]'::jsonb)
			FROM (SELECT id,purpose,version,granted_at,revoked_at FROM consents WHERE user_id=$1
			ORDER BY granted_at DESC,id DESC LIMIT 20 OFFSET $2) page`, CustomerID(ctx), offset).Scan(&body)
		if err != nil {
			internalError(w)
			return
		}
		respond(w, 200, body)
	}
}

func exportProfileData(pool *pgxpool.Pool) http.HandlerFunc {
	var limits limiter
	return func(w http.ResponseWriter, r *http.Request) {
		user := CustomerID(r.Context())
		if !limits.allowAddress(strconv.FormatInt(user, 10), time.Now(), 3, time.Minute) {
			w.Header().Set("Retry-After", "60")
			fail(w, 429, "rate_limited", "Try again later")
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		var body json.RawMessage
		err := pool.QueryRow(ctx, `WITH audited AS (
			INSERT INTO audit_log(actor_id,action)
			SELECT id,'profile_export' FROM users WHERE id=$1 RETURNING 1
		)
		SELECT jsonb_build_object(
			'profile', jsonb_build_object('email',u.email,'display_name',u.display_name,'created_at',u.created_at),
			'consents', coalesce((SELECT jsonb_agg(jsonb_build_object('purpose',c.purpose,'version',c.version,'granted_at',c.granted_at,'revoked_at',c.revoked_at) ORDER BY c.id) FROM consents c WHERE c.user_id=u.id),'[]'::jsonb),
			'subscriptions', coalesce((SELECT jsonb_agg(jsonb_build_object('plan',p.code,'status',s.status,'created_at',s.created_at,'period_start',s.period_start,'period_end',s.current_period_end) ORDER BY s.id) FROM subscriptions s JOIN plans p ON p.id=s.plan_id WHERE s.user_id=u.id),'[]'::jsonb),
			'subscription_events', coalesce((SELECT jsonb_agg(jsonb_build_object('event',e.event_type,'occurred_at',e.occurred_at) ORDER BY e.id) FROM subscription_events e JOIN subscriptions s ON s.id=e.subscription_id WHERE s.user_id=u.id),'[]'::jsonb),
			'funnel_events', coalesce((SELECT jsonb_agg(jsonb_build_object('event',f.event_type,'plan',f.plan_code,'occurred_at',f.occurred_at) ORDER BY f.id) FROM funnel_events f WHERE f.user_id=u.id),'[]'::jsonb),
			'payments', coalesce((SELECT jsonb_agg(jsonb_build_object('amount_minor',p.amount_kopecks,'currency',p.currency,'status',p.status,'kind',p.kind,'created_at',p.created_at) ORDER BY p.id) FROM payments_mock p WHERE p.user_id=u.id),'[]'::jsonb),
			'cashback_orders', coalesce((SELECT jsonb_agg(jsonb_build_object('id',o.id,'service',o.service,'quantity',o.quantity,
				'total_minor',o.total,'spent_minor',o.spent,'earned_minor',o.earned,'paid_at',o.paid_at,
				'expires_at',o.expires_at,'refunded_at',o.refunded_at) ORDER BY o.id)
				FROM cashback_orders o WHERE o.user_id=u.id),'[]'::jsonb),
			'extra_choices', coalesce((SELECT jsonb_agg(jsonb_build_object('period_start',c.period_start,'service',c.code) ORDER BY c.period_start,c.code)
				FROM subscription_extra_choices c JOIN subscriptions s ON s.id=c.subscription_id WHERE s.user_id=u.id),'[]'::jsonb),
			'extra_usage', coalesce((SELECT jsonb_agg(jsonb_build_object('period_start',e.period_start,'service',e.code,'saved_minor',e.saved_minor,'occurred_at',e.occurred_at) ORDER BY e.occurred_at)
				FROM subscription_extra_usage e WHERE e.user_id=u.id),'[]'::jsonb),
			'demo_receipts', coalesce((SELECT jsonb_agg(jsonb_build_object('period_start',r.period_start,'reference',r.reference) ORDER BY r.period_start,r.reference)
				FROM subscription_demo_receipts r WHERE r.user_id=u.id),'[]'::jsonb),
			'family_membership', (SELECT jsonb_build_object('owner_id',f.owner_id) FROM subscription_family_members f WHERE f.member_id=u.id),
			'usage', coalesce((SELECT jsonb_agg(jsonb_build_object('bonus',b.code,'quantity',h.quantity,'saved_minor',h.saved_kopecks,'occurred_at',h.occurred_at) ORDER BY h.id) FROM usage_history h JOIN bonus_activations a ON a.id=h.activation_id JOIN subscriptions s ON s.id=a.subscription_id JOIN bonuses b ON b.id=a.bonus_id WHERE s.user_id=u.id),'[]'::jsonb)
		) FROM users u CROSS JOIN audited WHERE u.id=$1`, user).Scan(&body)
		if err != nil {
			internalError(w)
			return
		}
		w.Header().Set("Content-Disposition", "attachment; filename=profile.json")
		respond(w, 200, body)
	}
}
