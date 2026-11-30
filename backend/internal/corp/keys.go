package corp

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"postcode-challenge/backend/internal/auth"
)

type apiKey struct {
	ID      int64      `json:"id"`
	Scopes  []string   `json:"scopes"`
	Created time.Time  `json:"created_at"`
	Revoked *time.Time `json:"revoked_at"`
}

func createKey(ctx context.Context, tx pgx.Tx, company int64, scope string) (int64, string, error) {
	token := "pp_" + rand.Text()
	hash := sha256.Sum256([]byte(token))
	var id int64
	err := tx.QueryRow(ctx, "INSERT INTO api_keys(company_id,token_hash,scopes) VALUES($1,$2,$3) RETURNING id",
		company, hash[:], []string{scope}).Scan(&id)
	return id, token, err
}

func keyRoutes(r chi.Router, repo repository) {
	r.Get("/keys", func(w http.ResponseWriter, r *http.Request) {
		cursor, ok := optionalCursor(w, r)
		if !ok {
			return
		}
		company, _ := positiveID(chi.URLParam(r, "companyID"))
		var result []apiKey
		err := repo.staffTransaction(r.Context(), company, auth.CustomerID(r.Context()), true, func(tx pgx.Tx) error {
			rows, err := tx.Query(r.Context(), `SELECT id,scopes,created_at,revoked_at FROM api_keys
				WHERE company_id=$1 AND ($2=0 OR id<$2) ORDER BY id DESC LIMIT 20`, company, cursor)
			if err != nil {
				return err
			}
			result, err = pgx.CollectRows(rows, pgx.RowToStructByPos[apiKey])
			return err
		})
		staffResult(w, 200, result, err)
	})
	r.Post("/keys", func(w http.ResponseWriter, r *http.Request) {
		var input struct {
			Scope string `json:"scope"`
		}
		if !decodeStaff(w, r, &input) || input.Scope != "reports:read" && input.Scope != "invoices:read" && input.Scope != "webhooks:read" {
			fail(w, 400, "invalid_scope", "Select an API key scope")
			return
		}
		company, _ := positiveID(chi.URLParam(r, "companyID"))
		var id int64
		var token string
		err := repo.staffTransaction(r.Context(), company, auth.CustomerID(r.Context()), true, func(tx pgx.Tx) error {
			var err error
			id, token, err = createKey(r.Context(), tx, company, input.Scope)
			return err
		})
		staffResult(w, 201, map[string]any{"id": id, "token": token}, err)
	})
	r.Delete("/keys/{keyID}", func(w http.ResponseWriter, r *http.Request) {
		id, ok := positiveID(chi.URLParam(r, "keyID"))
		if !ok {
			fail(w, 400, "invalid_key", "Invalid key ID")
			return
		}
		company, _ := positiveID(chi.URLParam(r, "companyID"))
		err := repo.staffTransaction(r.Context(), company, auth.CustomerID(r.Context()), true, func(tx pgx.Tx) error {
			tag, err := tx.Exec(r.Context(), `UPDATE api_keys SET revoked_at=coalesce(revoked_at,now())
				WHERE company_id=$1 AND id=$2`, company, id)
			if err == nil && tag.RowsAffected() == 0 {
				return errCompanyHidden
			}
			return err
		})
		staffResult(w, 204, nil, err)
	})
}

func signature(secret, stamp string, body []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(stamp + "."))
	mac.Write(body)
	return "sha256=" + hex.EncodeToString(mac.Sum(nil))
}

func partnerRoutes(r chi.Router, repo repository) {
	allowKey := auth.NewKeyQuota(120, time.Minute)
	r.Route("/v1/business", func(r chi.Router) {
		r.Use(auth.LimitPublic(120, time.Minute))
		for path, scope := range map[string]string{"/invoices": "invoices:read", "/reports": "reports:read", "/webhook-events": "webhooks:read"} {
			r.Get(path, func(w http.ResponseWriter, r *http.Request) {
				token, bearer := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
				if !bearer || !strings.HasPrefix(token, "pp_") || len(token) < 29 || len(token) > 128 {
					fail(w, 401, "invalid_key", "Valid bearer key required")
					return
				}
				ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
				defer cancel()
				hash := sha256.Sum256([]byte(token))
				var company int64
				err := repo.pool.QueryRow(ctx, `SELECT company_id FROM api_keys WHERE token_hash=$1
					AND revoked_at IS NULL AND $2=ANY(scopes)`, hash[:], scope).Scan(&company)
				if errors.Is(err, pgx.ErrNoRows) {
					fail(w, 401, "invalid_key", "Valid bearer key required")
					return
				}
				if err != nil {
					staffResult(w, 200, nil, err)
					return
				}
				if !allowKey(hash) {
					fail(w, 429, "rate_limited", "Try again later")
					return
				}
				cursor, ok := optionalCursor(w, r)
				if !ok {
					return
				}
				period, ok := reportPeriod(r.URL.Query().Get("month"))
				offset := 0
				if raw := r.URL.Query().Get("offset"); raw != "" {
					var err error
					offset, err = strconv.Atoi(raw)
					ok = ok && err == nil && offset >= 0 && offset <= 100000
				}
				if !ok {
					fail(w, 400, "invalid_report", "Invalid month or offset")
					return
				}
				var result any
				err = repo.staffTransaction(ctx, company, 0, false, func(tx pgx.Tx) error {
					if scope == "reports:read" {
						result, err = reportRows(ctx, tx, company, period, offset, 20)
						return err
					}
					result, err = listInvoices(ctx, tx, company, cursor)
					return err
				})
				if err != nil || scope != "webhooks:read" {
					staffResult(w, 200, result, err)
					return
				}
				stamp := strconv.FormatInt(time.Now().Unix(), 10)
				body, err := json.Marshal(map[string]any{"type": "company.invoices.snapshot", "company_id": company, "invoices": result})
				if err != nil {
					staffResult(w, 200, nil, err)
					return
				}
				signingKey := sha256.Sum256([]byte("postpremium-webhook-v1:" + token))
				w.Header().Set("Content-Type", "application/json")
				w.Header().Set("X-Webhook-Timestamp", stamp)
				w.Header().Set("X-Webhook-Signature", signature(base64.RawURLEncoding.EncodeToString(signingKey[:]), stamp, body))
				_, _ = w.Write(body)
			})
		}
	})
}
