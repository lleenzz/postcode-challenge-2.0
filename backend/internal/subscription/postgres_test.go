package subscription

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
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
	if err = admin.QueryRow(ctx, `SELECT p.price_kopecks,b.id FROM plans p CROSS JOIN bonuses b WHERE p.code='premium' AND b.code='shipping_discount'`).Scan(&f.price, &f.bonusID); err != nil {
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
	return Purchase{"premium", token, trial, true, Terms, &f.price}
}
func (f *fixture) tick() {
	f.t.Helper()
	if err := f.service.ProcessDue(f.t.Context()); err != nil {
		f.t.Fatal(err)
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
		{"tok_pending_then_fail", false, 202, "expired", 0}, {"tok_timeout", false, 202, "pending", 2},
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

func TestLineupSchemaPreservesPremium(t *testing.T) {
	f := setup(t)
	ctx := t.Context()
	var audience, period string
	var seats int
	var active bool
	err := f.db.QueryRow(ctx, `
		SELECT p.audience, pb.period, p.seats_included, p.is_active
		FROM plans p
		JOIN plan_bonuses pb ON pb.plan_id = p.id
		WHERE p.code = 'premium' AND pb.bonus_id = $1`, f.bonusID).Scan(&audience, &period, &seats, &active)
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
		WHERE u.email = 'customer@example.invalid' AND p.code = 'premium'`).Scan(&subscriptions)
	if err != nil {
		t.Fatal(err)
	}
	if subscriptions == 0 {
		t.Fatal("demo subscription is missing from the legacy plan")
	}
}
