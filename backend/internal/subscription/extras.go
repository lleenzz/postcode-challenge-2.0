package subscription

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"postcode-challenge/backend/internal/bonus"
)

type extraOption struct {
	Code     string `json:"code"`
	Name     string `json:"name"`
	Price    int64  `json:"price_minor"`
	Discount int64  `json:"discount_minor"`
}

var extraOptions = []extraOption{
	{"packaging", "Упаковка", 10000, 3000},
	{"storage", "Платное продление хранения", 15000, 7500},
	{"courier", "Доставка из отделения на дом", 35000, 5000},
	{"protection", "Объявленная ценность и отметка «Осторожно»", 20000, 6000},
	{"returns", "Платная возвратная пересылка", 30000, 10000},
}

const extraPeriodUsage = `FROM subscription_extra_usage WHERE subscription_id=$1 AND period_start=$2`
const meetingDiscount int64 = 5000
const meetingPrice int64 = 35000

func extraTerms(plan string) (options []extraOption, slots int, budget int64) {
	switch plan {
	case "standard":
		return extraOptions[:2], 1, 7500
	case "pro":
		return append([]extraOption{extraOptions[0]}, extraOptions[2:]...), 1, 10000
	case "ultra":
		return append([]extraOption{extraOptions[0]}, extraOptions[2:]...), 2, 12500
	default:
		return []extraOption{}, 0, 0
	}
}

func availableExtras(sub subscription, now time.Time) bool {
	return !sub.Pending && sub.Start != nil && sub.End != nil && bonus.Available(sub.Status, *sub.End, now)
}

func extraSubscription(ctx context.Context, tx pgx.Tx, user int64, family bool, now time.Time) (subscription, bool, error) {
	if family {
		var owner int64
		err := tx.QueryRow(ctx, "SELECT owner_id FROM subscription_family_members WHERE member_id=$1", user).Scan(&owner)
		if err == nil {
			sub, err := currentEntitlement(ctx, tx, owner)
			if err == nil && sub.Plan == "ultra" && availableExtras(sub, now) {
				var member bool
				err = tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM subscription_family_members WHERE member_id=$1 AND owner_id=$2)", user, owner).Scan(&member)
				if err != nil || member {
					return sub, member, err
				}
			}
			if err != nil && !errors.Is(err, pgx.ErrNoRows) {
				return subscription{}, false, err
			}
		} else if !errors.Is(err, pgx.ErrNoRows) {
			return subscription{}, false, err
		}
	}
	sub, err := currentEntitlement(ctx, tx, user)
	if errors.Is(err, pgx.ErrNoRows) {
		err = nil
	}
	return sub, false, err
}

type extraStatus struct {
	Options    []extraOption `json:"options"`
	Selected   []string      `json:"selected"`
	Used       []string      `json:"used"`
	Slots      int           `json:"slots"`
	Remaining  int64         `json:"remaining_minor"`
	Shared     bool          `json:"shared"`
	Reset      *time.Time    `json:"reset_at"`
	Assumption bool          `json:"is_assumption"`
}

func loadExtraStatus(ctx context.Context, tx pgx.Tx, sub subscription, shared bool, now time.Time) (extraStatus, error) {
	state := extraStatus{Options: []extraOption{}, Selected: []string{}, Used: []string{}, Shared: shared, Assumption: true}
	if !availableExtras(sub, now) {
		return state, nil
	}
	state.Options, state.Slots, state.Remaining = extraTerms(sub.Plan)
	state.Reset = sub.End
	var spent int64
	err := tx.QueryRow(ctx, `SELECT ARRAY(SELECT code FROM subscription_extra_choices
		WHERE subscription_id=$1 AND period_start=$2 ORDER BY code),
		coalesce(array_agg(code ORDER BY code),'{}'), coalesce(sum(saved_minor),0)::bigint `+extraPeriodUsage+
		` AND code <> 'meeting'`, sub.ID, sub.Start).Scan(&state.Selected, &state.Used, &spent)
	state.Remaining = max(0, state.Remaining-spent)
	state.Selected = compatibleExtraChoices(state)
	return state, err
}

func (s *Service) extras(ctx context.Context, user int64) (Result, error) {
	return s.run(ctx, user, func(ctx context.Context, tx pgx.Tx, now time.Time) (Result, error) {
		sub, shared, err := extraSubscription(ctx, tx, user, true, now)
		if err != nil {
			return Result{}, err
		}
		state, err := loadExtraStatus(ctx, tx, sub, shared, now)
		return reply(200, state), err
	})
}

func (s *Service) selectExtras(ctx context.Context, user int64, codes []string) (Result, error) {
	return s.run(ctx, user, func(ctx context.Context, tx pgx.Tx, now time.Time) (Result, error) {
		sub, shared, err := extraSubscription(ctx, tx, user, true, now)
		if err != nil {
			return Result{}, err
		}
		state, err := loadExtraStatus(ctx, tx, sub, shared, now)
		if err != nil {
			return Result{}, err
		}
		if shared || state.Slots == 0 || len(state.Used) != 0 && len(state.Selected) != 0 {
			return failure(409, "CHOICE_LOCKED", "Choice unavailable or already used this period"), nil
		}
		if !validExtraChoice(state, codes) {
			return failure(400, "INVALID_REQUEST", "Select distinct benefits offered by your tariff"), nil
		}
		if _, err = tx.Exec(ctx, "DELETE FROM subscription_extra_choices WHERE subscription_id=$1 AND period_start=$2", sub.ID, sub.Start); err != nil {
			return Result{}, err
		}
		_, err = tx.Exec(ctx, `INSERT INTO subscription_extra_choices(subscription_id,period_start,code)
			SELECT $1,$2,unnest($3::text[])`, sub.ID, sub.Start, codes)
		state.Selected = codes
		return reply(200, state), err
	})
}

// Preserve compatible choices already used before filling any remaining slots.
func compatibleExtraChoices(state extraStatus) []string {
	if len(state.Selected) == 0 || validExtraChoice(state, state.Selected) {
		return state.Selected
	}
	selected := make([]string, 0, state.Slots)
	for _, used := range []bool{true, false} {
		for _, code := range state.Selected {
			if len(selected) == state.Slots {
				return selected
			}
			if optionFor(state, code).Code != "" && slices.Contains(state.Used, code) == used {
				selected = append(selected, code)
			}
		}
	}
	return selected
}

func reconcileExtraChoices(ctx context.Context, tx pgx.Tx, sub subscription, now time.Time) error {
	state, err := loadExtraStatus(ctx, tx, sub, false, now)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `DELETE FROM subscription_extra_choices
		WHERE subscription_id=$1 AND period_start=$2 AND NOT (code=ANY($3::text[]))`,
		sub.ID, sub.Start, state.Selected)
	return err
}

func validExtraChoice(state extraStatus, codes []string) bool {
	if len(codes) == 0 || len(codes) > state.Slots {
		return false
	}
	seen := make(map[string]bool, len(codes))
	for _, code := range codes {
		if optionFor(state, code).Code == "" || seen[code] {
			return false
		}
		seen[code] = true
	}
	return true
}

func optionFor(state extraStatus, code string) extraOption {
	for _, option := range state.Options {
		if option.Code == code {
			return option
		}
	}
	return extraOption{}
}

func (s *Service) redeemExtra(ctx context.Context, user int64, code, key string, deliveryAvailable bool) (Result, error) {
	return s.run(ctx, user, func(ctx context.Context, tx pgx.Tx, now time.Time) (Result, error) {
		var previous string
		var saved, operationID int64
		err := tx.QueryRow(ctx, "SELECT code,saved_minor,id FROM subscription_extra_usage WHERE user_id=$1 AND request_key=$2", user, key).Scan(&previous, &saved, &operationID)
		if err == nil {
			if previous != code || code == "meeting" && !deliveryAvailable {
				return failure(409, "IDEMPOTENCY_KEY_REUSED", "Request differs from original"), nil
			}
			return reply(200, map[string]int64{"saved_minor": saved, "operation_id": operationID}), nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return Result{}, err
		}
		sub, shared, err := extraSubscription(ctx, tx, user, code != "meeting", now)
		if err != nil {
			return Result{}, err
		}
		if code == "meeting" {
			state, err := loadMeeting(ctx, tx, sub, now)
			if err != nil {
				return Result{}, err
			}
			if state.Receipts < 3 || state.Redeemed || !deliveryAvailable {
				return failure(409, "OFFER_UNAVAILABLE", "Delivery offer is not available"), nil
			}
			saved = meetingDiscount
		} else {
			state, err := loadExtraStatus(ctx, tx, sub, shared, now)
			if err != nil {
				return Result{}, err
			}
			option := optionFor(state, code)
			if option.Code == "" || !validExtraChoice(state, state.Selected) ||
				!slices.Contains(state.Selected, code) || slices.Contains(state.Used, code) || state.Remaining == 0 {
				return failure(409, "OFFER_UNAVAILABLE", "Selected benefit is not available"), nil
			}
			saved = min(option.Discount, state.Remaining)
		}
		err = tx.QueryRow(ctx, `INSERT INTO subscription_extra_usage(subscription_id,period_start,user_id,request_key,code,saved_minor,occurred_at,decision_code,rules_version)
			VALUES($1,$2,$3,$4,$5,$6,$7,CASE WHEN $5='meeting' THEN 'meeting_applied' ELSE 'extra_applied' END,'demo-v1') RETURNING id`, sub.ID, sub.Start, user, key, code, saved, now).Scan(&operationID)
		return reply(200, map[string]int64{"saved_minor": saved, "operation_id": operationID}), err
	})
}

type meetingStatus struct {
	Eligible   bool  `json:"eligible"`
	Receipts   int   `json:"receipts"`
	Redeemed   bool  `json:"redeemed"`
	Price      int64 `json:"price_minor"`
	Discount   int64 `json:"discount_minor"`
	Assumption bool  `json:"is_assumption"`
}

func loadMeeting(ctx context.Context, tx pgx.Tx, sub subscription, now time.Time) (meetingStatus, error) {
	state := meetingStatus{
		Eligible: availableExtras(sub, now) && (sub.Plan == "pro" || sub.Plan == "ultra"),
		Price:    meetingPrice, Discount: meetingDiscount, Assumption: true,
	}
	if !state.Eligible {
		return state, nil
	}
	err := tx.QueryRow(ctx, `SELECT (SELECT count(*) FROM subscription_demo_receipts WHERE subscription_id=$1 AND period_start=$2),
		EXISTS(SELECT 1 `+extraPeriodUsage+` AND code='meeting')`, sub.ID, sub.Start).Scan(&state.Receipts, &state.Redeemed)
	return state, err
}

func (s *Service) meeting(ctx context.Context, user int64, reference string) (Result, error) {
	return s.run(ctx, user, func(ctx context.Context, tx pgx.Tx, now time.Time) (Result, error) {
		sub, _, err := extraSubscription(ctx, tx, user, false, now)
		if err != nil {
			return Result{}, err
		}
		state, err := loadMeeting(ctx, tx, sub, now)
		if err != nil {
			return Result{}, err
		}
		if reference == "" {
			return reply(200, state), nil
		}
		if !state.Eligible {
			return failure(409, "OFFER_UNAVAILABLE", "Receipt demo requires Pro or Ultra"), nil
		}
		if state.Receipts < 3 {
			tag, err := tx.Exec(ctx, `INSERT INTO subscription_demo_receipts(user_id,reference,subscription_id,period_start)
				VALUES($1,$2,$3,$4) ON CONFLICT DO NOTHING`, user, reference, sub.ID, sub.Start)
			if err != nil {
				return Result{}, err
			}
			state.Receipts += int(tag.RowsAffected())
		}
		return reply(200, state), nil
	})
}
