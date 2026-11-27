package subscription

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"postcode-challenge/backend/internal/economy"
	"postcode-challenge/backend/internal/payment"
)

const VersionedTerms = "tariff-30days-v1"
const CheckoutConsentVersion = "tariff-checkout-privacy-v1"

type versionedPurchase struct {
	Plan                string   `json:"plan_code"`
	Version             int      `json:"tariff_version"`
	Seats               int      `json:"seats"`
	Categories          []string `json:"categories"`
	Company             int64    `json:"company_id,omitempty"`
	Token               string   `json:"payment_token"`
	Accepted            bool     `json:"terms_accepted"`
	Terms               string   `json:"terms_version"`
	PersonalDataConsent bool     `json:"personal_data_consent"`
	ConsentVersion      string   `json:"consent_version"`
	Price               int64    `json:"confirmed_price_minor"`
}

func (s *Service) checkoutVersioned(ctx context.Context, user int64, key string, p versionedPurchase) (Result, error) {
	if !p.Accepted || p.Terms != VersionedTerms || p.Price <= 0 {
		return failure(400, "TERMS_NOT_ACCEPTED", "Confirm the current terms and price"), nil
	}
	if !p.PersonalDataConsent || p.ConsentVersion != CheckoutConsentVersion {
		return failure(400, "PERSONAL_DATA_CONSENT_REQUIRED", "Accept the current checkout personal data terms"), nil
	}
	if p.Company < 0 || !payment.ValidToken(p.Token) || (p.Company > 0 && p.Token != "tok_success" && p.Token != "tok_fail_card_declined") {
		return failure(400, "INVALID_REQUEST", "Invalid company or mock payment token"), nil
	}
	data, err := json.Marshal(p)
	if err != nil {
		return Result{}, err
	}
	hash := sha256.Sum256(append([]byte("versioned-checkout:"), data...))
	return s.run(ctx, user, func(ctx context.Context, tx pgx.Tx, now time.Time) (Result, error) {
		if p.Company > 0 {
			if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(-$1::bigint)", p.Company); err != nil {
				return Result{}, err
			}
			var allowed bool
			if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM company_members
WHERE company_id=$1 AND user_id=$2 AND role='company_admin')`, p.Company, user).Scan(&allowed); err != nil {
				return Result{}, err
			}
			if !allowed {
				return failure(404, "COMPANY_NOT_FOUND", "Company not found"), nil
			}
		}
		var stored Result
		var same bool
		err := tx.QueryRow(ctx, `SELECT request_hash=$3,http_status,response FROM subscription_requests
WHERE user_id=$1 AND key=$2`, user, key, hash[:]).Scan(&same, &stored.Code, &stored.Body)
		if err == nil {
			if !same {
				return failure(409, "IDEMPOTENCY_KEY_REUSED", "Request differs from original"), nil
			}
			return stored, nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return Result{}, err
		}
		options, rejection, err := validateVersionedCheckout(ctx, tx, user, now, p)
		if err != nil || rejection.Code != 0 {
			return rejection, err
		}
		return s.payVersionedCheckout(ctx, tx, now, user, key, p, options, hash[:])
	})
}

func validateVersionedCheckout(ctx context.Context, tx pgx.Tx, user int64, now time.Time, p versionedPurchase) (economy.PeriodOptions, Result, error) {
	options := economy.PeriodOptions{StartsAt: now, TariffCode: p.Plan, TariffVersion: p.Version,
		Seats: p.Seats, ConfirmedPrice: p.Price, Categories: p.Categories}
	var busy, current bool
	var members int
	err := tx.QueryRow(ctx, `
SELECT EXISTS (SELECT 1 FROM subscriptions WHERE
           ((($2::bigint)=0 AND user_id=$1) OR (($2::bigint)<>0 AND company_id=$2))
           AND (awaiting_payment
                OR ($2=0 AND status IN ('active','paused','trial'))
                OR ($2<>0 AND status IN ('active','paused','trial','cancelled')
                    AND (current_period_end IS NULL OR current_period_end>$3))))
       OR EXISTS (SELECT 1 FROM invoices WHERE company_id=$2 AND status='paid'
                  AND billing_month=date_trunc('month', $3::timestamptz AT TIME ZONE 'Europe/Moscow')::date),
       COALESCE((SELECT max(version)=$5 FROM tariff_versions WHERE code=$4), false),
       (SELECT count(*) FROM company_members WHERE company_id=$2 AND role<>'company_accountant')`,
		user, p.Company, now, p.Plan, p.Version).Scan(&busy, &current, &members)
	if err != nil {
		return options, Result{}, err
	}
	switch {
	case busy:
		return options, failure(409, "SUBSCRIPTION_ALREADY_EXISTS", "Subscription already exists"), nil
	case !current || p.Seats < members:
		return options, failure(409, "OFFER_UNAVAILABLE", "Refresh the tariff or seat count"), nil
	}
	_, err = economy.ValidatePeriodOffer(ctx, tx, options, p.Company > 0)
	if errors.Is(err, economy.ErrInvalidPeriod) {
		return options, failure(400, "INVALID_TARIFF_OPTIONS", "Check price, categories and seat count"), nil
	}
	return options, Result{}, err
}

func (s *Service) payVersionedCheckout(ctx context.Context, tx pgx.Tx, now time.Time, user int64, key string, p versionedPurchase, options economy.PeriodOptions, hash []byte) (Result, error) {
	var sub subscription
	sub.Plan, sub.Price, sub.Version = p.Plan, p.Price, p.Version
	err := tx.QueryRow(ctx, `
INSERT INTO subscriptions(user_id,company_id,plan_id,status,price_minor_snapshot,created_at)
SELECT CASE WHEN ($2::bigint)=0 THEN $1::bigint END, nullif($2::bigint,0), id, 'expired', $3, $4
FROM plans WHERE code='tariff-versioned' RETURNING id,plan_id`, user, p.Company, p.Price, now).Scan(&sub.ID, &sub.PlanID)
	if err != nil {
		return Result{}, fmt.Errorf("create versioned subscription: %w", err)
	}
	options.SubscriptionID = sub.ID
	if err := tx.QueryRow(ctx, "SELECT name FROM tariff_versions WHERE code=$1 AND version=$2",
		p.Plan, p.Version).Scan(&sub.TariffName); err != nil {
		return Result{}, err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO versioned_subscription_options
(subscription_id,tariff_code,tariff_version,seats,categories,mock_token) VALUES($1,$2,$3,$4,$5,$6)`,
		sub.ID, p.Plan, p.Version, p.Seats, p.Categories, p.Token); err != nil {
		return Result{}, err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO consents(user_id,purpose,version,granted_at)
VALUES($1,'subscription_terms',$2,$4),($1,'subscription_checkout_personal_data',$3,$4)
ON CONFLICT(user_id,purpose,version) DO NOTHING`, user, p.Terms, p.ConsentVersion, now); err != nil {
		return Result{}, err
	}

	paymentResult := s.Gateway(1).Charge(ctx, p.Price, "RUB", p.Token, key)
	var result Result
	switch paymentResult.Status {
	case "success":
		period, err := economy.OpenPaidPeriodInTx(ctx, tx, options)
		if err != nil {
			return Result{}, err
		}
		sub.Start, sub.End = &period.StartsAt, &period.EndsAt
		if p.Company > 0 {
			sub.Status = "active"
			_, err = tx.Exec(ctx, `UPDATE subscriptions SET status='active',period_start=$2,current_period_end=$3
WHERE id=$1 AND company_id=$4`, sub.ID, sub.Start, sub.End, p.Company)
		} else {
			err = s.transition(ctx, tx, user, &sub, "active", "subscribe", "user", now)
		}
		if err != nil {
			return Result{}, err
		}
		view := sub.view()
		if p.Company > 0 {
			if _, err := tx.Exec(ctx, `INSERT INTO invoices(company_id,subscription_id,amount_kopecks,status,created_at,paid_at)
				VALUES($1,$2,$3,'paid',$4,$4)`, p.Company, sub.ID, p.Price, now); err != nil {
				return Result{}, fmt.Errorf("record paid business invoice: %w", err)
			}
			view["auto_renew"], view["available_actions"] = false, []string{}
		}
		result = reply(201, view)
	case "pending":
		if p.Company > 0 {
			return Result{}, errors.New("unexpected pending corporate mock payment")
		}
		if s.Attribute != nil {
			if err := s.Attribute(ctx, tx, user); err != nil {
				return Result{}, err
			}
		}
		sub.Pending = true
		if _, err := tx.Exec(ctx, "UPDATE subscriptions SET awaiting_payment=true WHERE id=$1 AND user_id=$2", sub.ID, user); err != nil {
			return Result{}, err
		}
		result = reply(202, sub.view())
	default:
		result = failure(402, "PAYMENT_FAILED", paymentResult.Decline)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO payments_mock(subscription_id,user_id,idempotency_key,amount_kopecks,
price_minor_snapshot,status,decline_code,request_hash,response_snapshot,created_at)
VALUES($1,$2,$3,$4,$4,$5,nullif($6,''),$7,$8,$9)`, sub.ID, user, key, p.Price, paymentResult.Status,
		paymentResult.Decline, hash, result.Body, now); err != nil {
		return Result{}, err
	}
	_, err = tx.Exec(ctx, "INSERT INTO subscription_requests(user_id,key,request_hash,http_status,response) VALUES($1,$2,$3,$4,$5)",
		user, key, hash, result.Code, result.Body)
	return result, err
}

func versionedOptions(ctx context.Context, tx pgx.Tx, sub subscription) (economy.PeriodOptions, string, error) {
	input := economy.PeriodOptions{SubscriptionID: sub.ID, TariffCode: sub.Plan, TariffVersion: sub.Version, ConfirmedPrice: sub.Price}
	var token string
	err := tx.QueryRow(ctx, `SELECT seats,coalesce(next_categories,categories),mock_token FROM versioned_subscription_options WHERE subscription_id=$1`,
		sub.ID).Scan(&input.Seats, &input.Categories, &token)
	return input, token, err
}

func (s *Service) companyTariff(ctx context.Context, user, company int64) (Result, error) {
	ctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	var sub subscription
	var seats int
	err := s.Pool.QueryRow(ctx, `
SELECT s.id,s.price_minor_snapshot,s.period_start,s.current_period_end,t.code,t.version,t.name,greatest(v.seats,t.included_seats)
FROM subscriptions s JOIN versioned_subscription_options v ON s.id=v.subscription_id
JOIN tariff_versions t ON (t.code,t.version)=(v.tariff_code,v.tariff_version)
WHERE s.company_id=$1 AND s.status='active' AND s.current_period_end>$3
  AND EXISTS (SELECT 1 FROM company_members WHERE company_id=$1 AND user_id=$2 AND role='company_admin')
ORDER BY s.current_period_end DESC LIMIT 1`, company, user, s.Now().UTC()).
		Scan(&sub.ID, &sub.Price, &sub.Start, &sub.End, &sub.Plan, &sub.Version, &sub.TariffName, &seats)
	if errors.Is(err, pgx.ErrNoRows) {
		return failure(404, "SUBSCRIPTION_NOT_FOUND", "No active versioned subscription"), nil
	}
	if err != nil {
		return Result{}, err
	}
	sub.Status = "active"
	view := sub.view()
	view["seats"], view["auto_renew"], view["available_actions"] = seats, false, []string{}
	return reply(200, view), nil
}
