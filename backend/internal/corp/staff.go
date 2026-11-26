package corp

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/mail"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"postcode-challenge/backend/internal/auth"
)

var errCompanyHidden = errors.New("company or member unavailable")
var errCompanyForbidden = errors.New("company administration required")
var errSelfChange = errors.New("cannot change own company membership")

type employee struct {
	ID    int64  `json:"id"`
	Email string `json:"email"`
	Role  string `json:"role"`
}

func validStaffRole(role string) bool {
	return role == "company_user" || role == "company_accountant" || role == "company_admin"
}

func (repo repository) staffTransaction(ctx context.Context, company, actor int64, admin bool, operation func(pgx.Tx) error) error {
	tx, err := repo.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(-$1::bigint)", company); err != nil {
		return err
	}
	if admin {
		var role string
		err := tx.QueryRow(ctx, "SELECT role FROM company_members WHERE company_id=$1 AND user_id=$2", company, actor).Scan(&role)
		if errors.Is(err, pgx.ErrNoRows) {
			return errCompanyHidden
		}
		if err != nil {
			return err
		}
		if role != "company_admin" {
			return errCompanyForbidden
		}
	}
	if err := operation(tx); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (repo repository) employees(ctx context.Context, company, actor, after int64) ([]employee, error) {
	var result []employee
	err := repo.staffTransaction(ctx, company, actor, true, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `SELECT m.user_id,u.email,m.role FROM company_members m JOIN users u ON u.id=m.user_id
			WHERE m.company_id=$1 AND m.user_id>$2 ORDER BY m.user_id LIMIT 20`, company, after)
		if err == nil {
			result, err = pgx.CollectRows(rows, pgx.RowToStructByPos[employee])
		}
		return err
	})
	return result, err
}

func (repo repository) invite(ctx context.Context, company, actor int64, email, role string) (string, error) {
	token := rand.Text()
	digest := sha256.Sum256([]byte(token))
	recipient := sha256.Sum256([]byte(email))
	err := repo.staffTransaction(ctx, company, actor, true, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `INSERT INTO company_invites(company_id,token_hash,email_hash,role,expires_at)
			VALUES($1,$2,$3,$4,now()+interval '7 days')`, company, digest[:], recipient[:], role)
		return err
	})
	if err != nil {
		return "", err
	}
	return token, nil
}

func (repo repository) acceptInvite(ctx context.Context, company, actor int64, token string) error {
	digest := sha256.Sum256([]byte(token))
	return repo.staffTransaction(ctx, company, actor, false, func(tx pgx.Tx) error {
		var email string
		if err := tx.QueryRow(ctx, "SELECT email FROM users WHERE id=$1", actor).Scan(&email); err != nil {
			return err
		}
		recipient := sha256.Sum256([]byte(email))
		var role string
		err := tx.QueryRow(ctx, `DELETE FROM company_invites WHERE company_id=$1 AND token_hash=$2 AND email_hash=$3
			AND expires_at>now() RETURNING role`, company, digest[:], recipient[:]).Scan(&role)
		if errors.Is(err, pgx.ErrNoRows) {
			return errCompanyHidden
		}
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `INSERT INTO company_members(company_id,user_id,role) VALUES($1,$2,$3)
			ON CONFLICT(company_id,user_id) DO NOTHING`, company, actor, role)
		return err
	})
}

func (repo repository) changeEmployee(ctx context.Context, company, actor, employeeID int64, role string) error {
	return repo.staffTransaction(ctx, company, actor, true, func(tx pgx.Tx) error {
		if actor == employeeID {
			return errSelfChange
		}
		var query string
		args := []any{company, employeeID}
		if role == "" {
			query = "DELETE FROM company_members WHERE company_id=$1 AND user_id=$2"
		} else {
			query = "UPDATE company_members SET role=$3 WHERE company_id=$1 AND user_id=$2"
			args = append(args, role)
		}
		tag, err := tx.Exec(ctx, query, args...)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return errCompanyHidden
		}
		if role == "" {
			_, err = tx.Exec(ctx, "UPDATE company_limit_pools SET version=version+1 WHERE company_id=$1", company)
		}
		return err
	})
}

func decodeStaff(w http.ResponseWriter, r *http.Request, value any) bool {
	return decodeCorporateBody(w, r, value, 4096)
}

func decodeCorporateBody(w http.ResponseWriter, r *http.Request, value any, limit int64) bool {
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, limit))
	d.DisallowUnknownFields()
	return d.Decode(value) == nil && d.Decode(new(any)) == io.EOF
}

func staffResult(w http.ResponseWriter, status int, value any, err error) {
	switch {
	case errors.Is(err, errCompanyHidden):
		fail(w, 404, "company_resource_unavailable", "Company resource unavailable")
	case errors.Is(err, errCompanyForbidden):
		fail(w, 403, "forbidden", "Company administration required")
	case errors.Is(err, errSelfChange):
		fail(w, 409, "self_membership", "Cannot modify own membership")
	case err != nil:
		fail(w, 500, "internal_error", "Internal server error")
	case status == 204:
		w.WriteHeader(status)
	default:
		respond(w, status, value)
	}
}

func positiveID(text string) (int64, bool) {
	id, err := strconv.ParseInt(text, 10, 64)
	return id, err == nil && id > 0
}

func staffRoutes(router chi.Router, repo repository) {
	router.Route("/companies/{companyID}", func(r chi.Router) {
		r.Use(func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if _, ok := positiveID(chi.URLParam(r, "companyID")); !ok {
					fail(w, 400, "invalid_company", "Invalid company ID")
					return
				}
				ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
				defer cancel()
				next.ServeHTTP(w, r.WithContext(ctx))
			})
		})
		limitRoutes(r, repo)
		usageRoutes(r, repo)
		companyExtraRoutes(r, repo)
		invoiceRoutes(r, repo)
		reportRoutes(r, repo)
		keyRoutes(r, repo)
		webhookRoutes(r, repo)
		r.Get("/employees", func(w http.ResponseWriter, r *http.Request) {
			company, _ := positiveID(chi.URLParam(r, "companyID"))
			var after int64
			if value := r.URL.Query().Get("after"); value != "" {
				var ok bool
				after, ok = positiveID(value)
				if !ok {
					fail(w, 400, "invalid_cursor", "Invalid cursor")
					return
				}
			}
			result, err := repo.employees(r.Context(), company, auth.CustomerID(r.Context()), after)
			staffResult(w, 200, result, err)
		})
		r.Post("/invites", func(w http.ResponseWriter, r *http.Request) {
			var input struct{ Email, Role string }
			if !decodeStaff(w, r, &input) {
				fail(w, 400, "invalid_invite", "Invalid invitation")
				return
			}
			email := strings.ToLower(strings.TrimSpace(input.Email))
			parsed, err := mail.ParseAddress(email)
			if err != nil || parsed.Address != email || len(email) > 254 || !validStaffRole(input.Role) {
				fail(w, 400, "invalid_invite", "Invalid invitation")
				return
			}
			company, _ := positiveID(chi.URLParam(r, "companyID"))
			token, err := repo.invite(r.Context(), company, auth.CustomerID(r.Context()), email, input.Role)
			staffResult(w, 201, map[string]string{"token": token}, err)
		})
		r.Post("/invites/accept", func(w http.ResponseWriter, r *http.Request) {
			var input struct{ Token string }
			if !decodeStaff(w, r, &input) || len(input.Token) < 26 || len(input.Token) > 128 {
				fail(w, 400, "invalid_invite", "Invalid invitation")
				return
			}
			company, _ := positiveID(chi.URLParam(r, "companyID"))
			staffResult(w, 204, nil, repo.acceptInvite(r.Context(), company, auth.CustomerID(r.Context()), input.Token))
		})
		for _, method := range []string{http.MethodPatch, http.MethodDelete} {
			r.MethodFunc(method, "/employees/{employeeID}", func(w http.ResponseWriter, r *http.Request) {
				employee, ok := positiveID(chi.URLParam(r, "employeeID"))
				var input struct{ Role string }
				if !ok || method == http.MethodPatch && (!decodeStaff(w, r, &input) || !validStaffRole(input.Role)) {
					fail(w, 400, "invalid_member", "Invalid employee or role")
					return
				}
				company, _ := positiveID(chi.URLParam(r, "companyID"))
				staffResult(w, 204, nil, repo.changeEmployee(r.Context(), company, auth.CustomerID(r.Context()), employee, input.Role))
			})
		}
	})
}
