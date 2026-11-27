package subscription

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"postcode-challenge/backend/internal/auth"
	"postcode-challenge/backend/internal/economy"
)

func versionedFixtureConsent(t *testing.T, f *fixture) {
	t.Helper()
	_, err := f.db.Exec(t.Context(), `INSERT INTO consents(user_id,purpose,version) VALUES ($1,'registration_personal_data',$2)`,
		f.user, auth.RegistrationConsentVersion)
	if err != nil {
		t.Fatal(err)
	}
}

func TestVersionedFamilyCheckoutPostgres(t *testing.T) {
	f := setup(t)
	input := versionedPurchase{Plan: "family", Version: 1, Seats: 7, Categories: []string{"shipping_packaging"},
		Token: "tok_success", Accepted: true, Terms: VersionedTerms, Price: 24700}
	const path = "/subscriptions/checkout"
	response := f.request("POST", path, "without-csrf", f.session, false, input)
	if response.Code != http.StatusForbidden {
		t.Fatalf("missing CSRF returned %d", response.Code)
	}
	f.want("POST", path, "missing-consent", input, 400)
	versionedFixtureConsent(t, f)
	bad := input
	bad.Price = 16900
	f.want("POST", path, "wrong-price", bad, 400)
	denied := input
	denied.Token = "tok_fail_card_declined"
	f.want("POST", path, "declined", denied, 402)

	out := f.want("POST", path, "family", input, 201)
	replay := f.want("POST", path, "family", input, 201)
	if out["id"] != replay["id"] || out["plan_code"] != "family" || out["price_minor_snapshot"] != float64(24700) {
		t.Fatalf("unexpected receipts = %v %v", out, replay)
	}
	charge := f.want("POST", "/cashback/orders", "shipping", cashbackInput{Service: "shipping", Quantity: 1}, 201)
	if charge["premium_discount_kopecks"] != float64(1500) {
		t.Fatalf("budget was not applied: %v", charge)
	}
	f.now = f.now.Add(economy.PaidPeriodDuration)
	if err := f.service.ProcessDue(t.Context()); err != nil {
		t.Fatal(err)
	}
	rows, err := f.db.Query(t.Context(), `
SELECT starts_at,ends_at,base_limit_kopecks,extra_limit_kopecks,base_used_kopecks,selected_categories
FROM tariff_budget_periods WHERE subscription_id=(SELECT max(id) FROM subscriptions WHERE user_id=$1)
ORDER BY starts_at`, f.user)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for _, used := range []int64{1500, 0} {
		var start, end time.Time
		var base, extra, actualUsed int64
		var categories []string
		if !rows.Next() {
			t.Fatalf("missing expected budget period: %v", rows.Err())
		}
		if err := rows.Scan(&start, &end, &base, &extra, &actualUsed, &categories); err != nil {
			t.Fatal(err)
		}
		if end.Sub(start) != economy.PaidPeriodDuration || base != 13300 || extra != 35700 ||
			actualUsed != used || len(categories) != 1 || categories[0] != "shipping_packaging" {
			t.Fatalf("period %v %v %d %d %d %v", start, end, base, extra, actualUsed, categories)
		}
	}
	if rows.Next() || rows.Err() != nil {
		t.Fatalf("unexpected additional row or error: %v", rows.Err())
	}
}

func TestVersionedBusinessCheckoutPostgres(t *testing.T) {
	f := setup(t)
	versionedFixtureConsent(t, f)
	var company int64
	if err := f.db.QueryRow(t.Context(), "INSERT INTO companies(name) VALUES('Fixture business checkout') RETURNING id").Scan(&company); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if _, err := f.db.Exec(t.Context(), "DELETE FROM companies WHERE id=$1", company); err != nil {
			t.Error(err)
		}
	}()
	input := versionedPurchase{Company: company, Plan: "business", Version: 1, Seats: 7, Categories: []string{"courier_delivery"},
		Token: "tok_success", Accepted: true, Terms: VersionedTerms, Price: 165000}
	const path = "/subscriptions/checkout"
	f.want("POST", path, "outside", input, 404)
	statusPath := fmt.Sprintf("/subscriptions/company/%d", company)
	f.want("GET", statusPath, "", nil, 404)
	if _, err := f.db.Exec(t.Context(), "INSERT INTO company_members(company_id,user_id,role) VALUES($1,$2,'company_admin')", company, f.user); err != nil {
		t.Fatal(err)
	}
	var invoiceID int64
	if err := f.db.QueryRow(t.Context(), `INSERT INTO invoices(company_id,amount_kopecks,status,billing_month)
VALUES ($1,149000,'paid',date_trunc('month',$2::timestamptz AT TIME ZONE 'Europe/Moscow')::date) RETURNING id`,
		company, f.now).Scan(&invoiceID); err != nil {
		t.Fatal(err)
	}
	f.want("POST", path, "legacy-paid", input, 409)
	if _, err := f.db.Exec(t.Context(), "DELETE FROM invoices WHERE id=$1 AND company_id=$2", invoiceID, company); err != nil {
		t.Fatal(err)
	}
	out := f.want("POST", path, "business", input, 201)
	if out["price_minor_snapshot"] != float64(165000) || out["auto_renew"] != false {
		t.Fatal(fmt.Sprint(out))
	}
	status := f.want("GET", statusPath, "", nil, 200)
	if status["seats"] != float64(7) || status["tariff_name"] != "Бизнес" {
		t.Fatalf("unexpected company tariff: %v", status)
	}
	var base, extra int64
	err := f.db.QueryRow(t.Context(), `SELECT p.base_limit_kopecks,p.extra_limit_kopecks FROM tariff_budget_periods p
JOIN subscriptions s ON s.id=p.subscription_id WHERE s.company_id=$1`, company).Scan(&base, &extra)
	if err != nil || base != 96000 || extra != 246400 {
		t.Fatalf("company budgets = %d %d %v", base, extra, err)
	}
}

func TestVersionedPendingCheckoutPostgres(t *testing.T) {
	f := setup(t)
	versionedFixtureConsent(t, f)
	input := versionedPurchase{Plan: "start", Version: 1, Seats: 1, Categories: []string{"shipping_packaging"},
		Token: "tok_pending", Accepted: true, Terms: VersionedTerms, Price: 2900}
	out := f.want("POST", "/subscriptions/checkout", "pending-start", input, 202)
	assertPeriods := func(want int) {
		t.Helper()
		var count int
		err := f.db.QueryRow(t.Context(), "SELECT count(*) FROM tariff_budget_periods WHERE subscription_id=$1",
			int64(out["id"].(float64))).Scan(&count)
		if err != nil || count != want {
			t.Fatalf("periods = %d, want %d: %v", count, want, err)
		}
	}
	assertPeriods(0)
	f.now = f.now.Add(time.Minute)
	if err := f.service.ProcessDue(t.Context()); err != nil {
		t.Fatal(err)
	}
	assertPeriods(1)
	if got := f.want("GET", "/subscription", "", nil, 200); got["status"] != "active" || got["plan_code"] != "start" {
		t.Fatalf("pending status after payment = %v", got)
	}
}
