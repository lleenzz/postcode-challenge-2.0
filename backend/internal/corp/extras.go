package corp

import (
	"context"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"postcode-challenge/backend/internal/auth"
)

const companyChoiceMonth = "date_trunc('month', now() AT TIME ZONE 'Europe/Moscow')::date"
const companyExtraCap int64 = 20000

var errCompanyChoiceLocked = errors.New("the corporate extra was already used this month")

type companyExtraOption struct {
	Code     string `json:"code"`
	Name     string `json:"name"`
	Discount int64  `json:"discount_minor"`
}

var companyExtraOptions = []companyExtraOption{
	{"packaging", "Упаковка", 1500},
	{"courier", "Сбор партии курьером", 5000},
}

func companyExtraFor(code string) companyExtraOption {
	for _, option := range companyExtraOptions {
		if option.Code == code {
			return option
		}
	}
	return companyExtraOption{}
}

func companyExtraUsage(ctx context.Context, tx pgx.Tx, company int64) (string, int64, error) {
	var selected string
	var spent int64
	err := tx.QueryRow(ctx, `SELECT coalesce((SELECT service FROM company_extra_choices
		WHERE company_id=$1 AND month_start=`+companyChoiceMonth+`),''),
		(SELECT coalesce(sum(extra_saved_minor),0)::bigint FROM company_usage WHERE company_id=$1 AND rules_version IS DISTINCT FROM 'tariff-versioned' AND `+currentCompanyMonth+`)`,
		company).Scan(&selected, &spent)
	return selected, spent, err
}

func (repo repository) extraChoice(ctx context.Context, company, actor int64, choice string) (map[string]any, error) {
	var state map[string]any
	err := repo.staffTransaction(ctx, company, actor, choice != "", func(tx pgx.Tx) error {
		var role string
		err := tx.QueryRow(ctx, "SELECT role FROM company_members WHERE company_id=$1 AND user_id=$2", company, actor).Scan(&role)
		if errors.Is(err, pgx.ErrNoRows) {
			return errCompanyHidden
		}
		if err != nil {
			return err
		}
		selected, spent, err := companyExtraUsage(ctx, tx, company)
		if err != nil {
			return err
		}
		if choice != "" && selected != choice {
			if spent > 0 {
				return errCompanyChoiceLocked
			}
			if _, err = tx.Exec(ctx, "DELETE FROM company_extra_choices WHERE company_id=$1 AND month_start="+companyChoiceMonth, company); err != nil {
				return err
			}
			if _, err = tx.Exec(ctx, "INSERT INTO company_extra_choices(company_id,month_start,service) VALUES($1,"+companyChoiceMonth+",$2)", company, choice); err != nil {
				return err
			}
			selected = choice
		}
		state = map[string]any{"options": companyExtraOptions, "selected": selected, "remaining_minor": companyExtraCap - spent,
			"can_choose": role == "company_admin" && spent == 0, "is_assumption": true}
		return nil
	})
	return state, err
}

func companyExtraRoutes(r chi.Router, repo repository) {
	for _, method := range []string{http.MethodGet, http.MethodPost} {
		r.MethodFunc(method, "/extra-choice", func(w http.ResponseWriter, r *http.Request) {
			var input struct {
				Service string `json:"service"`
			}
			if method == http.MethodPost && (!decodeStaff(w, r, &input) || companyExtraFor(input.Service).Code == "") {
				fail(w, 400, "invalid_choice", "Choose an available service")
				return
			}
			company, _ := positiveID(chi.URLParam(r, "companyID"))
			state, err := repo.extraChoice(r.Context(), company, auth.CustomerID(r.Context()), input.Service)
			if errors.Is(err, errCompanyChoiceLocked) {
				fail(w, 409, "choice_locked", "An extra discount was already used this month")
				return
			}
			staffResult(w, 200, state, err)
		})
	}
}
