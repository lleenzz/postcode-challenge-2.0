package corp

import (
	"context"
	"errors"
	"fmt"
	"html"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"postcode-challenge/backend/internal/auth"
)

type invoice struct {
	ID      int64      `json:"id"`
	Amount  int64      `json:"amount_minor"`
	Status  string     `json:"status"`
	Month   string     `json:"month"`
	Created time.Time  `json:"created_at"`
	Paid    *time.Time `json:"paid_at"`
	HasAct  bool       `json:"has_act"`
}

const invoiceColumns = `id,amount_kopecks,status,
	coalesce(to_char(billing_month,'YYYY-MM'),to_char(created_at AT TIME ZONE 'Europe/Moscow','YYYY-MM')),
	created_at,paid_at,subscription_id IS NOT NULL`

func requireFinance(ctx context.Context, tx pgx.Tx, company, user int64) error {
	var role string
	err := tx.QueryRow(ctx, "SELECT role FROM company_members WHERE company_id=$1 AND user_id=$2", company, user).Scan(&role)
	if errors.Is(err, pgx.ErrNoRows) {
		return errCompanyHidden
	}
	if err == nil && role != "company_admin" && role != "company_accountant" {
		return errCompanyForbidden
	}
	return err
}

func listInvoices(ctx context.Context, tx pgx.Tx, company, before int64) ([]invoice, error) {
	rows, err := tx.Query(ctx, "SELECT "+invoiceColumns+" FROM invoices WHERE company_id=$1 AND ($2=0 OR id<$2) ORDER BY id DESC LIMIT 20", company, before)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[invoice])
}

var errVersionedBilling = errors.New("company has a paid versioned tariff")

func requireLegacyBilling(ctx context.Context, tx pgx.Tx, company int64) error {
	var active bool
	err := tx.QueryRow(ctx, `SELECT EXISTS (
SELECT 1 FROM subscriptions s JOIN versioned_subscription_options v ON v.subscription_id=s.id
WHERE s.company_id=$1 AND s.status='active' AND s.current_period_end>now())`, company).Scan(&active)
	if err != nil {
		return fmt.Errorf("check company tariff before legacy billing: %w", err)
	}
	if active {
		return errVersionedBilling
	}
	return nil
}

func issueInvoice(ctx context.Context, tx pgx.Tx, company int64) (invoice, error) {
	if err := requireLegacyBilling(ctx, tx, company); err != nil {
		return invoice{}, err
	}
	// The first issue for the month freezes the employee count and tariff price.
	_, err := tx.Exec(ctx, `INSERT INTO invoices(company_id,amount_kopecks,status,billing_month)
		SELECT $1,p.price_kopecks+p.extra_seat_price_kopecks*greatest(0,m.seats-p.seats_included),
			'issued',date_trunc('month',now() AT TIME ZONE 'Europe/Moscow')::date
		FROM plans p CROSS JOIN (SELECT count(*) AS seats FROM company_members WHERE company_id=$1 AND role<>'company_accountant') m
		WHERE p.code='business' AND p.enabled ON CONFLICT(company_id,billing_month) DO NOTHING`, company)
	if err != nil {
		return invoice{}, err
	}
	return fetchInvoice(ctx, tx, company, 0)
}

func fetchInvoice(ctx context.Context, tx pgx.Tx, company, id int64) (invoice, error) {
	var out invoice
	err := tx.QueryRow(ctx, "SELECT "+invoiceColumns+` FROM invoices WHERE company_id=$1 AND
		(( $2<>0 AND id=$2) OR ($2=0 AND billing_month=date_trunc('month',now() AT TIME ZONE 'Europe/Moscow')::date))`,
		company, id).Scan(&out.ID, &out.Amount, &out.Status, &out.Month, &out.Created, &out.Paid, &out.HasAct)
	if errors.Is(err, pgx.ErrNoRows) {
		return out, errCompanyHidden
	}
	return out, err
}

func payInvoice(ctx context.Context, tx pgx.Tx, company, id int64, key string) (invoice, error) {
	var previous int64
	err := tx.QueryRow(ctx, "SELECT id FROM invoices WHERE company_id=$1 AND payment_key=$2", company, key).Scan(&previous)
	if err == nil && previous != id {
		return invoice{}, errUsageReplay
	}
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return invoice{}, err
	}
	if previous == 0 {
		if err := requireLegacyBilling(ctx, tx, company); err != nil {
			return invoice{}, err
		}
	}
	tag, err := tx.Exec(ctx, `UPDATE invoices SET status='paid',paid_at=now(),payment_key=$3
		WHERE company_id=$1 AND id=$2 AND status='issued'`, company, id, key)
	if err != nil {
		return invoice{}, err
	}
	out, err := fetchInvoice(ctx, tx, company, id)
	if err == nil && tag.RowsAffected() == 0 && previous == 0 {
		return invoice{}, errUsageReplay
	}
	return out, err
}

func financeTransaction(repo repository, r *http.Request, operation func(pgx.Tx, int64) error) error {
	company, _ := positiveID(chi.URLParam(r, "companyID"))
	actor := auth.CustomerID(r.Context())
	return repo.staffTransaction(r.Context(), company, actor, r.Method != http.MethodGet, func(tx pgx.Tx) error {
		if err := requireFinance(r.Context(), tx, company, actor); err != nil {
			return err
		}
		return operation(tx, company)
	})
}

func optionalCursor(w http.ResponseWriter, r *http.Request) (int64, bool) {
	raw := r.URL.Query().Get("before")
	if raw == "" {
		return 0, true
	}
	id, ok := positiveID(raw)
	if !ok {
		fail(w, 400, "invalid_cursor", "Invalid cursor")
	}
	return id, ok
}

func rejectVersionedBilling(w http.ResponseWriter, err error) bool {
	if errors.Is(err, errVersionedBilling) {
		fail(w, 409, "versioned_tariff_active", "Company already has a paid versioned tariff")
		return true
	}
	return false
}

func invoiceRoutes(r chi.Router, repo repository) {
	r.Get("/invoices", func(w http.ResponseWriter, r *http.Request) {
		before, ok := optionalCursor(w, r)
		if !ok {
			return
		}
		var rows []invoice
		err := financeTransaction(repo, r, func(tx pgx.Tx, company int64) error {
			var err error
			rows, err = listInvoices(r.Context(), tx, company, before)
			return err
		})
		staffResult(w, 200, rows, err)
	})
	r.Post("/invoices", func(w http.ResponseWriter, r *http.Request) {
		var out invoice
		err := financeTransaction(repo, r, func(tx pgx.Tx, company int64) error {
			var err error
			out, err = issueInvoice(r.Context(), tx, company)
			return err
		})
		if rejectVersionedBilling(w, err) {
			return
		}
		staffResult(w, 201, out, err)
	})
	r.Post("/invoices/{invoiceID}/pay", func(w http.ResponseWriter, r *http.Request) {
		id, ok := positiveID(chi.URLParam(r, "invoiceID"))
		key := r.Header.Get("Idempotency-Key")
		if !ok || !usageKey.MatchString(key) {
			fail(w, 400, "invalid_invoice", "Provide an invoice ID and Idempotency-Key")
			return
		}
		var out invoice
		err := financeTransaction(repo, r, func(tx pgx.Tx, company int64) error {
			var err error
			out, err = payInvoice(r.Context(), tx, company, id, key)
			return err
		})
		if rejectVersionedBilling(w, err) {
			return
		}
		if errors.Is(err, errUsageReplay) {
			fail(w, 409, "idempotency_key_reused", "Request differs from original")
			return
		}
		staffResult(w, 200, out, err)
	})
	r.Get("/invoices/{invoiceID}/html", invoiceDocument(repo, false))
	r.Get("/invoices/{invoiceID}/act", invoiceDocument(repo, true))
}

func invoiceDocument(repo repository, act bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := positiveID(chi.URLParam(r, "invoiceID"))
		if !ok {
			fail(w, 400, "invalid_invoice", "Invalid invoice ID")
			return
		}
		var out invoice
		var name string
		err := financeTransaction(repo, r, func(tx pgx.Tx, company int64) error {
			var err error
			out, err = fetchInvoice(r.Context(), tx, company, id)
			if err != nil {
				return err
			}
			if act && !out.HasAct {
				return errCompanyHidden
			}
			return tx.QueryRow(r.Context(), "SELECT name FROM companies WHERE id=$1", company).Scan(&name)
		})
		if err != nil {
			staffResult(w, 200, nil, err)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		status := "Выставлен"
		title := "Счёт"
		if out.Status == "paid" {
			status = "Оплачен (имитация)"
		}
		if act {
			title = "Акт оказания услуг"
			status = "Доступ к тарифу предоставлен"
		}
		_, _ = fmt.Fprintf(w, `<!doctype html><html lang="ru"><meta charset="utf-8"><title>%s №%d</title>
		<main><h1>%s №%d</h1><p>Компания: %s</p><p>Тариф «Бизнес» · %s</p>
		<p>Сумма: %d,%02d ₽</p><p>%s</p><p>Демонстрационный документ. Оплата имитируется.</p></main></html>`,
			title, out.ID, title, out.ID, html.EscapeString(name), html.EscapeString(out.Month), out.Amount/100, out.Amount%100, status)
	}
}
