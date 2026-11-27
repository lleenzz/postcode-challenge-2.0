package corp

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Company struct {
	ID            int64  `json:"id"`
	Name          string `json:"name"`
	INN           string `json:"inn"`
	KPP           string `json:"kpp"`
	Role          string `json:"role"`
	RequiredSeats int    `json:"required_seats,omitempty"`
}

type registration struct {
	Name string `json:"name"`
	INN  string `json:"inn"`
	KPP  string `json:"kpp"`
}

var errInvalidDetails = errors.New("invalid company details")
var errCompanyExists = errors.New("company already exists")

func (input *registration) validate() error {
	input.Name = strings.TrimSpace(input.Name)
	input.INN = strings.TrimSpace(input.INN)
	input.KPP = strings.TrimSpace(input.KPP)
	if input.Name == "" || utf8.RuneCountInString(input.Name) > 150 || strings.ContainsFunc(input.Name, unicode.IsControl) ||
		!validINN(input.INN) || !validKPP(input.INN, input.KPP) {
		return errInvalidDetails
	}
	return nil
}

func digits(value string, length int) bool {
	return len(value) == length && strings.Trim(value, "0123456789") == ""
}

func validKPP(inn, kpp string) bool {
	if len(inn) == 12 {
		return kpp == ""
	}
	return digits(kpp, 9) && kpp[:4] != "0000" && kpp[4:6] != "00" && kpp[6:] != "000"
}

func validINN(inn string) bool {
	switch {
	case digits(inn, 10) && inn[:4] != "0000" && inn[4:9] != "00000":
		return validCheckDigit(inn, []int{2, 4, 10, 3, 5, 9, 4, 6, 8})
	case digits(inn, 12) && inn[:4] != "0000" && inn[4:10] != "000000":
		return validCheckDigit(inn, []int{7, 2, 4, 10, 3, 5, 9, 4, 6, 8}) &&
			validCheckDigit(inn, []int{3, 7, 2, 4, 10, 3, 5, 9, 4, 6, 8})
	default:
		return false
	}
}

func validCheckDigit(value string, weights []int) bool {
	checksum := 0
	for i, weight := range weights {
		checksum += int(value[i]-'0') * weight
	}
	return checksum%11%10 == int(value[len(weights)]-'0')
}

type repository struct {
	pool *pgxpool.Pool
}

func (r repository) create(ctx context.Context, userID int64, input registration) (Company, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return Company{}, fmt.Errorf("begin company registration: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	company := Company{Name: input.Name, INN: input.INN, KPP: input.KPP, Role: "company_admin", RequiredSeats: 1}
	if err := tx.QueryRow(ctx, "INSERT INTO companies(name) VALUES ($1) RETURNING id", company.Name).Scan(&company.ID); err != nil {
		return Company{}, fmt.Errorf("insert company: %w", err)
	}
	if _, err := tx.Exec(ctx, "INSERT INTO company_details(company_id,inn,kpp) VALUES ($1,$2,$3)", company.ID, company.INN, company.KPP); err != nil {
		var conflict *pgconn.PgError
		if errors.As(err, &conflict) && conflict.ConstraintName == "company_details_inn_key" {
			return Company{}, errCompanyExists
		}
		return Company{}, fmt.Errorf("insert company details: %w", err)
	}
	if _, err := tx.Exec(ctx, "INSERT INTO company_members(company_id,user_id,role) VALUES ($1,$2,$3)", company.ID, userID, company.Role); err != nil {
		return Company{}, fmt.Errorf("insert founding member: %w", err)
	}
	if _, err := tx.Exec(ctx, "INSERT INTO audit_log(actor_id,company_id,action) VALUES ($1,$2,'company_registered')", userID, company.ID); err != nil {
		return Company{}, fmt.Errorf("audit company registration: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return Company{}, fmt.Errorf("commit company registration: %w", err)
	}
	return company, nil
}

func (r repository) list(ctx context.Context, userID, after int64) ([]Company, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT c.id,c.name,COALESCE(d.inn,''),COALESCE(d.kpp,''),m.role,
			CASE WHEN m.role='company_admin' THEN
				(SELECT count(*) FROM company_members seats WHERE seats.company_id=c.id AND seats.role<>'company_accountant')
			ELSE 0 END
		FROM company_members m JOIN companies c ON c.id=m.company_id
		LEFT JOIN company_details d ON d.company_id=m.company_id
		WHERE m.user_id=$1 AND m.company_id>$2
		ORDER BY m.company_id LIMIT 20
	`, userID, after)
	if err != nil {
		return nil, fmt.Errorf("list companies: %w", err)
	}
	companies, err := pgx.CollectRows(rows, pgx.RowToStructByPos[Company])
	if err != nil {
		return nil, fmt.Errorf("read companies: %w", err)
	}
	return companies, nil
}
