package subscription

import (
	"fmt"
	"sync"
	"testing"
)

func provisionExtraPlan(t *testing.T, f *fixture, plan string) {
	t.Helper()
	_, err := f.db.Exec(t.Context(), `INSERT INTO subscriptions(user_id,plan_id,status,period_start,current_period_end,price_minor_snapshot)
		SELECT $1,id,'active',$2::timestamptz,$2::timestamptz+interval '30 days',price_kopecks FROM plans WHERE code=$3`,
		f.user, f.now, plan)
	if err != nil {
		t.Fatal(err)
	}
}

func TestExtraSelectionPostgres(t *testing.T) {
	f := setup(t)
	provisionExtraPlan(t, f, "standard")
	path := "/subscription/extras"
	f.want("POST", path+"/selection", "", map[string]any{"codes": []string{"courier"}}, 400)
	f.want("POST", path+"/selection", "", map[string]any{"codes": []string{"storage", "packaging"}}, 400)
	f.want("POST", path+"/selection", "", map[string]any{"codes": []string{"storage"}}, 200)
	order := map[string]any{"code": "storage"}
	for range 2 {
		got := f.want("POST", path+"/redeem", "storage-demo", order, 200)
		if got["saved_minor"] != float64(7500) {
			t.Fatalf("unexpected savings: %v", got)
		}
	}
	f.want("POST", path+"/redeem", "another", order, 409)
	f.want("POST", path+"/selection", "", map[string]any{"codes": []string{"packaging"}}, 409)
	got := f.want("GET", "/subscription/summary", "", nil, 200)
	if got["saved_minor"] != float64(7500) {
		t.Fatalf("demo benefit missing in summary: %v", got)
	}
}

func TestMeetingPostgres(t *testing.T) {
	f := setup(t)
	provisionExtraPlan(t, f, "pro")
	path := "/subscription/meeting"
	redeem := "/subscription/extras/redeem"
	order := map[string]any{"code": "meeting", "delivery_available": true}
	f.want("POST", redeem, "early", order, 409)
	for i := range 3 {
		receipt := map[string]any{"reference": fmt.Sprintf("00000000-0000-4000-8000-%012d", i)}
		for range 2 {
			if got := f.want("POST", path+"/receipts", "", receipt, 200); got["receipts"] != float64(i+1) {
				t.Fatalf("incorrect receipt count: %v", got)
			}
		}
	}
	f.want("POST", redeem, "unavailable", map[string]any{"code": "meeting"}, 409)
	for range 2 {
		if got := f.want("POST", redeem, "meeting-order", order, 200); got["saved_minor"] != float64(5000) {
			t.Fatalf("incorrect delivery discount: %v", got)
		}
	}
	f.want("POST", redeem, "second", order, 409)
	if got := f.want("GET", "/cashback", "", nil, 200); got["balance_minor"] != float64(0) {
		t.Fatalf("receipt must not earn cashback: %v", got)
	}
}

func TestFamilyPoolPostgres(t *testing.T) {
	owner, member, outsider := setup(t), setup(t), setup(t)
	provisionExtraPlan(t, owner, "ultra")
	path := "/subscription/family"
	join := map[string]any{"token": owner.want("POST", path+"/invite", "", nil, 201)["token"]}
	member.want("POST", path+"/accept", "", join, 200)
	outsider.want("POST", path+"/accept", "", join, 404)
	extras := "/subscription/extras"
	selection := map[string]any{"codes": []string{"packaging", "returns"}}
	owner.want("POST", extras+"/selection", "", selection, 200)
	member.want("POST", extras+"/selection", "", selection, 409)
	if got := member.want("GET", extras, "", nil, 200); got["shared"] != true {
		t.Fatalf("shared plan unavailable: %v", got)
	}
	order := map[string]any{"code": "packaging"}
	status := make(chan int, 2)
	var group sync.WaitGroup
	for _, actor := range []*fixture{owner, member} {
		group.Go(func() {
			status <- actor.request("POST", extras+"/redeem", "shared", actor.session, true, order).Code
		})
	}
	group.Wait()
	close(status)
	count := map[int]int{}
	for code := range status {
		count[code]++
	}
	if count[200] != 1 || count[409] != 1 {
		t.Fatalf("shared use race: %v", count)
	}
	member.want("POST", "/cashback/orders", "member-shipping", cashbackInput{Service: "shipping", Quantity: 1}, 201)
	if got := member.want("GET", "/cashback", "", nil, 200); got["balance_minor"] != float64(5000) {
		t.Fatalf("incorrect personal wallet: %v", got)
	}
	if got := owner.want("GET", "/cashback", "", nil, 200); got["balance_minor"] != float64(0) {
		t.Fatalf("family cashback must remain personal: %v", got)
	}
	outsider.want("POST", path+"/remove", "", map[string]any{"member_id": member.user}, 200)
	member.want("POST", path+"/remove", "", map[string]any{"member_id": owner.user}, 403)
	got := member.want("POST", extras+"/redeem", "remaining", map[string]any{"code": "returns"}, 200)
	if got["saved_minor"] != float64(9500) {
		t.Fatalf("family budget was exceeded: %v", got)
	}
	owner.want("POST", path+"/remove", "", map[string]any{"member_id": member.user}, 200)
	if got := member.want("GET", extras, "", nil, 200); got["shared"] != false || got["slots"] != float64(0) {
		t.Fatalf("family access not removed: %v", got)
	}
	member.want("POST", extras+"/redeem", "former-member", map[string]any{"code": "returns"}, 409)
	if got := member.want("GET", "/cashback", "", nil, 200); got["balance_minor"] != float64(5000) {
		t.Fatalf("leaving does not revoke personal cashback: %v", got)
	}
}
