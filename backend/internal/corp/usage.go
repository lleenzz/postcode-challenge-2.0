package corp

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"net/http"
	"regexp"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"postcode-challenge/backend/internal/auth"
	"postcode-challenge/backend/internal/economy"
)

var errLimitExceeded = errors.New("corporate spending limit exceeded")
var errUsageReplay = errors.New("corporate request differs from original")
var usageKey = regexp.MustCompile(`^[A-Za-z0-9_.-]{1,128}$`)

type usageItem struct {
	Code  string `json:"code"`
	Name  string `json:"name"`
	Price int64  `json:"price_minor"`
	bonus string
}

const (
	usageShippingPrice  = 100000
	usagePackagingPrice = 10000
	usageShipmentPack   = "shipping_with_packaging"
)

var usageCatalog = []usageItem{
	{"shipping", "Отправление", usageShippingPrice, "shipping_discount"},
	{"packaging", "Упаковка", usagePackagingPrice, "packaging_discount"},
	{usageShipmentPack, "Отправление с упаковкой", usageShippingPrice + usagePackagingPrice, ""},
	{"courier", "Сбор партии курьером", 35000, "courier_discount"},
}

type usageInput struct {
	Service  string `json:"service"`
	Quantity int    `json:"quantity"`
}

type usageReceipt struct {
	ID      int64 `json:"id"`
	Charged int64 `json:"charged_minor"`
	Saved   int64 `json:"saved_minor"`
}

type usageBudget struct {
	Company    int64  `json:"company_remaining_minor"`
	Department *int64 `json:"department_remaining_minor"`
	Employee   *int64 `json:"employee_remaining_minor"`
	name       *string
}

const currentCompanyMonth = `occurred_at >= date_trunc('month',now(),'Europe/Moscow')`

func requireCorporateBuyer(ctx context.Context, tx pgx.Tx, company, actor int64) error {
	var role string
	err := tx.QueryRow(ctx, "SELECT role FROM company_members WHERE company_id=$1 AND user_id=$2", company, actor).Scan(&role)
	if errors.Is(err, pgx.ErrNoRows) {
		return errCompanyHidden
	}
	if err == nil && role == "company_accountant" {
		return errCompanyForbidden
	}
	return err
}

func companyBudget(ctx context.Context, tx pgx.Tx, company, actor int64) (usageBudget, error) {
	var budget usageBudget
	err := tx.QueryRow(ctx, `SELECT greatest(0,coalesce(p.monthly_minor,0)-spend.company_spent),e.department,
		CASE WHEN d.name IS NOT NULL THEN greatest(0,d.monthly_minor-spend.department_spent) END,
		CASE WHEN e.user_id IS NOT NULL THEN greatest(0,e.monthly_minor-spend.employee_spent) END
		FROM company_members m LEFT JOIN company_limit_pools p ON p.company_id=m.company_id
		LEFT JOIN company_employee_limits e ON e.company_id=m.company_id AND e.user_id=m.user_id
		LEFT JOIN company_departments d ON d.company_id=m.company_id AND d.name=e.department
		CROSS JOIN LATERAL (
			SELECT coalesce(sum(u.amount_minor),0)::bigint AS company_spent,
				coalesce(sum(u.amount_minor) FILTER (WHERE u.department=e.department),0)::bigint AS department_spent,
				coalesce(sum(u.amount_minor) FILTER (WHERE u.user_id=m.user_id),0)::bigint AS employee_spent
			FROM company_usage u WHERE u.company_id=m.company_id AND `+currentCompanyMonth+`
		) spend WHERE m.company_id=$1 AND m.user_id=$2`, company, actor).Scan(&budget.Company, &budget.name, &budget.Department, &budget.Employee)
	return budget, err
}

func (repo repository) usageOverview(ctx context.Context, company, actor int64) (usageBudget, error) {
	var budget usageBudget
	err := repo.staffTransaction(ctx, company, actor, false, func(tx pgx.Tx) error {
		if err := requireCorporateBuyer(ctx, tx, company, actor); err != nil {
			return err
		}
		var err error
		budget, err = companyBudget(ctx, tx, company, actor)
		return err
	})
	return budget, err
}

func (repo repository) recordUsage(ctx context.Context, company, actor int64, key string, item usageItem, quantity int) (usageReceipt, error) {
	var receipt usageReceipt
	err := repo.staffTransaction(ctx, company, actor, false, func(tx pgx.Tx) error {
		if err := requireCorporateBuyer(ctx, tx, company, actor); err != nil {
			return err
		}
		var same bool
		err := tx.QueryRow(ctx, `SELECT id,amount_minor,saved_minor,service=$4 AND quantity=$5
			FROM company_usage WHERE company_id=$1 AND user_id=$2 AND request_key=$3`,
			company, actor, key, item.Code, quantity).Scan(&receipt.ID, &receipt.Charged, &receipt.Saved, &same)
		if err == nil {
			if !same {
				return errUsageReplay
			}
			return nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		budget, err := companyBudget(ctx, tx, company, actor)
		if err != nil {
			return err
		}
		saved, extra, versioned, err := versionedUsageDiscount(ctx, tx, company, actor, key, item, quantity)
		if err != nil {
			return err
		}
		rules, decision := "tariff-versioned", "company_no_discount"
		if !versioned {
			rules = "demo-v1"
			saved, extra, decision, err = legacyUsageDiscount(ctx, tx, company, item, quantity)
			if err != nil {
				return err
			}
		} else if saved > 0 {
			decision = "company_discount"
		}
		receipt.Saved, receipt.Charged = saved, item.Price*int64(quantity)-saved
		if receipt.Charged > budget.Company || budget.Department != nil && receipt.Charged > *budget.Department ||
			budget.Employee != nil && receipt.Charged > *budget.Employee {
			return errLimitExceeded
		}
		return tx.QueryRow(ctx, `INSERT INTO company_usage(company_id,user_id,department,request_key,service,quantity,amount_minor,saved_minor,extra_saved_minor,decision_code,rules_version)
			VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11) RETURNING id`, company, actor, budget.name, key, item.Code, quantity, receipt.Charged, receipt.Saved, extra, decision, rules).Scan(&receipt.ID)
	})
	return receipt, err
}

func legacyUsageDiscount(ctx context.Context, tx pgx.Tx, company int64, item usageItem, quantity int) (int64, int64, string, error) {
	gross := item.Price * int64(quantity)
	var rate, remainingCap int64
	err := tx.QueryRow(ctx, `SELECT pb.discount_percent,greatest(0,pb.monthly_cap_kopecks-coalesce((
		SELECT sum(u.saved_minor-u.extra_saved_minor) FROM company_usage u WHERE u.company_id=$1 AND u.service=$3 AND u.rules_version IS DISTINCT FROM 'tariff-versioned' AND `+currentCompanyMonth+`
		),0))::bigint
		FROM plan_bonuses pb JOIN plans p ON p.id=pb.plan_id JOIN bonuses b ON b.id=pb.bonus_id
		WHERE p.code='business' AND p.enabled AND b.code=$2 AND pb.discount_percent IS NOT NULL
			AND pb.monthly_cap_kopecks IS NOT NULL`, company, item.bonus, item.Code).Scan(&rate, &remainingCap)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return 0, 0, "", err
	}
	saved := min(gross*rate/100, remainingCap)
	selected, spent, err := companyExtraUsage(ctx, tx, company)
	if err != nil {
		return 0, 0, "", err
	}
	var extra int64
	if selected == item.Code {
		extra = min(gross-saved, companyExtraFor(selected).Discount*int64(quantity), max(0, companyExtraCap-spent))
	}
	saved += extra
	decision := "company_discount"
	switch {
	case extra > 0 && saved > extra:
		decision = "company_both"
	case extra > 0:
		decision = "company_extra"
	case rate == 0:
		decision = "company_no_rule"
	case remainingCap == 0:
		decision = "company_cap"
	case saved == 0:
		decision = "company_no_discount"
	}
	return saved, extra, decision, nil
}

func versionedUsageDiscount(ctx context.Context, tx pgx.Tx, company, actor int64, key string, item usageItem, quantity int) (saved, extra int64, versioned bool, err error) {
	var scope economy.OperationScope
	var categories []string
	var covered bool
	err = tx.QueryRow(ctx, `
SELECT p.id, s.id, p.selected_categories, EXISTS (
	SELECT 1 FROM (
		SELECT user_id FROM company_members WHERE company_id=$1 AND role<>'company_accountant'
		ORDER BY created_at,user_id LIMIT greatest(v.seats,t.included_seats)
	) paid_members WHERE user_id=$2
)
FROM subscriptions s JOIN tariff_budget_periods p ON p.subscription_id=s.id
JOIN versioned_subscription_options v ON v.subscription_id=s.id
JOIN tariff_versions t ON (t.code,t.version)=(v.tariff_code,v.tariff_version)
WHERE s.company_id=$1 AND s.status='active' AND s.current_period_end>statement_timestamp()
  AND p.starts_at<=statement_timestamp() AND p.ends_at>statement_timestamp()
ORDER BY p.starts_at DESC, p.id DESC LIMIT 1`, company, actor).Scan(&scope.PeriodID, &scope.SubscriptionID, &categories, &covered)
	if errors.Is(err, pgx.ErrNoRows) {
		// A previously paid versioned tariff stays on versioned rules after expiry.
		// Failed checkouts have no paid period and do not change the discount path.
		err = tx.QueryRow(ctx, `
SELECT EXISTS (
	SELECT 1 FROM subscriptions s
	JOIN tariff_budget_periods p ON p.subscription_id=s.id
	WHERE s.company_id=$1
)`, company).Scan(&versioned)
		return 0, 0, versioned, err
	}
	if err != nil {
		return 0, 0, false, err
	}
	if !covered {
		return 0, 0, true, nil
	}
	digest := sha256.Sum256([]byte(key))
	service, price := item.Code, item.Price
	if item.Code == usageShipmentPack {
		service, price = "shipping", usageShippingPrice
	}
	for unit := range quantity {
		scope.Key = fmt.Sprintf("company:%d:%x:%d", actor, digest, unit)
		op, err := economy.CompleteInTx(ctx, tx, economy.Charge{
			OperationScope: scope, Service: service, Price: price, Categories: categories,
		})
		if err != nil {
			return 0, 0, true, err
		}
		saved += op.Discount.Kopecks
		if op.Discount.Budget == economy.Extra {
			extra += op.Discount.Kopecks
		}
		if item.Code == usageShipmentPack {
			scope.Key = fmt.Sprintf("company:%d:%x:%d", actor, digest, quantity+unit)
			packageOp, err := economy.CompleteInTx(ctx, tx, economy.Charge{
				OperationScope: scope, Service: "packaging", Price: usagePackagingPrice,
				Categories: categories, WithShipment: true,
			})
			if err != nil {
				return 0, 0, true, err
			}
			saved += packageOp.Discount.Kopecks
			if packageOp.Discount.Budget == economy.Extra {
				extra += packageOp.Discount.Kopecks
			}
		}
	}
	return saved, extra, true, nil
}

func usageRoutes(r chi.Router, repo repository) {
	r.Get("/usage", func(w http.ResponseWriter, r *http.Request) {
		company, _ := positiveID(chi.URLParam(r, "companyID"))
		budget, err := repo.usageOverview(r.Context(), company, auth.CustomerID(r.Context()))
		staffResult(w, 200, map[string]any{"budget": budget, "catalog": usageCatalog, "is_assumption": true}, err)
	})
	r.Post("/usage", func(w http.ResponseWriter, r *http.Request) {
		key := r.Header.Get("Idempotency-Key")
		var input usageInput
		if !usageKey.MatchString(key) || !decodeStaff(w, r, &input) || input.Quantity < 1 || input.Quantity > 10 {
			fail(w, 400, "invalid_usage", "Provide a service, quantity and Idempotency-Key")
			return
		}
		var item usageItem
		for _, candidate := range usageCatalog {
			if candidate.Code == input.Service {
				item = candidate
			}
		}
		if item.Code == "" {
			fail(w, 400, "invalid_usage", "Unknown service")
			return
		}
		company, _ := positiveID(chi.URLParam(r, "companyID"))
		receipt, err := repo.recordUsage(r.Context(), company, auth.CustomerID(r.Context()), key, item, input.Quantity)
		switch {
		case errors.Is(err, economy.ErrBudgetClosed):
			fail(w, 409, "budget_period_closed", "The paid period ended")
		case errors.Is(err, errLimitExceeded):
			fail(w, 409, "limit_exceeded", "Corporate spending limit exceeded")
		case errors.Is(err, errUsageReplay):
			fail(w, 409, "idempotency_key_reused", "Request differs from original")
		default:
			staffResult(w, 201, receipt, err)
		}
	})
}
