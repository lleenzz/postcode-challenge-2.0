package corp

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"postcode-challenge/backend/internal/auth"
)

const maxCompanyLimit int64 = 100_000_000

var errLimitsConflict = errors.New("company limits were updated")
var errInvalidLimits = errors.New("invalid company limits")

type companyLimits struct {
	Monthly     int64             `json:"monthly_minor"`
	Version     int64             `json:"version"`
	Departments []departmentLimit `json:"departments"`
	Employees   []employeeLimit   `json:"employees"`
}

type departmentLimit struct {
	Name    string `json:"name"`
	Monthly int64  `json:"monthly_minor"`
}

type employeeLimit struct {
	User       int64  `json:"user_id"`
	Department string `json:"department"`
	Monthly    int64  `json:"monthly_minor"`
}

func (limits *companyLimits) validate() bool {
	if limits.Monthly < 0 || limits.Monthly > maxCompanyLimit || limits.Version < 0 ||
		len(limits.Departments) > 50 || len(limits.Employees) > 100 {
		return false
	}
	departments := make(map[string]int64)
	for i, dept := range limits.Departments {
		name := strings.TrimSpace(dept.Name)
		_, exists := departments[name]
		if name == "" || utf8.RuneCountInString(name) > 80 || strings.ContainsFunc(name, unicode.IsControl) ||
			exists || dept.Monthly < 0 || dept.Monthly > limits.Monthly {
			return false
		}
		departments[name] = dept.Monthly
		limits.Departments[i].Name = name
	}
	users := make(map[int64]bool)
	for i, member := range limits.Employees {
		name := strings.TrimSpace(member.Department)
		cap := limits.Monthly
		if name != "" {
			var exists bool
			cap, exists = departments[name]
			if !exists {
				return false
			}
		}
		if member.User < 1 || users[member.User] || member.Monthly < 0 || member.Monthly > cap {
			return false
		}
		users[member.User] = true
		limits.Employees[i].Department = name
	}
	return true
}

func (repo repository) readLimits(ctx context.Context, company, actor int64) (companyLimits, error) {
	result := companyLimits{Departments: []departmentLimit{}, Employees: []employeeLimit{}}
	err := repo.staffTransaction(ctx, company, actor, true, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, "SELECT monthly_minor,version FROM company_limit_pools WHERE company_id=$1", company).Scan(&result.Monthly, &result.Version)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		depts, err := tx.Query(ctx, "SELECT name,monthly_minor FROM company_departments WHERE company_id=$1 ORDER BY name", company)
		if err != nil {
			return err
		}
		result.Departments, err = pgx.CollectRows(depts, pgx.RowToStructByPos[departmentLimit])
		if err != nil {
			return err
		}
		members, err := tx.Query(ctx, "SELECT user_id,coalesce(department,''),monthly_minor FROM company_employee_limits WHERE company_id=$1 ORDER BY user_id", company)
		if err != nil {
			return err
		}
		result.Employees, err = pgx.CollectRows(members, pgx.RowToStructByPos[employeeLimit])
		return err
	})
	return result, err
}

func (repo repository) saveLimits(ctx context.Context, company, actor int64, limits companyLimits) error {
	if !limits.validate() {
		return errInvalidLimits
	}
	return repo.staffTransaction(ctx, company, actor, true, func(tx pgx.Tx) error {
		var version int64
		err := tx.QueryRow(ctx, "SELECT version FROM company_limit_pools WHERE company_id=$1", company).Scan(&version)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		if version != limits.Version {
			return errLimitsConflict
		}
		if _, err := tx.Exec(ctx, `INSERT INTO company_limit_pools(company_id,monthly_minor) VALUES($1,$2)
			ON CONFLICT(company_id) DO UPDATE SET monthly_minor=excluded.monthly_minor,version=company_limit_pools.version+1`, company, limits.Monthly); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, "DELETE FROM company_employee_limits WHERE company_id=$1", company); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, "DELETE FROM company_departments WHERE company_id=$1", company); err != nil {
			return err
		}
		for _, dept := range limits.Departments {
			if _, err := tx.Exec(ctx, "INSERT INTO company_departments(company_id,name,monthly_minor) VALUES($1,$2,$3)", company, dept.Name, dept.Monthly); err != nil {
				return err
			}
		}
		for _, member := range limits.Employees {
			tag, err := tx.Exec(ctx, `INSERT INTO company_employee_limits(company_id,user_id,department,monthly_minor)
				SELECT company_id,user_id,nullif($3,''),$4 FROM company_members WHERE company_id=$1 AND user_id=$2`,
				company, member.User, member.Department, member.Monthly)
			if err != nil {
				return err
			}
			if tag.RowsAffected() != 1 {
				return errCompanyHidden
			}
		}
		return nil
	})
}

func limitRoutes(r chi.Router, repo repository) {
	r.Get("/limits", func(w http.ResponseWriter, r *http.Request) {
		company, _ := positiveID(chi.URLParam(r, "companyID"))
		limits, err := repo.readLimits(r.Context(), company, auth.CustomerID(r.Context()))
		staffResult(w, 200, limits, err)
	})
	r.Put("/limits", func(w http.ResponseWriter, r *http.Request) {
		var input struct {
			Monthly     *int64             `json:"monthly_minor"`
			Version     *int64             `json:"version"`
			Departments *[]departmentLimit `json:"departments"`
			Employees   *[]employeeLimit   `json:"employees"`
		}
		if !decodeCorporateBody(w, r, &input, 32768) || input.Monthly == nil || input.Version == nil ||
			input.Departments == nil || input.Employees == nil {
			fail(w, 400, "invalid_limits", "Invalid company limits")
			return
		}
		company, _ := positiveID(chi.URLParam(r, "companyID"))
		limits := companyLimits{Monthly: *input.Monthly, Version: *input.Version, Departments: *input.Departments, Employees: *input.Employees}
		err := repo.saveLimits(r.Context(), company, auth.CustomerID(r.Context()), limits)
		switch {
		case errors.Is(err, errInvalidLimits):
			fail(w, 400, "invalid_limits", "Invalid company limits")
		case errors.Is(err, errLimitsConflict):
			fail(w, 409, "limits_conflict", "Reload the company limits and retry")
		default:
			staffResult(w, 204, nil, err)
		}
	})
}
