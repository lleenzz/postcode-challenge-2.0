package subscription

import (
	"fmt"
	"net/http"
	"sync"
	"testing"
	"time"
)

func TestCashbackExpiry(t *testing.T) {
	for _, example := range []struct{ start, want string }{
		{"2028-02-29T12:34:56Z", "2028-08-29T12:34:56Z"},
		{"2027-08-31T12:34:56Z", "2028-02-29T12:34:56Z"},
		{"2028-08-31T12:34:56Z", "2029-02-28T12:34:56Z"},
	} {
		start, _ := time.Parse(time.RFC3339, example.start)
		if got := cashbackExpiry(start).Format(time.RFC3339); got != example.want {
			t.Errorf("expiry for %s = %s, want %s", example.start, got, example.want)
		}
	}
}

func TestCashbackPostgres(t *testing.T) {
	f := setup(t)
	_, err := f.db.Exec(t.Context(), `INSERT INTO subscriptions(user_id,plan_id,status,period_start,current_period_end)
		SELECT $1,id,'active',$2::timestamptz,$2::timestamptz+interval '30 days' FROM plans WHERE code='pro'`, f.user, f.now)
	if err != nil {
		t.Fatal(err)
	}
	ship := cashbackInput{Service: "shipping", Quantity: 1}
	first := f.want("POST", "/cashback/orders", "shipping", ship, 201)
	if first["earned_minor"] != float64(3000) {
		t.Fatalf("shipping receipt: %v", first)
	}
	pack := cashbackInput{Service: "packaging", Quantity: 1, Spend: 3000}
	second := f.want("POST", "/cashback/orders", "package", pack, 201)
	replay := f.want("POST", "/cashback/orders", "package", pack, 201)
	if second["earned_minor"] != float64(210) || second["paid_minor"] != float64(7000) || second["id"] != replay["id"] {
		t.Fatalf("packaging receipt or replay: %v %v", second, replay)
	}
	facts, err := f.service.Consultation(t.Context(), f.user)
	if err != nil || facts.Points != 210 || facts.PointsExpiry == nil || !facts.PointsExpiry.Equal(cashbackExpiry(f.now)) {
		t.Fatalf("consultation points and expiry: %+v, %v", facts, err)
	}
	path := fmt.Sprintf("/cashback/orders/%.0f/refund", second["id"])
	outsider := setup(t)
	if response := outsider.request("POST", path, "foreign", outsider.session, true, nil); response.Code != http.StatusNotFound {
		t.Fatalf("foreign order: %d %s", response.Code, response.Body)
	}
	f.want("POST", path, "refund", nil, 200)
	f.want("POST", path, "refund", nil, 200)
	if balance := f.want("GET", "/cashback", "", nil, 200)["balance_minor"]; balance != float64(3000) {
		t.Fatalf("restored balance: %v", balance)
	}
	f.now = cashbackExpiry(f.now)
	if balance := f.want("GET", "/cashback", "", nil, 200)["balance_minor"]; balance != float64(0) {
		t.Fatalf("expired balance: %v", balance)
	}
}

func TestCashbackConcurrentLimitPostgres(t *testing.T) {
	f := setup(t)
	_, err := f.db.Exec(t.Context(), `INSERT INTO subscriptions(user_id,plan_id,status,period_start,current_period_end)
		SELECT $1,id,'active',$2::timestamptz,$2::timestamptz+interval '30 days' FROM plans WHERE code='standard'`, f.user, f.now)
	if err != nil {
		t.Fatal(err)
	}
	order := cashbackInput{Service: "shipping", Quantity: 5}
	f.want("POST", "/cashback/orders", "initial", order, 201)
	if r := f.want("POST", "/cashback/orders", "cap", order, 201); r["earned_minor"] != float64(0) {
		t.Fatalf("monthly cap exceeded: %v", r)
	}
	_, err = f.db.Exec(t.Context(), `UPDATE subscriptions SET status='expired' WHERE user_id=$1`, f.user)
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	results := make(chan int, 2)
	for i := range 2 {
		wg.Go(func() {
			order := cashbackInput{Service: "shipping", Quantity: 1, Spend: 5000}
			response := f.request("POST", "/cashback/orders", fmt.Sprintf("parallel-%d", i), f.session, true, order)
			results <- response.Code
		})
	}
	wg.Wait()
	close(results)
	count := map[int]int{}
	for code := range results {
		count[code]++
	}
	if count[201] != 1 || count[409] != 1 {
		t.Fatalf("parallel orders: %v", count)
	}
}

func TestCashbackOrderTariffBudgetPostgres(t *testing.T) {
	f := setup(t)
	ctx := t.Context()
	var period int64
	err := f.db.QueryRow(ctx, `
WITH sub AS (
    INSERT INTO subscriptions (user_id, plan_id, status, period_start, current_period_end)
    SELECT $1, id, 'active', $2::timestamptz, $2::timestamptz + interval '1 day' FROM plans WHERE code = 'pro'
    RETURNING id
)
INSERT INTO tariff_budget_periods (subscription_id, tariff_code, tariff_version, starts_at, ends_at,
    base_limit_kopecks, extra_limit_kopecks, selected_categories)
SELECT id, 'start', 1, $2, $2::timestamptz + interval '1 day', 1500, 4500, ARRAY['shipping_packaging']
FROM sub RETURNING id`, f.user, f.now).Scan(&period)
	if err != nil {
		t.Fatal(err)
	}
	assertUsed := func(want int64) {
		t.Helper()
		var used int64
		err := f.db.QueryRow(ctx, "SELECT base_used_kopecks FROM tariff_budget_periods WHERE id = $1", period).Scan(&used)
		if err != nil || used != want {
			t.Fatalf("budget used = %d, want %d, %v", used, want, err)
		}
	}
	order := cashbackInput{Service: "shipping", Quantity: 2}
	quote := f.want("POST", "/cashback/quote", "", order, 200)
	if quote["premium_discount_kopecks"] != float64(1500) || quote["paid_minor"] != float64(198500) {
		t.Fatalf("quote = %v", quote)
	}
	assertUsed(0)
	unavailable := order
	unavailable.Spend = 1
	f.want("POST", "/cashback/orders", "unavailable", unavailable, 409)
	assertUsed(0)
	receipt := f.want("POST", "/cashback/orders", "order", order, 201)
	replay := f.want("POST", "/cashback/orders", "order", order, 201)
	if receipt["id"] != replay["id"] || replay["premium_discount_kopecks"] != quote["premium_discount_kopecks"] ||
		receipt["earned_minor"] != float64(5955) {
		t.Fatalf("receipt = %v, replay = %v", receipt, replay)
	}
	assertUsed(1500)
	path := fmt.Sprintf("/cashback/orders/%.0f/refund", receipt["id"])
	f.want("POST", path, "refund-budget", nil, 200)
	f.want("POST", path, "refund-budget", nil, 200)
	assertUsed(0)
	if balance := f.want("GET", "/cashback", "", nil, 200)["balance_minor"]; balance != float64(0) {
		t.Fatalf("balance after refund = %v", balance)
	}
}
