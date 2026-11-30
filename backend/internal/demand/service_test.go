package demand

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/csv"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"postcode-challenge/backend/internal/auth"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestNormalizePreorder(t *testing.T) {
	for _, test := range []struct {
		name, email, phone, contact string
		personal                    bool
	}{
		{"email", " DEMO@example.invalid ", "", "demo@example.invalid", true},
		{"international phone", "", "+7 (900) 123-45-67", "+79001234567", true},
		{"domestic phone", "", "8 (900) 123-45-67", "+79001234567", true},
		{"both contacts", "demo@example.invalid", "+79001234567", "", true},
		{"invalid email", "Demo <demo@example.invalid>", "", "", true},
		{"invalid phone", "", "++79001234567", "", true},
		{"invalid phone without digits", "", "() () () ()", "", true},
		{"missing consent", "demo@example.invalid", "", "", false},
	} {
		t.Run(test.name, func(t *testing.T) {
			input := preorder{Email: test.email, Phone: test.phone, Personal: test.personal, Plan: "standard", Version: ConsentVersion}
			err := normalize(&input)
			if (err == nil) != (test.contact != "") || err == nil && input.Email+input.Phone != test.contact {
				t.Fatalf("unexpected result: %+v, %v", input, err)
			}
		})
	}
}

func TestSummarize(t *testing.T) {
	rows := summarize([]metric{{Variant: "A", Event: "landing_view", Count: 4}, {Variant: "A", Event: "preorder_submit", Count: 1}, {Variant: "unattributed", Event: "subscribe", Count: 3}})
	if len(rows) != 30 || rows[4].Conversion == nil || *rows[4].Conversion != 25 || rows[10].Conversion != nil || rows[26].Count != 3 || rows[26].Conversion != nil {
		t.Fatalf("unexpected report: %+v", rows)
	}
}

func TestPublicMutationGuards(t *testing.T) {
	router := chi.NewRouter()
	Routes(router, auth.MountAdmin(router, nil), nil)
	token := rand.Text()
	request := func(body, origin string, csrf bool) int {
		r := httptest.NewRequest(http.MethodPost, "https://example.invalid/preorders", strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		if origin != "" {
			r.Header.Set("Origin", origin)
		}
		if csrf {
			r.Header.Set("X-CSRF-Token", token)
			r.AddCookie(&http.Cookie{Name: "__Host-postpremium-csrf", Value: token})
		}
		w := httptest.NewRecorder()
		router.ServeHTTP(w, r)
		return w.Code
	}
	if request("{}", "", false) != 403 || request("{}", "https://foreign.invalid", true) != 403 {
		t.Fatal("csrf or origin check failed")
	}
	if request(`{"personal_data_consent":false}`, "", true) != 400 {
		t.Fatal("invalid preorder was accepted")
	}
	for range 7 {
		if request(`{"website":"bot"}`, "", true) != 202 {
			t.Fatal("honeypot response differed")
		}
	}
	if request(`{"website":"bot"}`, "", true) != 429 {
		t.Fatal("preorder limiter was bypassed")
	}
}

func TestDemandPostgres(t *testing.T) {
	url := os.Getenv("AUTH_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("requires a migrated PostgreSQL database")
	}
	ctx := t.Context()
	admin, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer admin.Close()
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
	defer db.Close()
	router := chi.NewRouter()
	Routes(router, auth.MountAdmin(router, db), db)
	token := rand.Text()
	var idCookie *http.Cookie
	session := rand.Text()

	call := func(method, path string, body any) *httptest.ResponseRecorder {
		t.Helper()
		data, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		r := httptest.NewRequest(method, path, bytes.NewReader(data))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("X-CSRF-Token", token)
		r.AddCookie(&http.Cookie{Name: "__Host-postpremium-csrf", Value: token})
		r.AddCookie(&http.Cookie{Name: "__Host-postpremium-session", Value: session})
		if idCookie != nil {
			r.AddCookie(idCookie)
		}
		w := httptest.NewRecorder()
		router.ServeHTTP(w, r)
		return w
	}
	start := call("POST", "/demand/visit", map[string]any{"utm": map[string]string{"utm_source": "demo"}})
	if start.Code != 200 || len(start.Result().Cookies()) != 1 {
		t.Fatalf("visit: %d %s", start.Code, start.Body)
	}
	idCookie = start.Result().Cookies()[0]
	defer func() {
		_, err := admin.Exec(context.Background(), "DELETE FROM demand_visits WHERE id=$1", idCookie.Value)
		if err != nil {
			t.Error(err)
		}
	}()
	if !idCookie.HttpOnly || !idCookie.Secure || idCookie.SameSite != http.SameSiteLaxMode {
		t.Fatal("invalid visitor cookie flags")
	}
	if second := call("POST", "/demand/visit", map[string]any{}); second.Body.String() != start.Body.String() || len(second.Result().Cookies()) != 0 {
		t.Fatal("variant changed")
	}
	var campaign string
	if err := admin.QueryRow(ctx, "SELECT utm->>'utm_source' FROM demand_visits WHERE id=$1", idCookie.Value).Scan(&campaign); err != nil || campaign != "demo" {
		t.Fatalf("campaign: %q %v", campaign, err)
	}

	input := preorder{Email: strings.ToLower(rand.Text()) + "@example.invalid", Plan: "standard", Personal: true, Feedback: true, Version: ConsentVersion}
	defer func() {
		_, err := admin.Exec(context.Background(), "DELETE FROM preorders WHERE email=$1", input.Email)
		if err != nil {
			t.Error(err)
		}
	}()
	for _, path := range []string{"/waitlist", "/preorders"} {
		if response := call("POST", path, input); response.Code != 202 {
			t.Fatalf("preorder: %d %s", response.Code, response.Body)
		}
	}
	var personal, feedback int
	if err := admin.QueryRow(ctx, `SELECT count(*) FILTER (WHERE purpose='preorder_personal_data'), count(*) FILTER(WHERE purpose='preorder_feedback')
		FROM consents c JOIN preorders p ON p.id=c.preorder_id WHERE p.email=$1 AND p.plan_code=$2 AND c.version=$3`, input.Email, input.Plan, ConsentVersion).Scan(&personal, &feedback); err != nil || personal != 1 || feedback != 1 {
		t.Fatalf("consents: %d %d %v", personal, feedback, err)
	}
	anonymous := call("GET", "/admin/demand", nil)
	if anonymous.Code != 401 {
		t.Fatalf("anonymous metrics status: %d", anonymous.Code)
	}
	if got := call("GET", "/analytics/events/export", nil).Code; got != 401 {
		t.Fatalf("anonymous analytics export: %d", got)
	}
	for _, role := range []string{"customer", "platform_admin"} {
		var user int64
		if err := admin.QueryRow(ctx, `INSERT INTO users(email,password_hash,role) VALUES($1,'$argon2id$fixture',$2) RETURNING id`, strings.ToLower(rand.Text())+"@example.invalid", role).Scan(&user); err != nil {
			t.Fatal(err)
		}
		defer func() {
			_, err := admin.Exec(context.Background(), "DELETE FROM users WHERE id=$1", user)
			if err != nil {
				t.Error(err)
			}
		}()
		session = rand.Text()
		digest := sha256.Sum256([]byte(session))
		if _, err := admin.Exec(ctx, `INSERT INTO sessions(token_hash,user_id,expires_at) VALUES($1,$2,now()+interval '1 day')`, digest[:], user); err != nil {
			t.Fatal(err)
		}
		report := call("GET", "/admin/demand?format=csv", nil)
		switch role {
		case "customer":
			if got := call("GET", "/analytics/events/export", nil).Code; got != 403 {
				t.Fatalf("customer analytics export: %d", got)
			}
			if report.Code != 403 {
				t.Fatalf("customer report status: %d", report.Code)
			}
			tx, err := db.Begin(ctx)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = tx.Rollback(ctx) }()
			for _, event := range []string{"trial_start", "subscribe", "activate_bonus", "pause", "cancel", "cancel"} {
				if err = RecordSubscription(context.WithValue(ctx, visitKey{}, idCookie.Value), tx, user, event); err != nil {
					t.Fatal(err)
				}
			}
			if err = tx.Commit(ctx); err != nil {
				t.Fatal(err)
			}
		case "platform_admin":
			if report.Code != 200 || !strings.Contains(report.Body.String(), "variant,event,count") || strings.Contains(report.Body.String(), input.Email) {
				t.Fatalf("unexpected report status/body: %d %s", report.Code, report.Body)
			}
			if funnel := call("GET", "/analytics/funnel?format=csv", nil); funnel.Code != report.Code || funnel.Body.String() != report.Body.String() {
				t.Fatalf("analytics funnel differs from existing report: HTTP %d", funnel.Code)
			}
			previous := int64(0)
			path := "/analytics/events/export?limit=1"
			for range 2 {
				output := call("GET", path, nil)
				lines, err := csv.NewReader(output.Body).ReadAll()
				if output.Code != 200 || err != nil || len(lines) != 2 || len(lines[1]) != 5 {
					t.Fatalf("analytics CSV status=%d, rows=%v, err=%v", output.Code, lines, err)
				}
				id, err := strconv.ParseInt(lines[1][0], 10, 64)
				if err != nil || id < 1 || previous > 0 && id >= previous {
					t.Fatalf("invalid event cursor: %d after %d", id, previous)
				}
				previous = id
				path = "/analytics/events/export?limit=1&before=" + lines[1][0]
			}
			if got := call("GET", "/analytics/events/export?limit=501", nil).Code; got != 400 {
				t.Fatalf("invalid analytics export limit: %d", got)
			}
		}
	}
	var events int
	if err := admin.QueryRow(ctx, "SELECT count(*) FROM funnel_events WHERE visit_id=$1", idCookie.Value).Scan(&events); err != nil || events != 7 {
		t.Fatalf("events: %d %v", events, err)
	}
	var preorderID int64
	now := time.Now().UTC().Truncate(time.Second)
	if err := admin.QueryRow(ctx, "UPDATE preorders SET created_at=$2 WHERE email=$1 RETURNING id", input.Email, now.Add(-preorderRetention)).Scan(&preorderID); err != nil {
		t.Fatal(err)
	}
	assertRetention := func(now time.Time, wantPreorder, wantConsents int) {
		t.Helper()
		if err := PurgeExpiredPreorders(ctx, db, now); err != nil {
			t.Fatal(err)
		}
		var preorders, consents, remainingEvents int
		err := admin.QueryRow(ctx, `SELECT
			(SELECT count(*) FROM preorders WHERE id=$1),
			(SELECT count(*) FROM consents WHERE preorder_id=$1),
			(SELECT count(*) FROM funnel_events WHERE visit_id=$2 AND event_type='preorder_submit')`,
			preorderID, idCookie.Value).Scan(&preorders, &consents, &remainingEvents)
		if err != nil || preorders != wantPreorder || consents != wantConsents || remainingEvents != 1 {
			t.Fatalf("retention: preorders=%d consents=%d events=%d err=%v", preorders, consents, remainingEvents, err)
		}
	}
	assertRetention(now.Add(-time.Second), 1, 2)
	assertRetention(now, 0, 0)
}
