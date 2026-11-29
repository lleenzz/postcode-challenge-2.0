package economy

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrInvalidOperation  = errors.New("invalid budget operation")
	ErrBudgetNotFound    = errors.New("budget period not found")
	ErrBudgetClosed      = errors.New("budget period is closed")
	ErrOperationNotFound = errors.New("budget operation not found")
	ErrOperationConflict = errors.New("operation key already used for different input")
)

type OperationScope struct {
	SubscriptionID int64
	PeriodID       int64
	Key            string
}

type Charge struct {
	OperationScope
	Service                 string
	Price, OrdinaryDiscount int64
	// WithShipment is set by the order service when packaging and shipping are purchased in one transaction.
	WithShipment bool
	// Categories must come from the subscription's selection for this period.
	Categories []string
}

type Operation struct {
	Service                 string
	Price, OrdinaryDiscount int64
	Discount                Discount
	CompletedAt             time.Time
	RefundedAt              *time.Time
	RestoredBudget          bool
}

type Operations struct{ pool *pgxpool.Pool }

func NewOperations(pool *pgxpool.Pool) *Operations { return &Operations{pool: pool} }

// Complete records a purchase and its budget debit under the same period lock.
// The caller must have already authorized access to the subscription.
func (s *Operations) Complete(ctx context.Context, input Charge) (Operation, error) {
	return s.inTransaction(ctx, func(ctx context.Context, tx pgx.Tx) (Operation, error) {
		return CompleteInTx(ctx, tx, input)
	})
}

// CompleteInTx joins an existing order transaction. The caller authorizes the
// subscription and must roll back the transaction if this function fails.
func CompleteInTx(ctx context.Context, tx pgx.Tx, input Charge) (Operation, error) {
	if input.Service == "" || input.Price <= 0 || input.OrdinaryDiscount < 0 || input.OrdinaryDiscount > input.Price {
		return Operation{}, ErrInvalidOperation
	}
	p, now, err := operationPeriod(ctx, tx, input.OperationScope)
	if err != nil {
		return Operation{}, err
	}
	op, err := readOperation(ctx, tx, input.OperationScope)
	if err == nil {
		if op.Service != input.Service || op.Price != input.Price || op.OrdinaryDiscount != input.OrdinaryDiscount {
			return Operation{}, ErrOperationConflict
		}
		return op, nil
	}
	if !errors.Is(err, ErrOperationNotFound) {
		return Operation{}, err
	}
	if !p.open(now) {
		return Operation{}, ErrBudgetClosed
	}

	rules, err := LoadRules(ctx, tx, p.tariff, p.version, input.Service)
	if err != nil {
		return Operation{}, err
	}
	op = Operation{Service: input.Service, Price: input.Price, OrdinaryDiscount: input.OrdinaryDiscount, CompletedAt: now}
	if rule, exists := rules[input.Service]; exists {
		selected := slices.Contains(input.Categories, rule.Category)
		offers := rule.Offers
		if p.version >= 2 {
			offers, err = eligiblePeriodOffers(ctx, tx, input, p, offers, selected)
			if err != nil {
				return Operation{}, err
			}
		} else if !selected {
			offers = nil
		}
		op.Discount = SelectDiscount(input.Price, input.OrdinaryDiscount, p.baseLimit-p.baseUsed, p.extraLimit-p.extraUsed, offers)
	}
	if err := insertOperation(ctx, tx, input.OperationScope, p, op); err != nil {
		return Operation{}, err
	}
	return op, changeUsed(ctx, tx, input.PeriodID, op.Discount, 1)
}

// Refund records the refund once. Only a refund within the original period
// restores that period's budget. The caller authorizes access to the subscription.
func (s *Operations) Refund(ctx context.Context, scope OperationScope) (Operation, error) {
	return s.inTransaction(ctx, func(ctx context.Context, tx pgx.Tx) (Operation, error) {
		return RefundInTx(ctx, tx, scope)
	})
}

// RefundInTx joins an existing refund transaction. The caller authorizes the
// subscription and must roll back the transaction if this function fails.
func RefundInTx(ctx context.Context, tx pgx.Tx, scope OperationScope) (Operation, error) {
	p, now, err := operationPeriod(ctx, tx, scope)
	if err != nil {
		return Operation{}, err
	}
	op, err := readOperation(ctx, tx, scope)
	if err != nil || op.RefundedAt != nil {
		return op, err
	}
	op.RefundedAt = &now
	op.RestoredBudget = p.open(now) && op.Discount.Kopecks > 0
	if err := recordRefund(ctx, tx, scope, op); err != nil {
		return Operation{}, err
	}
	if op.RestoredBudget {
		return op, changeUsed(ctx, tx, scope.PeriodID, op.Discount, -1)
	}
	return op, nil
}

func operationPeriod(ctx context.Context, tx pgx.Tx, scope OperationScope) (budgetPeriod, time.Time, error) {
	if scope.SubscriptionID <= 0 || scope.PeriodID <= 0 || strings.TrimSpace(scope.Key) == "" ||
		utf8.RuneCountInString(scope.Key) > 128 || !utf8.ValidString(scope.Key) || strings.ContainsRune(scope.Key, 0) {
		return budgetPeriod{}, time.Time{}, ErrInvalidOperation
	}
	return lockPeriod(ctx, tx, scope)
}

func (s *Operations) inTransaction(ctx context.Context, run func(context.Context, pgx.Tx) (Operation, error)) (Operation, error) {
	ctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Operation{}, fmt.Errorf("begin budget operation: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	op, err := run(ctx, tx)
	if err != nil {
		return Operation{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return Operation{}, fmt.Errorf("commit budget operation: %w", err)
	}
	return op, nil
}
