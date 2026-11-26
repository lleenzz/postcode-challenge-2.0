package corp

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ConsultationFacts struct {
	Role, Decision, Version, InvoiceStatus string
	Operations, Charged, Saved, InvoiceID  int64
	CompanyRemaining, EmployeeRemaining    *int64
	Allowed, Found                         bool
}

func Consultation(ctx context.Context, pool *pgxpool.Pool, company, actor int64, topic, month string, operation int64) (ConsultationFacts, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	var result ConsultationFacts
	repo := repository{pool: pool}
	err := repo.staffTransaction(ctx, company, actor, false, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, "SELECT role FROM company_members WHERE company_id=$1 AND user_id=$2", company, actor).Scan(&result.Role)
		if err != nil {
			return err
		}
		finance := result.Role == "company_admin" || result.Role == "company_accountant"
		buyer := result.Role == "company_admin" || result.Role == "company_user"
		switch topic {
		case "limits":
			if !buyer {
				return nil
			}
			result.Allowed = true
			budget, err := companyBudget(ctx, tx, company, actor)
			if result.Role == "company_admin" {
				result.CompanyRemaining = &budget.Company
			}
			result.EmployeeRemaining = budget.Employee
			return err
		case "invoices":
			if !finance {
				return nil
			}
			result.Allowed = true
			err := tx.QueryRow(ctx, `SELECT id,amount_kopecks,status FROM invoices
				WHERE company_id=$1 AND (($3=0 AND billing_month=$2::date) OR ($3<>0 AND id=$3)) LIMIT 1`, company, month+"-01", operation).
				Scan(&result.InvoiceID, &result.Charged, &result.InvoiceStatus)
			result.Found = err == nil
			return err
		case "report", "operations":
			if topic == "operations" && !buyer || topic == "report" && !finance && !buyer || operation > 0 && !buyer {
				return nil
			}
			result.Allowed = true
			own := result.Role == "company_user" || topic == "operations"
			if operation > 0 {
				err := tx.QueryRow(ctx, `SELECT amount_minor,saved_minor,coalesce(decision_code,''),coalesce(rules_version,'')
					FROM company_usage WHERE company_id=$1 AND id=$2 AND (NOT $3 OR user_id=$4)`,
					company, operation, own, actor).Scan(&result.Charged, &result.Saved, &result.Decision, &result.Version)
				result.Found = err == nil
				return err
			}
			period, ok := reportPeriod(month)
			if !ok {
				return nil
			}
			result.Found = true
			return reportTotals(ctx, tx, company, period, own, actor, &result)
		default:
			result.Allowed = true
			return nil
		}
	})
	if errors.Is(err, pgx.ErrNoRows) {
		err = nil
	}
	return result, err
}
