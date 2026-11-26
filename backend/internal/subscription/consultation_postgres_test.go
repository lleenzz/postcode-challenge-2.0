package subscription

import (
	"testing"
	"time"
)

func TestConsultationVolumesPostgres(t *testing.T) {
	f := setup(t)
	other := setup(t)
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.FixedZone("MSK", 3*3600))
	end := start.AddDate(0, 3, 0)

	addUsage := func(customer *fixture, usedAt time.Time, quantity int) {
		t.Helper()
		_, err := f.db.Exec(t.Context(), `WITH a AS (
			INSERT INTO bonus_activations (subscription_id, bonus_id)
			SELECT s.id, b.id FROM subscriptions s CROSS JOIN bonuses b
			WHERE s.user_id=$1 AND b.code='shipping_discount' RETURNING id
		) INSERT INTO usage_history (user_id, activation_id, quantity, saved_kopecks, occurred_at)
		SELECT $1, id, $3, 0, $2 FROM a`, customer.user, usedAt, quantity)
		if err != nil {
			t.Fatal(err)
		}
	}
	f.want("POST", "/subscription", "start", f.purchase("tok_success", false), 201)
	other.want("POST", "/subscription", "start", other.purchase("tok_success", false), 201)

	addUsage(f, start.Add(-time.Second), 7)
	addUsage(f, start, 3)
	addUsage(f, start.AddDate(0, 1, 0), 5)
	addUsage(other, start.AddDate(0, 2, 0), 8)
	addUsage(f, end, 9)

	months, err := f.service.ConsultationVolumes(t.Context(), f.user, start, end)
	if err != nil || months[0]["shipping_discount"] != 3 || months[1]["shipping_discount"] != 5 || len(months[2]) != 0 {
		t.Fatalf("unexpected own volumes: %+v, %v", months, err)
	}
}
