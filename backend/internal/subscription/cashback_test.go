package subscription

import (
	"fmt"
	"net/http"
	"sync"
	"testing"
	"time"
)

func TestCashbackExpiry(t *testing.T) {
	start := time.Date(2028, 2, 29, 12, 34, 56, 0, time.UTC)
	want := time.Date(2029, 2, 28, 12, 34, 56, 0, time.UTC)
	if got := cashbackExpiry(start); !got.Equal(want) {
		t.Fatalf("expiry = %s, want %s", got, want)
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
