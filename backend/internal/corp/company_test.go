package corp

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestRegistrationDetails(t *testing.T) {
	for _, tc := range []struct {
		name string
		inn  string
		kpp  string
		ok   bool
	}{
		{"legal entity", "7707083893", "773601001", true},
		{"invalid checksum", "7707083894", "773601001", false},
		{"entrepreneur", "500100732259", "", true},
		{"entrepreneur checksum", "500100732258", "", false},
		{"entrepreneur with KPP", "500100732259", "773601001", false},
		{"invalid region", "0000000000", "773601001", false},
		{"short KPP", "7707083893", "77360100", false},
		{"invalid KPP reason", "7707083893", "773600001", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			input := registration{Name: " Компания ", INN: tc.inn, KPP: tc.kpp}
			if (input.validate() == nil) != tc.ok {
				t.Fatal("unexpected validation result")
			}
			if input.Name != "Компания" {
				t.Fatal("expected surrounding whitespace to be removed")
			}
		})
	}
}

func TestCompanyRegistrationPostgres(t *testing.T) {
	dsn := os.Getenv("AUTH_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("AUTH_TEST_DATABASE_URL must point to a migrated test database")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	addUser := func() int64 {
		t.Helper()
		var id int64
		err := pool.QueryRow(ctx, `INSERT INTO users(email,password_hash)
			VALUES (gen_random_uuid()::text || '@example.test','$argon2id$fixture') RETURNING id`).Scan(&id)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			cleanup, stop := context.WithTimeout(context.Background(), 3*time.Second)
			defer stop()
			// Cleanup runs before the test's database pool is closed.
			_, _ = pool.Exec(cleanup, "DELETE FROM users WHERE id=$1", id)
		})
		return id
	}
	founder, outsider, employee := addUser(), addUser(), addUser()
	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatal(err)
	}
	config.AfterConnect = func(ctx context.Context, conn *pgx.Conn) error {
		_, err := conn.Exec(ctx, "SET ROLE postpremium_api")
		return err
	}
	apiPool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(apiPool.Close)
	repo := repository{pool: apiPool}
	plan, err := repo.businessPlan(ctx)
	if err != nil || plan.Price < 1 || plan.Included < 1 || len(plan.Limits) == 0 {
		t.Fatalf("business plan: %v, %v", plan, err)
	}
	input := registration{Name: "Test corporate customer", INN: "500100732259"}
	company, err := repo.create(ctx, founder, input)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _, _ = pool.Exec(ctx, "DELETE FROM companies WHERE id=$1", company.ID) }()
	if _, err := repo.create(ctx, outsider, input); !errors.Is(err, errCompanyExists) {
		t.Fatalf("duplicate registration: %v", err)
	}
	owned, err := repo.list(ctx, founder, 0)
	if err != nil || len(owned) != 1 || owned[0] != company || company.Role != "company_admin" {
		t.Fatalf("founder memberships: %v, %v", owned, err)
	}
	foreign, err := repo.list(ctx, outsider, 0)
	if err != nil || len(foreign) != 0 {
		t.Fatalf("outsider memberships: %v, %v", foreign, err)
	}
	for _, actor := range []int64{founder, outsider} {
		facts, err := Consultation(ctx, apiPool, company.ID, actor, "report", time.Now().UTC().Format("2006-01"), 0)
		if err != nil || facts.Allowed != (actor == founder) || facts.Found != (actor == founder) {
			t.Fatalf("consultation report access: %+v, %v", facts, err)
		}
	}
	var email string
	if err := pool.QueryRow(ctx, "SELECT email FROM users WHERE id=$1", employee).Scan(&email); err != nil {
		t.Fatal(err)
	}
	token, err := repo.invite(ctx, company.ID, founder, email, "company_user")
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.acceptInvite(ctx, company.ID, outsider, token); !errors.Is(err, errCompanyHidden) {
		t.Fatalf("foreign email accepted: %v", err)
	}
	if err := repo.acceptInvite(ctx, company.ID, employee, token); err != nil {
		t.Fatal(err)
	}
	if err := repo.acceptInvite(ctx, company.ID, employee, token); !errors.Is(err, errCompanyHidden) {
		t.Fatalf("invite replay: %v", err)
	}
	if _, err := repo.employees(ctx, company.ID, employee, 0); !errors.Is(err, errCompanyForbidden) {
		t.Fatalf("employee list access: %v", err)
	}
	if err := repo.changeEmployee(ctx, company.ID, founder, employee, "company_accountant"); err != nil {
		t.Fatal(err)
	}
	members, err := repo.employees(ctx, company.ID, founder, 0)
	if err != nil || len(members) != 2 || members[1].Role != "company_accountant" {
		t.Fatalf("employee role: %v, %v", members, err)
	}
	configured := companyLimits{
		Monthly:     20000,
		Departments: []departmentLimit{{Name: "Пункт приёма", Monthly: 12000}},
		Employees:   []employeeLimit{{User: employee, Department: "Пункт приёма", Monthly: 8000}},
	}
	if err := repo.saveLimits(ctx, company.ID, founder, configured); err != nil {
		t.Fatal(err)
	}
	if err := repo.saveLimits(ctx, company.ID, founder, configured); !errors.Is(err, errLimitsConflict) {
		t.Fatalf("stale revision: %v", err)
	}
	got, err := repo.readLimits(ctx, company.ID, founder)
	if err != nil || got.Version != 1 || len(got.Employees) != 1 || got.Employees[0].User != employee {
		t.Fatalf("limits: %+v, %v", got, err)
	}
	if _, err := repo.readLimits(ctx, company.ID, outsider); !errors.Is(err, errCompanyHidden) {
		t.Fatalf("foreign limits: %v", err)
	}
	got.Employees[0].User = outsider
	if err := repo.saveLimits(ctx, company.ID, founder, got); !errors.Is(err, errCompanyHidden) {
		t.Fatalf("foreign employee limit: %v", err)
	}
	got, err = repo.readLimits(ctx, company.ID, founder)
	if err != nil || got.Version != 1 || len(got.Employees) != 1 || got.Employees[0].User != employee {
		t.Fatalf("failed update must roll back: %+v, %v", got, err)
	}
	if _, err := repo.usageOverview(ctx, company.ID, employee); !errors.Is(err, errCompanyForbidden) {
		t.Fatalf("accountant cannot use services: %v", err)
	}
	if err := repo.changeEmployee(ctx, company.ID, founder, employee, "company_user"); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.recordUsage(ctx, company.ID, outsider, "outside", usageCatalog[1], 1); !errors.Is(err, errCompanyHidden) {
		t.Fatalf("foreign operation: %v", err)
	}
	receipt, err := repo.recordUsage(ctx, company.ID, employee, "packaging", usageCatalog[1], 1)
	if err != nil || receipt.Charged != 8000 || receipt.Saved != 2000 {
		t.Fatalf("receipt: %+v, %v", receipt, err)
	}
	replay, err := repo.recordUsage(ctx, company.ID, employee, "packaging", usageCatalog[1], 1)
	if err != nil || replay != receipt {
		t.Fatalf("replay: %+v, %v", replay, err)
	}
	if _, err := repo.recordUsage(ctx, company.ID, employee, "packaging", usageCatalog[1], 2); !errors.Is(err, errUsageReplay) {
		t.Fatalf("different request with same key: %v", err)
	}
	if _, err := repo.recordUsage(ctx, company.ID, employee, "second", usageCatalog[1], 1); !errors.Is(err, errLimitExceeded) {
		t.Fatalf("employee limit: %v", err)
	}
	budget, err := repo.usageOverview(ctx, company.ID, employee)
	if err != nil || budget.Company != 12000 || budget.Department == nil || *budget.Department != 4000 ||
		budget.Employee == nil || *budget.Employee != 0 {
		t.Fatalf("remaining budget: %+v, %v", budget, err)
	}
	if _, err := repo.extraChoice(ctx, company.ID, outsider, ""); !errors.Is(err, errCompanyHidden) {
		t.Fatalf("foreign corporate choice: %v", err)
	}
	if _, err := repo.extraChoice(ctx, company.ID, employee, "packaging"); !errors.Is(err, errCompanyForbidden) {
		t.Fatalf("employee changed corporate choice: %v", err)
	}
	if state, err := repo.extraChoice(ctx, company.ID, founder, "packaging"); err != nil || state["selected"] != "packaging" {
		t.Fatalf("corporate choice: %v, %v", state, err)
	}

	results := make(chan error, 2)
	var group sync.WaitGroup
	for i := range 2 {
		group.Go(func() {
			_, err := repo.recordUsage(ctx, company.ID, founder, fmt.Sprintf("concurrent-%d", i), usageCatalog[1], 1)
			results <- err
		})
	}
	group.Wait()
	close(results)
	var accepted, declined int
	for err := range results {
		switch {
		case err == nil:
			accepted++
		case errors.Is(err, errLimitExceeded):
			declined++
		default:
			t.Fatal(err)
		}
	}
	if accepted != 1 || declined != 1 {
		t.Fatalf("company budget race: accepted %d, declined %d", accepted, declined)
	}
	if state, err := repo.extraChoice(ctx, company.ID, employee, ""); err != nil || state["remaining_minor"] != companyExtraCap-1500 {
		t.Fatalf("shared remaining discount: %v, %v", state, err)
	}
	if _, err := repo.extraChoice(ctx, company.ID, founder, "courier"); !errors.Is(err, errCompanyChoiceLocked) {
		t.Fatalf("changed corporate choice after use: %v", err)
	}

	otherCompany, err := repo.create(ctx, outsider, registration{Name: "Other corporate tenant", INN: "7707083893", KPP: "773601001"})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _, _ = pool.Exec(ctx, "DELETE FROM companies WHERE id=$1", otherCompany.ID) }()
	var bill invoice
	var report []reportRow
	var bearerToken string
	var keyID int64
	err = repo.staffTransaction(ctx, company.ID, founder, true, func(tx pgx.Tx) error {
		var err error
		bill, err = issueInvoice(ctx, tx, company.ID)
		if err != nil {
			return err
		}
		repeat, err := issueInvoice(ctx, tx, company.ID)
		if err != nil || repeat.ID != bill.ID {
			return fmt.Errorf("invoice reissue: %+v, %w", repeat, err)
		}
		if _, err := fetchInvoice(ctx, tx, otherCompany.ID, bill.ID); !errors.Is(err, errCompanyHidden) {
			return fmt.Errorf("foreign invoice: %w", err)
		}
		if _, err := payInvoice(ctx, tx, otherCompany.ID, bill.ID, "foreign-receipt"); !errors.Is(err, errCompanyHidden) {
			return fmt.Errorf("foreign invoice payment: %w", err)
		}
		bill, err = payInvoice(ctx, tx, company.ID, bill.ID, "receipt")
		if err != nil {
			return err
		}
		period, ok := reportPeriod("")
		if !ok {
			return errors.New("invalid default month")
		}
		report, err = reportRows(ctx, tx, company.ID, period, 0, 20)
		if err != nil {
			return err
		}
		keyID, bearerToken, err = createKey(ctx, tx, company.ID, "webhooks:read")
		return err
	})
	if err != nil || bill.Status != "paid" || bill.Amount != 149000 || len(report) != 2 {
		t.Fatalf("billing and report: %+v, %+v, %v", bill, report, err)
	}
	httpRoutes := Routes(apiPool)
	for _, tc := range []struct {
		name, method, path, body string
		user                     int64
		status                   int
	}{
		{"owner can read invoice", "GET", fmt.Sprintf("/companies/%d/invoices/%d/html", company.ID, bill.ID), "", founder, 200},
		{"foreign company path", "GET", fmt.Sprintf("/companies/%d/invoices/%d/html", company.ID, bill.ID), "", outsider, 404},
		{"foreign invoice ID in own company", "GET", fmt.Sprintf("/companies/%d/invoices/%d/html", otherCompany.ID, bill.ID), "", outsider, 404},
		{"employee cannot save limits", "PUT", fmt.Sprintf("/companies/%d/limits", company.ID), `{"monthly_minor":25000,"version":1,"departments":[],"employees":[]}`, employee, 403},
	} {
		t.Run(tc.name, func(t *testing.T) {
			token := rand.Text()
			digest := sha256.Sum256([]byte(token))
			if _, err := pool.Exec(ctx, "INSERT INTO sessions(token_hash,user_id,expires_at) VALUES($1,$2,now()+interval '1 day')", digest[:], tc.user); err != nil {
				t.Fatal(err)
			}
			r := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
			r.Header.Set("Content-Type", "application/json")
			r.Header.Set("X-CSRF-Token", "fixture")
			r.AddCookie(&http.Cookie{Name: "__Host-postpremium-session", Value: token})
			r.AddCookie(&http.Cookie{Name: "__Host-postpremium-csrf", Value: "fixture"})
			w := httptest.NewRecorder()
			httpRoutes.ServeHTTP(w, r)
			if w.Code != tc.status {
				t.Fatalf("status %d, want %d: %s", w.Code, tc.status, w.Body)
			}
			if tc.status != 200 {
				var response struct{ Error struct{ Code string } }
				wantCode := "company_resource_unavailable"
				if tc.status == 403 {
					wantCode = "forbidden"
				}
				if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil || response.Error.Code != wantCode {
					t.Fatalf("unexpected error: %s", w.Body)
				}
			}
		})
	}
	if limits, err := repo.readLimits(ctx, company.ID, founder); err != nil || limits.Version != got.Version || limits.Monthly != got.Monthly {
		t.Fatalf("denied request changed limits: %+v, %v", limits, err)
	}
	workbook, err := reportWorkbook(reportCells(report))
	if err != nil || len(workbook) < 4 || string(workbook[:2]) != "PK" {
		t.Fatalf("XLSX export: %v", err)
	}
	router := chi.NewRouter()
	partnerRoutes(router, repo)
	request := func(path string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodGet, "/v1/business"+path, nil)
		r.Header.Set("Authorization", "Bearer "+bearerToken)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, r)
		return w
	}
	if wrongScope := request("/invoices"); wrongScope.Code != 401 {
		t.Fatalf("unexpected access outside scope: %d", wrongScope.Code)
	}
	event := request("/webhook-events")
	signingKey := sha256.Sum256([]byte("postpremium-webhook-v1:" + bearerToken))
	if event.Code != 200 || event.Header().Get("X-Webhook-Signature") !=
		signature(base64.RawURLEncoding.EncodeToString(signingKey[:]), event.Header().Get("X-Webhook-Timestamp"), event.Body.Bytes()) {
		t.Fatalf("signed events: http %d, %s", event.Code, event.Body)
	}
	if _, err := apiPool.Exec(ctx, "UPDATE api_keys SET revoked_at=now() WHERE company_id=$1 AND id=$2", company.ID, keyID); err != nil {
		t.Fatal(err)
	}
	if revoked := request("/webhook-events"); revoked.Code != 401 {
		t.Fatalf("unexpected access with revoked key: %d", revoked.Code)
	}
	if err := repo.changeEmployee(ctx, company.ID, founder, employee, "company_accountant"); err != nil {
		t.Fatal(err)
	}
	employeeToken := rand.Text()
	employeeDigest := sha256.Sum256([]byte(employeeToken))
	if _, err := pool.Exec(ctx, "INSERT INTO sessions(token_hash,user_id,expires_at) VALUES($1,$2,now()+interval '1 day')", employeeDigest[:], employee); err != nil {
		t.Fatal(err)
	}
	checkFinance := func(want int) {
		t.Helper()
		for _, resource := range []string{"invoices", "reports"} {
			r := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/companies/%d/%s", company.ID, resource), nil)
			r.AddCookie(&http.Cookie{Name: "__Host-postpremium-session", Value: employeeToken})
			w := httptest.NewRecorder()
			httpRoutes.ServeHTTP(w, r)
			if w.Code != want {
				t.Fatalf("%s with employee session: got %d, want %d: %s", resource, w.Code, want, w.Body)
			}
		}
	}
	checkFinance(200)
	if err := repo.changeEmployee(ctx, company.ID, founder, employee, ""); err != nil {
		t.Fatal(err)
	}
	checkFinance(404)
	if _, err := repo.employees(ctx, company.ID, employee, 0); !errors.Is(err, errCompanyHidden) {
		t.Fatalf("disabled member access: %v", err)
	}

}
