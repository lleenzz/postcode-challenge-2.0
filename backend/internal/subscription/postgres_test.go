package subscription

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"postcode-challenge/backend/internal/auth"
	"postcode-challenge/backend/migrations"
)

type fixture struct {
	t       *testing.T
	db      *pgxpool.Pool
	service *Service
	router  http.Handler
	user    int64
	session string
	now     time.Time
	price   int64
	bonusID int64
}

func setup(t *testing.T) *fixture {
	url := os.Getenv("AUTH_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("requires the migrated and seeded PostgreSQL integration database")
	}
	ctx := t.Context()
	admin, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(admin.Close)
	config, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatal(err)
	}
	config.AfterConnect = func(ctx context.Context, c *pgx.Conn) error {
		_, err := c.Exec(ctx, "SET ROLE postpremium_api")
		return err
	}
	db, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	f := &fixture{t: t, db: admin, service: New(db), session: rand.Text(), now: time.Now().UTC().Truncate(time.Second)}
	f.service.Now = func() time.Time { return f.now }
	router := chi.NewRouter()
	Routes(router, f.service)
	f.router = router
	err = admin.QueryRow(ctx, `INSERT INTO users(email,password_hash) VALUES($1,'$argon2id$fixture') RETURNING id`, strings.ToLower(rand.Text())+"@example.invalid").Scan(&f.user)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := admin.Exec(context.Background(), "DELETE FROM users WHERE id=$1", f.user); err != nil {
			t.Error(err)
		}
	})
	digest := sha256.Sum256([]byte(f.session))
	if _, err = admin.Exec(ctx, `INSERT INTO sessions(token_hash,user_id,expires_at) VALUES($1,$2,now()+interval '1 day')`, digest[:], f.user); err != nil {
		t.Fatal(err)
	}
	if err = admin.QueryRow(ctx, `SELECT p.price_kopecks,b.id FROM plans p CROSS JOIN bonuses b WHERE p.code='standard' AND b.code='priority_booking'`).Scan(&f.price, &f.bonusID); err != nil {
		t.Fatal(err)
	}
	return f
}

func (f *fixture) request(method, path, key, session string, csrf bool, body any) *httptest.ResponseRecorder {
	data, err := json.Marshal(body)
	if err != nil {
		panic(err)
	}
	if body == nil {
		data = nil
	}
	r := httptest.NewRequest(method, path, bytes.NewReader(data))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("Idempotency-Key", key)
	r.AddCookie(&http.Cookie{Name: "__Host-postpremium-session", Value: session})
	if csrf {
		r.AddCookie(&http.Cookie{Name: "__Host-postpremium-csrf", Value: "fixture"})
		r.Header.Set("X-CSRF-Token", "fixture")
	}
	w := httptest.NewRecorder()
	f.router.ServeHTTP(w, r)
	return w
}
func (f *fixture) want(method, path, key string, body any, code int) map[string]any {
	f.t.Helper()
	w := f.request(method, path, key, f.session, true, body)
	if w.Code != code {
		f.t.Fatalf("%s %s: want %d, got %d %s", method, path, code, w.Code, w.Body)
	}
	var parsed map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &parsed); err != nil {
		f.t.Fatal(err)
	}
	return parsed
}
func (f *fixture) purchase(token string, trial bool) Purchase {
	return Purchase{"standard", token, trial, true, Terms, &f.price}
}
func (f *fixture) tick() {
	f.t.Helper()
	if err := f.service.ProcessDue(f.t.Context()); err != nil {
		f.t.Fatal(err)
	}
}

func TestPersonalHistoryAndExportIsolationPostgres(t *testing.T) {
	owner, other := setup(t), setup(t)
	router := owner.router.(*chi.Mux)
	router.Mount("/profile", auth.ProfileRoutes(owner.service.Pool))
	owner.want("POST", "/subscription", "owner-purchase", owner.purchase("tok_success", false), 201)
	bonus := "/bonuses/" + strconv.FormatInt(owner.bonusID, 10)
	owner.want("POST", bonus+"/activate", "", nil, 200)
	owner.want("POST", bonus+"/use", "owner-usage", map[string]int{"quantity": 1}, 200)

	var ownerEmail string
	if err := owner.db.QueryRow(t.Context(), "SELECT email FROM users WHERE id=$1", owner.user).Scan(&ownerEmail); err != nil {
		t.Fatal(err)
	}
	for _, session := range []struct {
		token string
		user  int64
		count int
	}{{owner.session, owner.user, 1}, {other.session, other.user, 0}} {
		for _, path := range []string{"/usage", "/subscription/payments"} {
			result := owner.request("GET", path, "", session.token, false, nil)
			var history struct{ Items []json.RawMessage }
			if err := json.Unmarshal(result.Body.Bytes(), &history); result.Code != 200 || err != nil || len(history.Items) != session.count {
				t.Fatalf("%s for account %d: status %d, items %d, want %d", path, session.user, result.Code, len(history.Items), session.count)
			}
		}
		var email string
		if err := owner.db.QueryRow(t.Context(), "SELECT email FROM users WHERE id=$1", session.user).Scan(&email); err != nil {
			t.Fatal(err)
		}
		result := owner.request("GET", "/profile/data?user_id="+strconv.FormatInt(owner.user, 10), "", session.token, false, nil)
		var data struct {
			Profile  struct{ Email string }
			Payments []json.RawMessage
			Usage    []json.RawMessage
		}
		if err := json.Unmarshal(result.Body.Bytes(), &data); result.Code != 200 || err != nil || data.Profile.Email != email ||
			len(data.Payments) != session.count || len(data.Usage) != session.count ||
			session.user != owner.user && strings.Contains(result.Body.String(), ownerEmail) {
			t.Fatalf("unexpected profile export for account %d: status %d", session.user, result.Code)
		}
	}
}

func TestRepurchaseAfterCancellationPostgres(t *testing.T) {
	f := setup(t)
	first := f.want("POST", "/subscription", "first", f.purchase("tok_success", false), 201)
	cancelled := f.want("POST", "/subscription/cancel", "", nil, 200)
	f.want("POST", "/subscription", "declined", f.purchase("tok_fail_card_declined", false), 402)
	still := f.want("GET", "/subscription", "", nil, 200)
	if still["id"] != first["id"] || still["status"] != "cancelled" || still["access_until"] != cancelled["access_until"] {
		t.Fatalf("declined replacement changed existing access: %v", still)
	}
	f.now = f.now.Add(time.Minute)
	replacement := f.want("POST", "/subscription", "replacement", f.purchase("tok_success", false), 201)
	current := f.want("GET", "/subscription", "", nil, 200)
	if current["id"] != replacement["id"] || current["id"] == first["id"] || current["status"] != "active" {
		t.Fatalf("replacement did not become current: %v", current)
	}
	var status string
	var end time.Time
	if err := f.db.QueryRow(t.Context(), "SELECT status,current_period_end FROM subscriptions WHERE id=$1", int64(first["id"].(float64))).Scan(&status, &end); err != nil || status != "expired" || !end.Equal(f.now) {
		t.Fatalf("original subscription: %s %s %v", status, end, err)
	}
}

func TestLifecyclePostgres(t *testing.T) {
	f := setup(t)
	bonus := "/bonuses/" + strconv.FormatInt(f.bonusID, 10)
	p := f.purchase("tok_success", true)
	if got := f.request("GET", "/subscription", "", "", false, nil); got.Code != 401 {
		t.Fatal(got.Code)
	}
	if got := f.request("POST", "/subscription", "key", f.session, false, p); got.Code != 403 {
		t.Fatal(got.Code)
	}
	f.want("POST", "/subscription", "", p, 400)
	p.Accepted = false
	f.want("POST", "/subscription", "without-consent", p, 400)
	p.Accepted = true
	f.want("POST", "/subscription", "start", p, 201)
	f.want("POST", "/subscription/pause", "", map[string]int{"days": 1}, 409)
	f.want("POST", bonus+"/activate", "", nil, 200)
	f.want("POST", bonus+"/use", "old", map[string]int{"quantity": 3}, 200)
	f.now = f.now.AddDate(0, 0, 7)
	f.tick()
	f.tick()
	if got := f.want("GET", "/subscription", "", nil, 200)["status"]; got != "active" {
		t.Fatal(got)
	}
	f.want("POST", bonus+"/activate", "", nil, 200)
	for range 2 {
		f.want("POST", bonus+"/use", "unique", map[string]int{"quantity": 3}, 200)
	}
	f.want("POST", bonus+"/use", "over", map[string]int{"quantity": 1}, 409)
	f.want("POST", "/subscription/pause", "", map[string]int{"days": 4}, 200)
	f.want("POST", bonus+"/use", "paused", map[string]int{"quantity": 1}, 409)
	f.now = f.now.AddDate(0, 0, 1)
	f.want("POST", "/subscription/resume", "", nil, 200)
	f.want("POST", "/subscription/pause", "", map[string]int{"days": 1}, 409)
	f.want("POST", "/subscription/cancel", "", nil, 200)
	f.want("POST", bonus+"/activate", "", nil, 200)
	f.now = f.now.AddDate(0, 2, 0)
	f.tick()
	if got := f.want("GET", "/subscription", "", nil, 200)["status"]; got != "expired" {
		t.Fatal(got)
	}
	f.want("POST", "/subscription", "again", p, 409)
	if n := len(f.want("GET", "/subscription/payments", "", nil, 200)["items"].([]any)); n != 1 {
		t.Fatal(n)
	}
	if n := len(f.want("GET", "/usage", "", nil, 200)["items"].([]any)); n != 2 {
		t.Fatal(n)
	}
}

func TestConcurrentChargePostgres(t *testing.T) {
	f := setup(t)
	p := f.purchase("tok_success", false)
	var wg sync.WaitGroup
	responses := make(chan int, 6)
	for range 6 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			responses <- f.request("POST", "/subscription", "same", f.session, true, p).Code
		}()
	}
	wg.Wait()
	close(responses)
	for status := range responses {
		if status != 201 {
			t.Fatal(status)
		}
	}
	p.Token = "tok_timeout"
	f.want("POST", "/subscription", "same", p, 409)
	if n := len(f.want("GET", "/subscription/payments", "", nil, 200)["items"].([]any)); n != 1 {
		t.Fatal(n)
	}
	other := setup(t)
	other.want("GET", "/subscription", "", nil, 404)
	if n := len(other.want("GET", "/subscription/payments", "", nil, 200)["items"].([]any)); n != 0 {
		t.Fatal(n)
	}
	if got := other.want("GET", "/usage", "", nil, 200)["items"]; len(got.([]any)) != 0 {
		t.Fatal(got)
	}
	other.want("POST", "/bonuses/"+strconv.FormatInt(f.bonusID, 10)+"/activate", "", nil, 409)
}

func TestPaymentProcessingPostgres(t *testing.T) {
	for _, tc := range []struct {
		token string
		trial bool
		code  int
		final string
		hours int
	}{
		{"tok_fail_card_declined", false, 402, "expired", 0}, {"tok_pending", false, 202, "active", 0},
		{"tok_pending_then_fail", false, 202, "expired", 0}, {"tok_timeout", false, 202, "expired", 2},
		{"tok_fail_once_then_success", true, 201, "active", 1}, {"tok_fail_insufficient_funds", true, 201, "expired", 25},
	} {
		t.Run(tc.token, func(t *testing.T) {
			f := setup(t)
			f.want("POST", "/subscription", "start", f.purchase(tc.token, tc.trial), tc.code)
			if tc.trial {
				f.now = f.now.AddDate(0, 0, 7)
			}
			f.tick()
			for i := 0; i < tc.hours; i++ {
				f.now = f.now.Add(time.Hour)
				f.tick()
			}
			if got := f.want("GET", "/subscription", "", nil, 200)["status"]; got != tc.final {
				t.Fatal(got)
			}
		})
	}
}

func TestPendingCheckoutDeadlinePostgres(t *testing.T) {
	for _, path := range []string{"/subscription", "/subscriptions/checkout"} {
		t.Run(path[1:], func(t *testing.T) {
			f := setup(t)
			var pending, replacement any = f.purchase("tok_timeout", false), f.purchase("tok_success", false)
			if path == "/subscriptions/checkout" {
				versionedFixtureConsent(t, f)
				p := versionedPurchase{Plan: "family", Version: 2, Seats: 7, Categories: []string{"shipping_packaging"},
					Token: "tok_timeout", Accepted: true, Terms: VersionedTerms, PersonalDataConsent: true,
					ConsentVersion: CheckoutConsentVersion, Price: 24700}
				pending = p
				p.Token = "tok_success"
				replacement = p
			}

			receipt := f.want("POST", path, "timeout", pending, 202)
			f.now = f.now.Add(4*time.Minute + 59*time.Second)
			f.tick()
			if got := f.want("GET", "/subscription", "", nil, 200)["status"]; got != "pending" {
				t.Fatalf("status before deadline = %v", got)
			}
			f.want("POST", path, "still-pending", replacement, 409)

			f.now = f.now.Add(time.Second)
			f.tick()
			f.tick()
			if got := f.want("GET", "/subscription", "", nil, 200)["status"]; got != "expired" {
				t.Fatalf("status at deadline = %v", got)
			}
			items := f.want("GET", "/subscription/payments", "", nil, 200)["items"].([]any)
			if len(items) != 1 {
				t.Fatalf("expected a single payment, got %v", items)
			}
			payment := items[0].(map[string]any)
			if payment["status"] != "fail" || payment["decline_code"] != "payment_timeout" || payment["attempts"] != float64(2) {
				t.Fatalf("timed-out payment: %v", payment)
			}
			if replay := f.want("POST", path, "timeout", pending, 202); receipt["id"] != replay["id"] {
				t.Fatalf("replayed receipt changed: %v / %v", receipt, replay)
			}
			f.want("POST", path, "replacement", replacement, 201)
		})
	}
}

func TestProcessDueContinuesAfterTransactionFailurePostgres(t *testing.T) {
	first, next := setup(t), setup(t)
	first.want("POST", "/subscription", "first", first.purchase("tok_pending", false), 202)
	next.want("POST", "/subscription", "next", next.purchase("tok_pending", false), 202)
	processingErr := errors.New("fixture subscription event failure")
	record := first.service.Events
	first.service.Events = func(ctx context.Context, tx pgx.Tx, user int64, event string) error {
		if user == first.user && event == "subscribe" {
			return processingErr
		}
		return record(ctx, tx, user, event)
	}
	for range 2 {
		err := first.service.ProcessDue(t.Context())
		var failures *DueFailures
		if !errors.As(err, &failures) || failures.Count != 1 || !errors.Is(err, processingErr) {
			t.Fatalf("expected one reported transaction failure, got %v", err)
		}
		if first.want("GET", "/subscription", "", nil, 200)["status"] != "pending" ||
			next.want("GET", "/subscription", "", nil, 200)["status"] != "active" {
			t.Fatal("processing must skip the failed transaction and commit the next subscription")
		}
	}
	first.service.Events = record
	first.tick()
	if first.want("GET", "/subscription", "", nil, 200)["status"] != "active" {
		t.Fatal("worker did not retry the failed transaction")
	}
	items := next.want("GET", "/subscription/payments", "", nil, 200)["items"].([]any)
	if len(items) != 1 || items[0].(map[string]any)["attempts"] != float64(2) {
		t.Fatalf("successful payment was processed again: %v", items)
	}
}

func TestLineupSchemaRetainsLegacyPlan(t *testing.T) {
	f := setup(t)
	ctx := t.Context()
	var audience, period string
	var seats int
	var active bool
	err := f.db.QueryRow(ctx, `
		SELECT p.audience, pb.period, p.seats_included, p.is_active
		FROM plans p
		JOIN plan_bonuses pb ON pb.plan_id = p.id
		WHERE p.code = 'premium' AND pb.bonus_code = 'shipping_discount'`).Scan(&audience, &period, &seats, &active)
	if err != nil {
		t.Fatal(err)
	}
	if audience != "b2c" || period != "month" || seats != 1 || !active {
		t.Fatalf("unexpected legacy defaults: audience=%q period=%q seats=%d active=%v", audience, period, seats, active)
	}
	var subscriptions int
	err = f.db.QueryRow(ctx, `
		SELECT count(*)
		FROM subscriptions s
		JOIN users u ON u.id = s.user_id
		JOIN plans p ON p.id = s.plan_id
		WHERE u.email = 'customer@example.invalid' AND p.code = 'standard'`).Scan(&subscriptions)
	if err != nil {
		t.Fatal(err)
	}
	if subscriptions == 0 {
		t.Fatal("demo subscription is missing from Standard")
	}
}

func TestDemoLineupCatalog(t *testing.T) {
	f := setup(t)
	ctx := t.Context()
	rows, err := f.db.Query(ctx, `
		SELECT code, audience, price_kopecks, seats_included, coalesce(extra_seat_price_kopecks, 0)
		FROM plans
		WHERE code IN ('standard', 'pro', 'ultra', 'business') AND is_assumption AND is_active`)
	if err != nil {
		t.Fatal(err)
	}
	type offer struct {
		audience string
		price    int64
		seats    int
		extra    int64
	}
	type catalogItem struct {
		code string
		offer
	}
	got, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (catalogItem, error) {
		var item catalogItem
		err := row.Scan(&item.code, &item.audience, &item.price, &item.seats, &item.extra)
		return item, err
	})
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]offer{
		"standard": {"b2c", 2900, 1, 0},
		"pro":      {"b2c", 14900, 1, 0},
		"ultra":    {"b2c", 39900, 4, 0},
		"business": {"b2b", 149000, 5, 25000},
	}
	for _, item := range got {
		if expected, ok := want[item.code]; !ok || item.offer != expected {
			t.Errorf("unexpected plan %q: %+v", item.code, item.offer)
		}
		delete(want, item.code)
	}
	if len(want) > 0 {
		t.Fatalf("missing plans: %v", want)
	}

	var proCap, ultraCount, inheritedCopies int64
	var ultraCap, pendingTerms int64
	err = f.db.QueryRow(ctx, `
		SELECT
		    max(pb.monthly_cap_kopecks) FILTER (WHERE p.code = 'pro' AND b.code = 'shipping_discount'),
		    max(pb.monthly_count_limit) FILTER (WHERE p.code = 'ultra' AND b.code = 'packaging_discount'),
		    count(*) FILTER (WHERE b.code = 'gosuslugi_copies' AND pb.monthly_count_limit = 5),
		    max(pb.monthly_cap_kopecks) FILTER (WHERE p.code = 'ultra' AND b.code = 'packaging_discount'),
		    count(*) FILTER (WHERE pb.params_json ? 'pending_terms')
		FROM plan_bonuses pb
		JOIN plans p ON p.id = pb.plan_id
		JOIN bonuses b ON b.id = pb.bonus_id
		WHERE p.code IN ('standard', 'pro', 'ultra') AND b.is_assumption`).Scan(
		&proCap, &ultraCount, &inheritedCopies, &ultraCap, &pendingTerms,
	)
	if err != nil {
		t.Fatal(err)
	}
	if proCap != 15000 || ultraCount != 10 || inheritedCopies != 3 || ultraCap != 100000 || pendingTerms != 0 {
		t.Fatalf("unexpected catalog limits: cap=%d packaging=%d copies=%d packagingCap=%d pending=%d", proCap, ultraCount, inheritedCopies, ultraCap, pendingTerms)
	}
}

func TestPersonalPlanLifecyclePostgres(t *testing.T) {
	for code, price := range map[string]int64{"standard": 2900, "pro": 14900, "ultra": 39900} {
		t.Run(code, func(t *testing.T) {
			f := setup(t)
			purchase := f.purchase("tok_success", false)
			purchase.Plan, purchase.Price = code, &price
			created := f.want("POST", "/subscription", "start", purchase, 201)
			if created["plan_code"] != code || created["status"] != "active" {
				t.Fatal(created)
			}
			f.want("POST", "/subscription/pause", "", map[string]int{"days": 1}, 200)
			f.want("POST", "/subscription/resume", "", nil, 200)
			cancelled := f.want("POST", "/subscription/cancel", "", nil, 200)
			if cancelled["status"] != "cancelled" || cancelled["access_until"] == nil {
				t.Fatal(cancelled)
			}
			f.now = f.now.AddDate(0, 2, 0)
			f.tick()
			if expired := f.want("GET", "/subscription", "", nil, 200); expired["status"] != "expired" {
				t.Fatal(expired)
			}
		})
	}
}

func TestPlanChangeAndMoneyCapPostgres(t *testing.T) {
	f := setup(t)
	f.want("POST", "/subscription", "start", f.purchase("tok_success", false), 201)
	f.now = f.now.AddDate(0, 0, 10)
	preview := f.want("GET", "/subscription/plan/quote?plan_code=pro", "", nil, 200)
	if amount := preview["adjustment_minor"].(float64); amount <= 0 || amount >= 12000 {
		t.Fatal(preview)
	}
	change := PlanChange{Plan: "pro", Quote: preview["quote"].(string), Accepted: true}
	f.want("GET", "/subscription/plan/quote?plan_code=business", "", nil, 400)
	if denied := f.request("POST", "/subscription/plan", "upgrade", f.session, false, change); denied.Code != 403 {
		t.Fatal(denied.Code)
	}
	other := setup(t)
	other.want("GET", "/subscription/plan/quote?plan_code=pro", "", nil, 404)
	f.want("POST", "/subscription/plan", "upgrade", PlanChange{Plan: "pro", Quote: "stale", Accepted: true}, 409)
	for range 2 {
		if changed := f.want("POST", "/subscription/plan", "upgrade", change, 200); changed["plan_code"] != "pro" {
			t.Fatal(changed)
		}
	}
	var shippingID int64
	if err := f.db.QueryRow(t.Context(), "SELECT id FROM bonuses WHERE code='shipping_discount'").Scan(&shippingID); err != nil {
		t.Fatal(err)
	}
	bonus := "/bonuses/" + strconv.FormatInt(shippingID, 10)
	f.want("POST", bonus+"/activate", "", nil, 200)
	body := map[string]int{"quantity": 1, "subtotal_minor": 100000}
	for range 2 {
		result := f.want("POST", bonus+"/use", "discount-1", body, 200)
		if result["saved_minor"] != float64(10000) || result["remaining_cap_minor"] != float64(5000) {
			t.Fatal(result)
		}
	}
	result := f.want("POST", bonus+"/use", "discount-2", body, 200)
	if result["saved_minor"] != float64(5000) || result["remaining_cap_minor"] != float64(0) {
		t.Fatal(result)
	}
	var operationID int64
	if err := f.db.QueryRow(t.Context(), "SELECT id FROM usage_history WHERE user_id=$1 AND idempotency_key=$2", f.user, "discount-2").Scan(&operationID); err != nil {
		t.Fatal(err)
	}
	explanation, found, err := f.service.ConsultationOperation(t.Context(), f.user, operationID, "usage")
	if err != nil || !found || explanation.Decision != "bonus_cap" || explanation.Version != "demo-v1" || explanation.Saved != 5000 {
		t.Fatalf("unexpected operation explanation: %+v, found=%t, err=%v", explanation, found, err)
	}
	if _, found, err := f.service.ConsultationOperation(t.Context(), other.user, operationID, "usage"); err != nil || found {
		t.Fatalf("foreign operation lookup: found=%t, err=%v", found, err)
	}
	f.want("POST", bonus+"/use", "over-cap", body, 409)
	preview = f.want("GET", "/subscription/plan/quote?plan_code=ultra", "", nil, 200)
	f.want("POST", "/subscription/plan", "ultra", PlanChange{Plan: "ultra", Quote: preview["quote"].(string), Accepted: true}, 200)
	result = f.want("POST", bonus+"/use", "ultra-discount", body, 200)
	if result["remaining_cap_minor"] != float64(15000) {
		t.Fatal(result)
	}
	preview = f.want("GET", "/subscription/plan/quote?plan_code=pro", "", nil, 200)
	if preview["adjustment_minor"].(float64) >= 0 {
		t.Fatal(preview)
	}
	f.want("POST", "/subscription/plan", "downgrade", PlanChange{Plan: "pro", Quote: preview["quote"].(string), Accepted: true}, 200)
	f.want("POST", bonus+"/use", "over-cap-again", body, 409)
	payments := f.want("GET", "/subscription/payments", "", nil, 200)["items"].([]any)
	if len(payments) != 4 || payments[0].(map[string]any)["kind"] != "credit" {
		t.Fatal(payments)
	}
	f.now = f.now.AddDate(0, 1, 0)
	f.tick()
	f.want("POST", bonus+"/activate", "", nil, 200)
	result = f.want("POST", bonus+"/use", "next-period", body, 200)
	if result["remaining_cap_minor"] != float64(5000) {
		t.Fatal(result)
	}
}

func TestLegacySubscriptionMigrationPostgres(t *testing.T) {
	f := setup(t)
	ctx := t.Context()
	created := f.want("POST", "/subscription", "legacy-purchase", f.purchase("tok_success", false), 201)
	data, err := migrations.Files.ReadFile("00008_subscription_lineup.sql")
	if err != nil {
		t.Fatal(err)
	}
	up, down, ok := strings.Cut(string(data), "-- +goose Down")
	if !ok {
		t.Fatal("migration has no Down section")
	}
	tx, err := f.db.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err = tx.Exec(ctx, down); err != nil {
		t.Fatal(err)
	}
	before, err := current(ctx, tx, f.user)
	if err != nil || before.Plan != "premium" {
		t.Fatalf("expected old Premium subscription, got %+v (%v)", before, err)
	}
	if _, err = tx.Exec(ctx, up); err != nil {
		t.Fatal(err)
	}
	after, err := current(ctx, tx, f.user)
	if err != nil {
		t.Fatal(err)
	}
	if after.Plan != "standard" || after.ID != before.ID || after.Status != before.Status ||
		after.Price != before.Price || !after.Start.Equal(*before.Start) || !after.End.Equal(*before.End) {
		t.Fatalf("legacy subscription changed beyond its plan: before %+v, after %+v", before, after)
	}
	var paymentCount int
	err = tx.QueryRow(ctx, "SELECT count(*) FROM payments_mock WHERE subscription_id=$1 AND idempotency_key='legacy-purchase'", after.ID).Scan(&paymentCount)
	if err != nil || paymentCount != 1 || created["id"] != float64(after.ID) {
		t.Fatalf("payment history changed: count %d (%v)", paymentCount, err)
	}
}

func TestPlanChangePaymentFailurePostgres(t *testing.T) {
	f := setup(t)
	f.want("POST", "/subscription", "trial", f.purchase("tok_fail_once_then_success", true), 201)
	f.now = f.now.AddDate(0, 0, 7)
	f.tick()
	f.now = f.now.Add(time.Hour)
	f.tick()
	quote := f.want("GET", "/subscription/plan/quote?plan_code=pro", "", nil, 200)
	change := PlanChange{Plan: "pro", Quote: quote["quote"].(string), Accepted: true}
	for range 2 {
		f.want("POST", "/subscription/plan", "failed-upgrade", change, 402)
	}
	got := f.want("GET", "/subscription", "", nil, 200)
	if got["plan_code"] != "standard" || got["price_minor_snapshot"] != float64(f.price) {
		t.Fatal(got)
	}
}

func TestUltraCourierPostgres(t *testing.T) {
	f := setup(t)
	purchase := f.purchase("tok_success", false)
	price := int64(39900)
	purchase.Plan, purchase.Price = "ultra", &price
	f.want("POST", "/subscription", "start", purchase, 201)
	var id int64
	if err := f.db.QueryRow(t.Context(), "SELECT id FROM bonuses WHERE code='courier_discount'").Scan(&id); err != nil {
		t.Fatal(err)
	}
	path := "/bonuses/" + strconv.FormatInt(id, 10)
	f.want("POST", path+"/activate", "", nil, 200)
	f.want("POST", path+"/use", "batch", map[string]int{"quantity": 2, "subtotal_minor": 60000}, 400)
	for i, want := range []int{60000, 60000, 60000, 18000} {
		body := map[string]int{"quantity": 1, "subtotal_minor": 60000}
		got := f.want("POST", path+"/use", "call-"+strconv.Itoa(i), body, 200)
		if got["saved_minor"] != float64(want) {
			t.Fatal(got)
		}
	}
	overCap := map[string]int{"quantity": 1, "subtotal_minor": 400000}
	got := f.want("POST", path+"/use", "last-call", overCap, 200)
	if got["saved_minor"] != float64(102000) || got["remaining_cap_minor"] != float64(0) {
		t.Fatal(got)
	}
	f.want("POST", path+"/use", "over-cap", overCap, 409)
}
