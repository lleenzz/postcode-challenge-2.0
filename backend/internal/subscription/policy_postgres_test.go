package subscription

import (
	"net/http"
	"strconv"
	"sync"
	"testing"
	"time"
)

func TestLimitsPostgres(t *testing.T) {
	f := setup(t)
	f.want("POST", "/subscription", "start", f.purchase("tok_success", false), 201)
	path := "/bonuses/" + strconv.FormatInt(f.bonusID, 10)
	f.want("POST", path+"/activate", "", nil, 200)
	var wg sync.WaitGroup
	statuses := make(chan int, 8)
	for i := range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			w := f.request("POST", path+"/use", strconv.Itoa(i), f.session, true, map[string]int{"quantity": 1})
			statuses <- w.Code
		}()
	}
	wg.Wait()
	close(statuses)
	success := 0
	for code := range statuses {
		switch code {
		case http.StatusOK:
			success++
		case http.StatusConflict:
		default:
			t.Fatalf("unexpected usage response %d", code)
		}
	}
	if success != 3 {
		t.Fatalf("three uses allowed, got %d", success)
	}
	f.want("POST", "/subscription/pause", "", map[string]int{"days": 1}, 200)
	f.now = f.now.AddDate(0, 0, 1)
	f.tick()
	if got := f.want("GET", "/subscription", "", nil, 200)["status"]; got != "active" {
		t.Fatal(got)
	}
}

func TestPriceSnapshotPostgres(t *testing.T) {
	f := setup(t)
	f.want("POST", "/subscription", "start", f.purchase("tok_success", false), 201)
	// A private test plan isolates the renewal-price change from the seeded catalogue.
	var plan int64
	err := f.db.QueryRow(t.Context(), `INSERT INTO plans(code,name,price_kopecks)
		VALUES($1,'integration price', $2) RETURNING id`, "price-"+strconv.FormatInt(f.user, 10), f.price+100).Scan(&plan)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		_, err := f.db.Exec(t.Context(), `UPDATE subscriptions SET plan_id=(SELECT id FROM plans WHERE code='standard') WHERE user_id=$1`, f.user)
		if err != nil {
			t.Error(err)
		}
		_, err = f.db.Exec(t.Context(), "DELETE FROM plans WHERE id=$1", plan)
		if err != nil {
			t.Error(err)
		}
	}()
	if _, err = f.db.Exec(t.Context(), "UPDATE subscriptions SET plan_id=$2 WHERE user_id=$1", f.user, plan); err != nil {
		t.Fatal(err)
	}
	f.now = monthEnd(f.now)
	f.tick()
	history := f.want("GET", "/subscription/payments", "", nil, 200)["items"].([]any)
	if len(history) != 2 {
		t.Fatal(history)
	}
	for i, want := range []int64{f.price + 100, f.price} {
		if got := history[i].(map[string]any)["price_minor_snapshot"]; got != float64(want) {
			t.Fatal(history)
		}
	}
}

func TestAccessPostgres(t *testing.T) {
	f := setup(t)
	ctx := t.Context()
	var schemaWrite, ddl, erase bool
	if err := f.service.Pool.QueryRow(ctx, `SELECT has_schema_privilege(current_user,'public','CREATE'),
		pg_has_role(current_user,(SELECT relowner FROM pg_class WHERE oid='subscriptions'::regclass),'USAGE'),
		has_table_privilege(current_user,'usage_history','DELETE')`).Scan(&schemaWrite, &ddl, &erase); err != nil {
		t.Fatal(err)
	}
	if schemaWrite || ddl || erase {
		t.Fatal("runtime role can change schema or delete history")
	}
	if _, err := f.db.Exec(ctx, "UPDATE users SET role='platform_admin' WHERE id=$1", f.user); err != nil {
		t.Fatal(err)
	}
	f.want("GET", "/plans", "", nil, 403)
	if _, err := f.db.Exec(ctx, "UPDATE users SET role='customer' WHERE id=$1", f.user); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(10 * time.Second)
	for i := 0; i < 120; i++ {
		if time.Now().After(deadline) {
			t.Fatal("rate limit test timed out")
		}
		f.want("GET", "/plans", "", nil, 200)
	}
	f.want("GET", "/plans", "", nil, 429)
}
