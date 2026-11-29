package subscription

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"postcode-challenge/backend/internal/auth"
)

type cashbackItem struct {
	Code  string `json:"code"`
	Name  string `json:"name"`
	Price int64  `json:"price_minor"`
}

const (
	cashbackShippingPrice  = 100000
	cashbackPackagingPrice = 10000
	cashbackShipmentPack   = "shipping_with_packaging"
)

var cashbackCatalog = []cashbackItem{
	{"shipping", "Отправление по России", cashbackShippingPrice},
	{"packaging", "Упаковка", cashbackPackagingPrice},
	{cashbackShipmentPack, "Отправление с упаковкой", cashbackShippingPrice + cashbackPackagingPrice},
	{"courier", "Вызов курьера или забор отправления", 35000},
	{"redirect", "Платная переадресация", 20000},
	{"storage", "Продлённое хранение", 15000},
	{"fragile", "Платная отметка «Осторожно»", 12000},
}

type cashbackInput struct {
	Service  string `json:"service"`
	Quantity int    `json:"quantity"`
	Spend    int64  `json:"spend_minor"`
}

type cashbackLot struct {
	id, amount int64
	expires    time.Time
}

func cashbackExpiry(now time.Time) time.Time {
	lastDay := time.Date(now.Year(), now.Month()+7, 0, 0, 0, 0, 0, now.Location())
	return time.Date(lastDay.Year(), lastDay.Month(), min(now.Day(), lastDay.Day()),
		now.Hour(), now.Minute(), now.Second(), now.Nanosecond(), now.Location())
}

func cashbackLots(ctx context.Context, tx pgx.Tx, user int64, now time.Time) ([]cashbackLot, int64, int64, *time.Time, error) {
	rows, err := tx.Query(ctx, `
		SELECT lot.id, lot.expires_at, lot.refunded_at IS NOT NULL, lot.debt_payment,
			(CASE WHEN lot.refunded_at IS NULL THEN lot.earned ELSE 0 END -
			COALESCE((SELECT sum(a.amount) FROM cashback_allocations a JOIN cashback_orders o
				ON o.user_id=a.user_id AND o.id=a.order_id
				WHERE a.user_id=lot.user_id AND a.lot_id=lot.id AND o.refunded_at IS NULL),0))::bigint
		FROM cashback_orders lot WHERE lot.user_id=$1 AND lot.earned>0
			AND (lot.expires_at>$2 OR lot.refunded_at IS NOT NULL OR lot.debt_payment>0)
		ORDER BY lot.expires_at,lot.id`, user, now)
	if err != nil {
		return nil, 0, 0, nil, err
	}
	defer rows.Close()
	var lots []cashbackLot
	var available, debt, committed, expiredPayments int64
	for rows.Next() {
		var lot cashbackLot
		var revoked bool
		var payment int64
		if err := rows.Scan(&lot.id, &lot.expires, &revoked, &payment, &lot.amount); err != nil {
			return nil, 0, 0, nil, err
		}
		if revoked {
			debt -= lot.amount
			continue
		}
		payment = min(payment, lot.amount)
		committed += payment
		if !lot.expires.After(now) {
			expiredPayments += payment
			continue
		}
		if lot.amount > 0 {
			available += lot.amount
			lots = append(lots, lot)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, 0, 0, nil, err
	}
	net := max(0, available-max(0, debt-expiredPayments))
	var expiry *time.Time
	if net > 0 {
		expiry = &lots[0].expires
	}
	return lots, net, max(0, debt-committed), expiry, nil
}

func cashbackRate(ctx context.Context, tx pgx.Tx, user int64, now time.Time) (int64, int64, error) {
	sub, _, err := extraSubscription(ctx, tx, user, true, now)
	if err != nil {
		return 0, 0, err
	}
	if !availableExtras(sub, now) {
		return 0, 0, nil
	}
	zone := time.FixedZone("MSK", 3*3600)
	local := now.In(zone)
	start := time.Date(local.Year(), local.Month(), 1, 0, 0, 0, 0, zone)
	var earned int64
	if err := tx.QueryRow(ctx, `SELECT coalesce(sum(earned),0)::bigint FROM cashback_orders
		WHERE user_id=$1 AND paid_at >= $2 AND paid_at < $3`, user, start, start.AddDate(0, 1, 0)).Scan(&earned); err != nil {
		return 0, 0, err
	}
	var rate, cap int64
	err = tx.QueryRow(ctx, `SELECT pb.discount_percent,pb.monthly_cap_kopecks FROM plan_bonuses pb
		JOIN bonuses b ON b.id=pb.bonus_id WHERE pb.plan_id=$1 AND b.code='cashback_points'
		AND pb.discount_percent IS NOT NULL AND pb.monthly_cap_kopecks IS NOT NULL`, sub.PlanID).Scan(&rate, &cap)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, 0, nil
	}
	return rate, max(0, cap-earned), err
}

type cashbackReceipt struct {
	ID              int64 `json:"id,omitempty"`
	Total           int64 `json:"total_minor"`
	Spent           int64 `json:"spent_minor"`
	Paid            int64 `json:"paid_minor"`
	Earned          int64 `json:"earned_minor"`
	MaxSpend        int64 `json:"max_spend_minor"`
	PremiumDiscount int64 `json:"premium_discount_kopecks"`
}

func (s *Service) cashbackCheckout(ctx context.Context, user int64, input cashbackInput, key string) (Result, error) {
	var price int64
	for _, item := range cashbackCatalog {
		if item.Code == input.Service {
			price = item.Price
		}
	}
	if price == 0 || input.Quantity < 1 || input.Quantity > 10 || input.Spend < 0 {
		return failure(400, "INVALID_REQUEST", "Invalid service, quantity or points"), nil
	}
	return s.run(ctx, user, func(ctx context.Context, tx pgx.Tx, now time.Time) (Result, error) {
		if key != "" {
			var receipt cashbackReceipt
			var same bool
			err := tx.QueryRow(ctx, `SELECT id,total,spent,total-spent,earned,max_spend,premium_discount_kopecks,
				service=$3 AND quantity=$4 AND requested=$5 FROM cashback_orders WHERE user_id=$1 AND request_key=$2`,
				user, key, input.Service, input.Quantity, input.Spend).Scan(&receipt.ID, &receipt.Total, &receipt.Spent, &receipt.Paid, &receipt.Earned, &receipt.MaxSpend, &receipt.PremiumDiscount, &same)
			if err == nil {
				if !same {
					return failure(409, "IDEMPOTENCY_KEY_REUSED", "Request differs from original"), nil
				}
				return reply(201, receipt), nil
			}
			if !errors.Is(err, pgx.ErrNoRows) {
				return Result{}, err
			}
		}
		lots, balance, debt, _, err := cashbackLots(ctx, tx, user, now)
		if err != nil {
			return Result{}, err
		}
		budgetTx, err := tx.Begin(ctx)
		if err != nil {
			return Result{}, err
		}
		defer func() { _ = budgetTx.Rollback(ctx) }()
		var voucherPeriod, voucherAmount int64
		if input.Service == "storage" {
			err := budgetTx.QueryRow(ctx, `SELECT period_id,amount_kopecks FROM tariff_storage_vouchers
				WHERE user_id=$1 AND order_id IS NULL AND expires_at>$2 ORDER BY expires_at,period_id LIMIT 1`, user, now).
				Scan(&voucherPeriod, &voucherAmount)
			if err != nil && !errors.Is(err, pgx.ErrNoRows) {
				return Result{}, err
			}
		}
		discount := min(voucherAmount, price)
		var period *int64
		if voucherPeriod == 0 {
			discount, period, err = cashbackDiscount(ctx, budgetTx, user, now, input, price, key)
			if err != nil {
				return Result{}, err
			}
		}
		total := price*int64(input.Quantity) - discount
		limit := min(balance, total*30/100)
		if key != "" && input.Spend > limit {
			return failure(409, "POINTS_UNAVAILABLE", "Recalculate available points"), nil
		}
		spent := min(input.Spend, limit)
		rate, cap, err := cashbackRate(ctx, budgetTx, user, now)
		if err != nil {
			return Result{}, err
		}
		receipt := cashbackReceipt{Total: total, Spent: spent, Paid: total - spent, Earned: min((total-spent)*rate/100, cap), MaxSpend: limit, PremiumDiscount: discount}
		if key == "" {
			return reply(200, receipt), nil
		}
		if err := budgetTx.Commit(ctx); err != nil {
			return Result{}, err
		}
		decision := "points_earned"
		switch {
		case rate == 0:
			decision = "points_no_rate"
		case cap == 0:
			decision = "points_cap"
		case receipt.Earned == 0:
			decision = "points_rounded"
		case spent > 0:
			decision = "points_spent_and_earned"
		}
		err = tx.QueryRow(ctx, `INSERT INTO cashback_orders
			(user_id,request_key,service,quantity,total,spent,requested,earned,paid_at,expires_at,max_spend,debt_payment,decision_code,rules_version,budget_period_id,premium_discount_kopecks)
			VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,'demo-v1',$14,$15) RETURNING id`,
			user, key, input.Service, input.Quantity, total, spent, input.Spend, receipt.Earned, now, cashbackExpiry(now), limit, min(debt, receipt.Earned), decision, period, discount).Scan(&receipt.ID)
		if err != nil {
			return Result{}, err
		}
		if voucherPeriod > 0 && voucherAmount > 0 {
			if _, err := tx.Exec(ctx, "UPDATE tariff_storage_vouchers SET order_id=$3 WHERE period_id=$1 AND user_id=$2", voucherPeriod, user, receipt.ID); err != nil {
				return Result{}, err
			}
		}
		for _, lot := range lots {
			if spent == 0 {
				break
			}
			amount := min(spent, lot.amount)
			if _, err := tx.Exec(ctx, `INSERT INTO cashback_allocations(user_id,order_id,lot_id,amount) VALUES($1,$2,$3,$4)`, user, receipt.ID, lot.id, amount); err != nil {
				return Result{}, err
			}
			spent -= amount
		}
		return reply(201, receipt), nil
	})
}

func (s *Service) cashbackRefund(ctx context.Context, user, id int64, key string) (Result, error) {
	return s.run(ctx, user, func(ctx context.Context, tx pgx.Tx, now time.Time) (Result, error) {
		var existing int64
		err := tx.QueryRow(ctx, `SELECT id FROM cashback_orders WHERE user_id=$1 AND refund_key=$2`, user, key).Scan(&existing)
		if err == nil && existing != id {
			return failure(409, "IDEMPOTENCY_KEY_REUSED", "Request differs from original"), nil
		}
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return Result{}, err
		}
		tag, err := tx.Exec(ctx, `UPDATE cashback_orders SET refunded_at=coalesce(refunded_at,$3),refund_key=coalesce(refund_key,$4)
			WHERE user_id=$1 AND id=$2 AND (refund_key IS NULL OR refund_key=$4)`, user, id, now, key)
		if err != nil {
			return Result{}, err
		}
		if tag.RowsAffected() == 0 {
			var owned bool
			if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM cashback_orders WHERE user_id=$1 AND id=$2)`, user, id).Scan(&owned); err != nil {
				return Result{}, err
			}
			if owned {
				return failure(409, "ALREADY_REFUNDED", "Order already refunded"), nil
			}
			return failure(404, "ORDER_NOT_FOUND", "Order not found"), nil
		}
		if err := refundCashbackBudget(ctx, tx, user, id); err != nil {
			return Result{}, err
		}
		if _, err := tx.Exec(ctx, "UPDATE tariff_storage_vouchers SET order_id=NULL WHERE user_id=$1 AND order_id=$2", user, id); err != nil {
			return Result{}, err
		}
		return reply(200, map[string]any{"id": id, "refunded": true}), nil
	})
}

func (s *Service) cashbackOverview(ctx context.Context, user, before int64) (Result, error) {
	return s.run(ctx, user, func(ctx context.Context, tx pgx.Tx, now time.Time) (Result, error) {
		_, balance, _, expiry, err := cashbackLots(ctx, tx, user, now)
		if err != nil {
			return Result{}, err
		}
		var history []byte
		err = tx.QueryRow(ctx, `SELECT coalesce(jsonb_agg(to_jsonb(h) ORDER BY h.id DESC),'[]') FROM
			(SELECT id,service,quantity,total AS total_minor,spent AS spent_minor,earned AS earned_minor,
			paid_at,expires_at,refunded_at FROM cashback_orders
			WHERE user_id=$1 AND ($2=0 OR id<$2) ORDER BY id DESC LIMIT 20) h`, user, before).Scan(&history)
		if err != nil {
			return Result{}, err
		}
		return reply(200, map[string]any{"balance_minor": balance, "next_expiry": expiry, "catalog": cashbackCatalog, "is_assumption": true, "history": json.RawMessage(history)}), nil
	})
}

func cashbackRoutes(r chi.Router, s *Service) {
	r.Get("/cashback", func(w http.ResponseWriter, r *http.Request) {
		var before int64
		if value := r.URL.Query().Get("before"); value != "" {
			var err error
			before, err = strconv.ParseInt(value, 10, 64)
			if err != nil || before < 1 {
				send(w, failure(400, "INVALID_REQUEST", "Invalid cursor"), nil)
				return
			}
		}
		result, err := s.cashbackOverview(r.Context(), auth.CustomerID(r.Context()), before)
		send(w, result, err)
	})
	for path, pay := range map[string]bool{"/cashback/quote": false, "/cashback/orders": true} {
		r.Post(path, func(w http.ResponseWriter, r *http.Request) {
			var input cashbackInput
			if !decode(w, r, &input) {
				return
			}
			var key string
			if pay {
				var ok bool
				key, ok = idempotency(w, r)
				if !ok {
					return
				}
			}
			result, err := s.cashbackCheckout(r.Context(), auth.CustomerID(r.Context()), input, key)
			send(w, result, err)
		})
	}
	r.Post("/cashback/orders/{id}/refund", func(w http.ResponseWriter, r *http.Request) {
		key, ok := idempotency(w, r)
		if !ok {
			return
		}
		id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
		if err != nil || id < 1 {
			send(w, failure(400, "INVALID_REQUEST", "Invalid order"), nil)
			return
		}
		result, err := s.cashbackRefund(r.Context(), auth.CustomerID(r.Context()), id, key)
		send(w, result, err)
	})
}
