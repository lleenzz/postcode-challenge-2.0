package corp

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"postcode-challenge/backend/internal/auth"
)

func webhookRoutes(r chi.Router, repo repository) {
	target, parseErr := url.Parse(os.Getenv("CORP_WEBHOOK_URL"))
	secret := os.Getenv("CORP_WEBHOOK_SECRET")
	configured := parseErr == nil && target.Scheme == "https" && target.Hostname() != "" &&
		target.User == nil && target.Fragment == "" && len(secret) >= 32
	client := &http.Client{
		Timeout:       2 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		Transport:     &http.Transport{},
	}
	r.Post("/invoices/{invoiceID}/webhook", func(w http.ResponseWriter, r *http.Request) {
		id, ok := positiveID(chi.URLParam(r, "invoiceID"))
		if !ok {
			fail(w, 400, "invalid_invoice", "Invalid invoice ID")
			return
		}
		company, _ := positiveID(chi.URLParam(r, "companyID"))
		var item invoice
		err := repo.staffTransaction(r.Context(), company, auth.CustomerID(r.Context()), true, func(tx pgx.Tx) error {
			var err error
			item, err = fetchInvoice(r.Context(), tx, company, id)
			return err
		})
		if err != nil {
			staffResult(w, 200, nil, err)
			return
		}
		if item.Status != "paid" || !configured {
			fail(w, 409, "webhook_unavailable", "Paid invoice and configured receiver required")
			return
		}
		eventID := fmt.Sprintf("company.%d.invoice.%d.paid", company, id)
		body, err := json.Marshal(map[string]any{
			"id": eventID, "type": "invoice.paid", "company_id": company, "invoice": item,
		})
		if err != nil {
			staffResult(w, 200, nil, err)
			return
		}
		req, err := http.NewRequestWithContext(r.Context(), http.MethodPost, target.String(), bytes.NewReader(body)) // #nosec G704 -- fixed HTTPS destination from operator config, never from the HTTP request.
		if err != nil {
			staffResult(w, 200, nil, err)
			return
		}
		stamp := strconv.FormatInt(time.Now().Unix(), 10)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Webhook-ID", eventID)
		req.Header.Set("X-Webhook-Timestamp", stamp)
		req.Header.Set("X-Webhook-Signature", signature(secret, stamp, body))
		response, err := client.Do(req) // #nosec G704 -- fixed configured receiver; redirects disabled.
		if err != nil {
			fail(w, 502, "webhook_delivery_failed", "Receiver did not accept the event")
			return
		}
		_ = response.Body.Close()
		if response.StatusCode < 200 || response.StatusCode >= 300 {
			fail(w, 502, "webhook_delivery_failed", "Receiver did not accept the event")
			return
		}
		w.WriteHeader(204)
	})
}
