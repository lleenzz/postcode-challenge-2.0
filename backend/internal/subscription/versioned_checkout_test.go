package subscription

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"postcode-challenge/backend/internal/auth"
	"postcode-challenge/backend/internal/corp"
	"postcode-challenge/backend/internal/economy"
	"postcode-challenge/backend/internal/payment"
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
	input := versionedPurchase{Plan: "family", Version: 2, Seats: 7, Categories: []string{"shipping_packaging"},
		Token: "tok_success", Accepted: true, Terms: VersionedTerms, PersonalDataConsent: true, ConsentVersion: CheckoutConsentVersion, Price: 24700}
	const path = "/subscriptions/checkout"
	response := f.request("POST", path, "without-csrf", f.session, false, input)
	if response.Code != http.StatusForbidden {
		t.Fatalf("missing CSRF returned %d", response.Code)
	}
	versionedFixtureConsent(t, f)
	missing := input
	missing.PersonalDataConsent = false
	f.want("POST", path, "missing-consent", missing, 400)
	stale := input
	stale.ConsentVersion = auth.RegistrationConsentVersion
	f.want("POST", path, "stale-consent", stale, 400)
	bad := input
	bad.Price = 16900
	f.want("POST", path, "wrong-price", bad, 400)
	for _, category := range []string{"press_documents_goods", "cashback"} {
		unavailable := input
		unavailable.Categories = []string{category}
		f.want("POST", path, "unavailable-"+category, unavailable, 400)
	}
	denied := input
	denied.Token = "tok_fail_card_declined"
	f.want("POST", path, "declined", denied, 402)

	out := f.want("POST", path, "family", input, 201)
	replay := f.want("POST", path, "family", input, 201)
	if out["id"] != replay["id"] || out["plan_code"] != "family" || out["price_minor_snapshot"] != float64(24700) {
		t.Fatalf("unexpected receipts = %v %v", out, replay)
	}
	var legacyPrice int64
	var legacyToken string
	if err := f.db.QueryRow(t.Context(), `SELECT p.price_kopecks,s.mock_token FROM plans p JOIN subscriptions s ON s.plan_id=p.id
		WHERE s.id=$1 AND s.user_id=$2`, int64(out["id"].(float64)), f.user).Scan(&legacyPrice, &legacyToken); err != nil {
		t.Fatal(err)
	}
	if legacyPrice != input.Price || !payment.ValidToken(legacyToken) || legacyToken != input.Token {
		t.Fatalf("previous worker would receive wrong price or invalid token")
	}
	var consents int
	if err := f.db.QueryRow(t.Context(), `SELECT count(*) FROM consents WHERE user_id=$1 AND
		purpose='subscription_checkout_personal_data' AND version=$2 AND revoked_at IS NULL`,
		f.user, CheckoutConsentVersion).Scan(&consents); err != nil || consents != 1 {
		t.Fatalf("checkout consent: count=%d error=%v", consents, err)
	}
	charge := f.want("POST", "/cashback/orders", "shipping", cashbackInput{Service: "shipping", Quantity: 1}, 201)
	if charge["premium_discount_kopecks"] != float64(5000) {
		t.Fatalf("budget was not applied: %v", charge)
	}
	summary := f.want("GET", "/subscription/summary", "", nil, 200)
	if summary["base_budget_remaining_minor"] != float64(8500) || summary["extra_budget_remaining_minor"] != float64(35500) {
		t.Fatalf("incorrect remaining budgets: %v", summary)
	}
	selection := f.want("POST", "/subscription/categories", "", map[string][]string{"categories": {"courier_delivery"}}, 200)
	if current := selection["current"].([]any); len(current) != 1 || current[0] != "shipping_packaging" {
		t.Fatalf("current categories changed before renewal: %v", selection)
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
	for i, used := range []int64{5000, 0} {
		var start, end time.Time
		var base, extra, actualUsed int64
		var categories []string
		if !rows.Next() {
			t.Fatalf("missing expected budget period: %v", rows.Err())
		}
		if err := rows.Scan(&start, &end, &base, &extra, &actualUsed, &categories); err != nil {
			t.Fatal(err)
		}
		if end.Sub(start) != economy.PaidPeriodDuration || base != 13500 || extra != 35500 ||
			actualUsed != used || len(categories) != 1 || categories[0] != []string{"shipping_packaging", "courier_delivery"}[i] {
			t.Fatalf("period %v %v %d %d %d %v", start, end, base, extra, actualUsed, categories)
		}
	}
	if rows.Next() || rows.Err() != nil {
		t.Fatalf("unexpected additional row or error: %v", rows.Err())
	}
}

func TestSharedVersionedFamilyBudgetPostgres(t *testing.T) {
	owner, member, outsider := setup(t), setup(t), setup(t)
	versionedFixtureConsent(t, owner)
	input := versionedPurchase{Plan: "family", Version: 2, Seats: 5, Categories: []string{"shipping_packaging"},
		Token: "tok_success", Accepted: true, Terms: VersionedTerms, PersonalDataConsent: true, ConsentVersion: CheckoutConsentVersion, Price: 16900}
	owner.want("POST", "/subscriptions/checkout", "family", input, 201)
	const family = "/subscription/family"
	invite := owner.want("POST", family+"/invite", "", nil, 201)
	member.want("POST", family+"/accept", "", map[string]any{"token": invite["token"]}, 200)
	order := cashbackInput{Service: "shipping", Quantity: 1}
	for i, actor := range []*fixture{owner, member} {
		if got := actor.want("POST", "/cashback/orders", "same-key", order, 201); got["premium_discount_kopecks"] != float64([]int{5000, 4500}[i]) {
			t.Fatalf("missing family budget discount: %v", got)
		}
	}
	summary := member.want("GET", "/subscription/summary", "", nil, 200)
	if summary["family_saved_minor"] != float64(4500) || summary["base_budget_remaining_minor"] != float64(0) ||
		summary["shared_budget"] != true {
		t.Fatalf("incorrect family budget summary: %v", summary)
	}
	if got := outsider.want("POST", "/cashback/orders", "same-key", order, 201); got["premium_discount_kopecks"] != float64(0) {
		t.Fatalf("outsider used the family budget: %v", got)
	}
	got := member.want("POST", "/cashback/orders", "same-key", order, 201)
	member.want("POST", family+"/leave", "", nil, 200)
	member.want("POST", fmt.Sprintf("/cashback/orders/%.0f/refund", got["id"]), "family-refund", nil, 200)
	var used int64
	if err := owner.db.QueryRow(t.Context(), `SELECT p.base_used_kopecks FROM tariff_budget_periods p
		JOIN subscriptions s ON s.id=p.subscription_id WHERE s.user_id=$1`, owner.user).Scan(&used); err != nil || used != 5000 {
		t.Fatalf("shared budget after member refund: %d, %v", used, err)
	}
	for range 4 {
		other := setup(t)
		token := owner.want("POST", family+"/invite", "", nil, 201)["token"]
		other.want("POST", family+"/accept", "", map[string]any{"token": token}, 200)
	}
	owner.want("POST", family+"/invite", "", nil, 409)
}

func TestUnusedTariffBudgetPostgres(t *testing.T) {
	f := setup(t)
	versionedFixtureConsent(t, f)
	input := versionedPurchase{Plan: "family", Version: 2, Seats: 5, Categories: []string{"shipping_packaging"},
		Token: "tok_success", Accepted: true, Terms: VersionedTerms, PersonalDataConsent: true, ConsentVersion: CheckoutConsentVersion, Price: 16900}
	f.want("POST", "/subscriptions/checkout", "family", input, 201)
	const summary = "/subscription/summary"
	f.now = f.now.Add(24*24*time.Hour - time.Second)
	if got := f.want("GET", summary, "", nil, 200); got["auto_pause_eligible"] != false {
		t.Fatalf("premature auto-pause eligibility: %v", got)
	}
	f.now = f.now.Add(time.Second)
	if got := f.want("GET", summary, "", nil, 200); got["auto_pause_eligible"] != true {
		t.Fatalf("day 25 should be eligible: %v", got)
	}
	const exchange = "/subscription/budget/exchange"
	if got := f.want("POST", exchange, "", nil, 200); got["amount_minor"] != float64(15000) {
		t.Fatalf("unexpected storage voucher: %v", got)
	}
	f.want("POST", exchange, "", nil, 409)
	if got := f.want("GET", summary, "", nil, 200); got["auto_pause_eligible"] != false ||
		got["base_budget_remaining_minor"] != float64(0) || got["extra_budget_remaining_minor"] != float64(0) {
		t.Fatalf("budget remains available after exchange: %v", got)
	}
	storage := cashbackInput{Service: "storage", Quantity: 1}
	if got := f.want("POST", "/cashback/orders", "storage-voucher", storage, 201); got["paid_minor"] != float64(0) {
		t.Fatalf("voucher not spent on storage: %v", got)
	}
	if got := f.want("POST", "/cashback/orders", "storage-full-price", storage, 201); got["paid_minor"] != float64(15000) {
		t.Fatalf("voucher was reusable: %v", got)
	}
}

func TestSixthCompanySeatPostgres(t *testing.T) {
	admin := setup(t)
	var company int64
	err := admin.db.QueryRow(t.Context(), "INSERT INTO companies(name) VALUES('Fixture seats') RETURNING id").Scan(&company)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if _, err := admin.db.Exec(t.Context(), "DELETE FROM companies WHERE id=$1", company); err != nil {
			t.Error(err)
		}
	}()
	router := chi.NewRouter()
	Routes(router, admin.service)
	router.Mount("/business", corp.Routes(admin.service.Pool))
	admin.router = router
	if _, err := admin.db.Exec(t.Context(), "INSERT INTO company_members(company_id,user_id,role) VALUES($1,$2,'company_admin')", company, admin.user); err != nil {
		t.Fatal(err)
	}
	for _, role := range []string{"company_user", "company_user", "company_user", "company_user", "company_accountant"} {
		person := setup(t)
		if _, err := admin.db.Exec(t.Context(), "INSERT INTO company_members(company_id,user_id,role) VALUES($1,$2,$3)", company, person.user, role); err != nil {
			t.Fatal(err)
		}
	}
	seats := func(want int) {
		list := admin.request("GET", "/business/companies", "", admin.session, true, nil)
		var companies []corp.Company
		if err := json.Unmarshal(list.Body.Bytes(), &companies); list.Code != 200 || err != nil ||
			len(companies) != 1 || companies[0].RequiredSeats != want {
			t.Fatalf("expected %d billable seats: %d %s", want, list.Code, list.Body)
		}
	}
	seats(5)
	input := versionedPurchase{Company: company, Plan: "business", Version: 2, Seats: 5, Categories: []string{"courier_delivery"},
		Token: "tok_success", Accepted: true, Terms: VersionedTerms, PersonalDataConsent: true, ConsentVersion: CheckoutConsentVersion, Price: 125000}
	const checkout = "/subscriptions/checkout"
	five := admin.want("POST", checkout, "paid-five", input, 201)
	sixth := setup(t)
	sixth.router = router
	var email string
	if err := admin.db.QueryRow(t.Context(), "SELECT email FROM users WHERE id=$1", sixth.user).Scan(&email); err != nil {
		t.Fatal(err)
	}
	invites := fmt.Sprintf("/business/companies/%d/invites", company)
	invite := admin.want("POST", invites, "", map[string]string{"email": email, "role": "company_user"}, 201)
	if res := sixth.request("POST", invites+"/accept", "", sixth.session, true, map[string]any{"token": invite["token"]}); res.Code != 204 {
		t.Fatalf("failed to add sixth employee: %d %s", res.Code, res.Body)
	}
	seats(6)
	fiveID := int64(five["id"].(float64))
	var paidPrice, paidBase, paidExtra int64
	err = admin.db.QueryRow(t.Context(), `SELECT s.price_minor_snapshot,p.base_limit_kopecks,p.extra_limit_kopecks
		FROM tariff_budget_periods p JOIN subscriptions s ON s.id=p.subscription_id WHERE s.id=$1`, fiveID).
		Scan(&paidPrice, &paidBase, &paidExtra)
	if err != nil || paidPrice != 125000 || paidBase != 74000 || paidExtra != 176000 {
		t.Fatalf("sixth employee changed the terms of the paid period: %d %d %d, %v", paidPrice, paidBase, paidExtra, err)
	}
	admin.now = admin.now.Add(economy.PaidPeriodDuration)
	admin.want("POST", checkout, "five-seats", input, 409)
	input.Seats = 6
	admin.want("POST", checkout, "six-stale-price", input, 400)
	input.Price = 145000
	out := admin.want("POST", checkout, "six-seats", input, 201)
	var price, base, extra int64
	err = admin.db.QueryRow(t.Context(), `SELECT s.price_minor_snapshot,p.base_limit_kopecks,p.extra_limit_kopecks
		FROM tariff_budget_periods p JOIN subscriptions s ON s.id=p.subscription_id WHERE s.id=$1`,
		int64(out["id"].(float64))).Scan(&price, &base, &extra)
	if err != nil || price != 145000 || base != 85500 || extra != 194500 {
		t.Fatalf("incorrect six-seat checkout: price %d base %d extra %d, %v", price, base, extra, err)
	}
}

func TestVersionedBusinessCheckoutPostgres(t *testing.T) {
	f := setup(t)
	var company int64
	if err := f.db.QueryRow(t.Context(), "INSERT INTO companies(name) VALUES('Fixture business checkout') RETURNING id").Scan(&company); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if _, err := f.db.Exec(t.Context(), "DELETE FROM companies WHERE id=$1", company); err != nil {
			t.Error(err)
		}
	}()
	input := versionedPurchase{Company: company, Plan: "business", Version: 2, Seats: 7, Categories: []string{"courier_delivery"},
		Token: "tok_success", Accepted: true, Terms: VersionedTerms, PersonalDataConsent: true, ConsentVersion: CheckoutConsentVersion, Price: 165000}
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
	router := chi.NewRouter()
	Routes(router, f.service)
	router.Mount("/business", corp.Routes(f.service.Pool))
	f.router = router
	accountant := setup(t)
	accountant.router = router
	if _, err := f.db.Exec(t.Context(), "INSERT INTO company_members(company_id,user_id,role) VALUES($1,$2,'company_accountant')", company, accountant.user); err != nil {
		t.Fatal(err)
	}
	f.want("POST", path, "business", input, 201)
	invoicePath := fmt.Sprintf("/business/companies/%d/invoices", company)
	accountant.want("POST", invoicePath, "", nil, 403)
	invoiceList := accountant.request("GET", invoicePath, "", accountant.session, true, nil)
	var invoices []struct {
		ID     int64 `json:"id"`
		Amount int64 `json:"amount_minor"`
		HasAct bool  `json:"has_act"`
	}
	if err := json.Unmarshal(invoiceList.Body.Bytes(), &invoices); invoiceList.Code != 200 || err != nil || len(invoices) != 1 || invoices[0].Amount != input.Price || !invoices[0].HasAct {
		t.Fatalf("incorrect accountant invoice list: %d %s", invoiceList.Code, invoiceList.Body)
	}
	for _, kind := range []string{"html", "act"} {
		document := accountant.request("GET", fmt.Sprintf("%s/%d/%s", invoicePath, invoices[0].ID, kind), "", accountant.session, true, nil)
		if document.Code != 200 {
			t.Fatalf("accountant cannot open %s: %d", kind, document.Code)
		}
	}
	usagePath := fmt.Sprintf("/business/companies/%d/usage", company)
	courier := map[string]any{"service": "courier", "quantity": 2}
	f.want("POST", usagePath, "courier", courier, 409)
	if _, err := f.db.Exec(t.Context(), "INSERT INTO company_limit_pools(company_id,monthly_minor) VALUES($1,500000)", company); err != nil {
		t.Fatal(err)
	}
	purchase := f.want("POST", usagePath, "courier", courier, 201)
	replay := f.want("POST", usagePath, "courier", courier, 201)
	if purchase["id"] != replay["id"] || purchase["saved_minor"] != float64(10500) || purchase["charged_minor"] != float64(59500) {
		t.Fatalf("unexpected corporate operation: %v; replay: %v", purchase, replay)
	}
	shipping := f.want("POST", usagePath, "shipping", map[string]any{"service": "shipping", "quantity": 1}, 201)
	if shipping["saved_minor"] != float64(0) {
		t.Fatalf("discount outside selected categories: %v", shipping)
	}
	var base, extra, baseUsed, extraUsed int64
	err := f.db.QueryRow(t.Context(), `SELECT p.base_limit_kopecks,p.extra_limit_kopecks,p.base_used_kopecks,p.extra_used_kopecks FROM tariff_budget_periods p
JOIN subscriptions s ON s.id=p.subscription_id WHERE s.company_id=$1`, company).Scan(&base, &extra, &baseUsed, &extraUsed)
	if err != nil || base != 97000 || extra != 213000 || baseUsed != 10500 || extraUsed != 0 {
		t.Fatalf("company budgets = %d %d %d %d %v", base, extra, baseUsed, extraUsed, err)
	}
	subID := int64(out["id"].(float64))
	if _, err := f.db.Exec(t.Context(), `UPDATE tariff_budget_periods
SET starts_at=starts_at-interval '31 days',ends_at=ends_at-interval '31 days'
WHERE subscription_id=$1`, subID); err != nil {
		t.Fatal(err)
	}
	if _, err := f.db.Exec(t.Context(), `UPDATE subscriptions
SET period_start=period_start-interval '31 days',current_period_end=current_period_end-interval '31 days'
WHERE company_id=$1 AND id=$2`, company, subID); err != nil {
		t.Fatal(err)
	}
	expired := f.want("POST", usagePath, "expired-shipping", map[string]any{"service": "shipping", "quantity": 1}, 201)
	if expired["saved_minor"] != float64(0) || expired["charged_minor"] != float64(100000) {
		t.Fatalf("expired subscription granted a discount: %v", expired)
	}
	if got := f.want("POST", usagePath, "courier", courier, 201); got["id"] != purchase["id"] || got["saved_minor"] != purchase["saved_minor"] {
		t.Fatalf("paid-period receipt changed after expiry: %v", got)
	}

}

func TestVersionedPendingCheckoutPostgres(t *testing.T) {
	f := setup(t)
	previous := f.want("POST", "/subscription", "old", f.purchase("tok_success", false), 201)
	f.want("POST", "/subscription/cancel", "", nil, 200)
	input := versionedPurchase{Plan: "start", Version: 2, Seats: 1, Categories: []string{"shipping_packaging"},
		Token: "tok_pending", Accepted: true, Terms: VersionedTerms, PersonalDataConsent: true, ConsentVersion: CheckoutConsentVersion, Price: 2900}
	out := f.want("POST", "/subscriptions/checkout", "pending-start", input, 202)
	f.want("POST", "/bonuses/"+strconv.FormatInt(f.bonusID, 10)+"/activate", "", nil, 200)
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
	var oldStatus string
	if err := f.db.QueryRow(t.Context(), "SELECT status FROM subscriptions WHERE id=$1", int64(previous["id"].(float64))).Scan(&oldStatus); err != nil || oldStatus != "expired" {
		t.Fatalf("previous subscription status after payment: %s, %v", oldStatus, err)
	}
	if got := f.want("GET", "/subscription", "", nil, 200); got["status"] != "active" || got["plan_code"] != "start" {
		t.Fatalf("pending status after payment = %v", got)
	}
}

func TestVersionedScheduledPausePostgres(t *testing.T) {
	f := setup(t)
	input := versionedPurchase{Plan: "start", Version: 2, Seats: 1, Categories: []string{"shipping_packaging"},
		Token: "tok_success", Accepted: true, Terms: VersionedTerms, PersonalDataConsent: true,
		ConsentVersion: CheckoutConsentVersion, Price: 2900}
	sub := f.want("POST", "/subscriptions/checkout", "start", input, 201)
	paidEnd := f.want("GET", "/subscription", "", nil, 200)["current_period_end"]
	f.now = f.now.Add(24 * time.Hour)
	pause := func() map[string]any {
		return f.want("POST", "/subscription/pause", "", map[string]any{}, 200)
	}
	scheduled := pause()
	if scheduled["status"] != "active" || scheduled["pause_effective_at"] != paidEnd ||
		scheduled["access_until"] != paidEnd || scheduled["auto_renew"] != false {
		t.Fatalf("pause took effect before the boundary: %v", scheduled)
	}
	order := f.want("POST", "/cashback/orders", "before-pause", cashbackInput{Service: "shipping", Quantity: 1}, 201)
	if order["premium_discount_kopecks"] != float64(1500) {
		t.Fatalf("lost paid discount: %v", order)
	}
	var promoOrder float64
	for _, check := range []struct {
		key      string
		discount float64
	}{{"second-shipment", 2000}, {"third-shipment", 0}} {
		receipt := f.want("POST", "/cashback/orders", check.key, cashbackInput{Service: "shipping", Quantity: 1}, 201)
		if receipt["premium_discount_kopecks"] != check.discount {
			t.Fatalf("%s: unexpected discount %v", check.key, receipt)
		}
		if check.discount > 0 {
			promoOrder = receipt["id"].(float64)
		}
	}
	f.want("POST", fmt.Sprintf("/cashback/orders/%.0f/refund", promoOrder), "refund-repeat-shipping", nil, 200)
	receipt := f.want("POST", "/cashback/orders", "shipping-after-refund", cashbackInput{Service: "shipping", Quantity: 1}, 201)
	if receipt["premium_discount_kopecks"] != float64(2000) {
		t.Fatalf("refund did not restore the promotion: %v", receipt)
	}
	fragile := f.want("POST", "/cashback/orders", "fragile-label", cashbackInput{Service: "fragile", Quantity: 1}, 201)
	if fragile["premium_discount_kopecks"] != float64(1500) {
		t.Fatalf("unexpected fragile-label promotion: %v", fragile)
	}
	packaging := cashbackInput{Service: "packaging", Quantity: 1}
	if separate := f.want("POST", "/cashback/orders", "standalone-package", packaging, 201); separate["premium_discount_kopecks"] != float64(0) {
		t.Fatalf("standalone packaging received the bundle promotion: %v", separate)
	}
	bundle := cashbackInput{Service: cashbackShipmentPack, Quantity: 1}
	packed := f.want("POST", "/cashback/orders", "packed-shipment", bundle, 201)
	if packed["premium_discount_kopecks"] != float64(1000) {
		t.Fatalf("shipment with packaging did not receive its promotion: %v", packed)
	}
	f.want("POST", fmt.Sprintf("/cashback/orders/%.0f/refund", packed["id"]), "refund-packed-shipment", nil, 200)
	if replay := f.want("POST", "/cashback/orders", "another-packed-shipment", bundle, 201); replay["premium_discount_kopecks"] != float64(1000) {
		t.Fatalf("bundle refund did not restore the promotion: %v", replay)
	}
	undone := f.want("POST", "/subscription/resume", "", nil, 200)
	if undone["auto_renew"] != true || undone["pause_effective_at"] != nil || undone["current_period_end"] != paidEnd {
		t.Fatalf("could not undo scheduled pause: %v", undone)
	}
	pause()
	f.now = f.now.Add(29 * 24 * time.Hour)
	if err := f.service.ProcessDue(t.Context()); err != nil {
		t.Fatal(err)
	}
	f.now = f.now.Add(economy.PaidPeriodDuration)
	if err := f.service.ProcessDue(t.Context()); err != nil {
		t.Fatal(err)
	}
	paused := f.want("GET", "/subscription", "", nil, 200)
	if paused["status"] != "paused" || paused["auto_renew"] != false || paused["access_until"] != nil || paused["auto_resume_at"] != nil {
		t.Fatalf("pause did not persist: %v", paused)
	}
	assertPaidState := func(payments, periods int, oldUsed int64) {
		t.Helper()
		var gotPayments, gotPeriods int
		var used int64
		err := f.db.QueryRow(t.Context(), `
SELECT (SELECT count(*) FROM payments_mock WHERE subscription_id=$1),
       (SELECT count(*) FROM tariff_budget_periods WHERE subscription_id=$1),
       (SELECT base_used_kopecks FROM tariff_budget_periods WHERE subscription_id=$1 ORDER BY starts_at LIMIT 1)`,
			int64(sub["id"].(float64))).Scan(&gotPayments, &gotPeriods, &used)
		if err != nil || gotPayments != payments || gotPeriods != periods || used != oldUsed {
			t.Fatalf("payments=%d periods=%d original budget used=%d: %v", gotPayments, gotPeriods, used, err)
		}
	}
	assertPaidState(1, 1, 1500)
	f.want("POST", "/subscription/resume", "", nil, 400)
	resumed := f.want("POST", "/subscription/resume", "resume-start", nil, 200)
	if resumed["status"] != "active" || resumed["current_period_end"] == paidEnd || resumed["pause_effective_at"] != nil {
		t.Fatalf("unexpected resumed state: %v", resumed)
	}
	replay := f.want("POST", "/subscription/resume", "resume-start", nil, 200)
	if replay["current_period_end"] != resumed["current_period_end"] {
		t.Fatalf("unexpected resumed replay: %v", replay)
	}
	assertPaidState(2, 2, 1500)
}
