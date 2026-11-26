package corp

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/csv"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
)

type reportRow struct {
	Month      string `json:"month"`
	User       *int64 `json:"user_id"`
	Operations int64  `json:"operations"`
	Spent      int64  `json:"charged_minor"`
	Saved      int64  `json:"saved_minor"`
}

func reportPeriod(raw string) (time.Time, bool) {
	now := time.Now().In(time.FixedZone("MSK", 3*3600))
	if raw == "" {
		raw = now.Format("2006-01")
	}
	period, err := time.Parse("2006-01", raw)
	return period, err == nil && period.Year() >= 2000 && period.Year() <= 9999
}

const reportUsage = `FROM company_usage WHERE company_id=$1 AND occurred_at >= $2 AND occurred_at < $3`

func reportRange(period time.Time) (time.Time, time.Time) {
	start := time.Date(period.Year(), period.Month(), 1, 0, 0, 0, 0, time.FixedZone("MSK", 3*3600))
	return start, start.AddDate(0, 1, 0)
}

func reportTotals(ctx context.Context, tx pgx.Tx, company int64, period time.Time, own bool, actor int64, result *ConsultationFacts) error {
	start, end := reportRange(period)
	return tx.QueryRow(ctx, `SELECT count(*),coalesce(sum(amount_minor),0)::bigint,coalesce(sum(saved_minor),0)::bigint
		`+reportUsage+` AND (NOT $4 OR user_id=$5)`, company, start, end, own, actor).
		Scan(&result.Operations, &result.Charged, &result.Saved)
}

func reportRows(ctx context.Context, tx pgx.Tx, company int64, period time.Time, offset, limit int) ([]reportRow, error) {
	start, end := reportRange(period)
	rows, err := tx.Query(ctx, `SELECT $4::text,user_id,count(*),sum(amount_minor)::bigint,sum(saved_minor)::bigint
		`+reportUsage+` GROUP BY user_id ORDER BY user_id NULLS LAST OFFSET $5 LIMIT $6`, company, start, end, period.Format("2006-01"), offset, limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[reportRow])
}

func reportCells(rows []reportRow) [][]string {
	cells := [][]string{{"month", "user_id", "operations", "charged_minor", "saved_minor"}}
	for _, row := range rows {
		user := ""
		if row.User != nil {
			user = strconv.FormatInt(*row.User, 10)
		}
		cells = append(cells, []string{row.Month, user, strconv.FormatInt(row.Operations, 10), strconv.FormatInt(row.Spent, 10), strconv.FormatInt(row.Saved, 10)})
	}
	return cells
}

func reportWorkbook(cells [][]string) ([]byte, error) {
	var data bytes.Buffer
	book := zip.NewWriter(&data)
	parts := []struct{ name, body string }{
		{"[Content_Types].xml", `<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/><Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/><Override PartName="/xl/worksheets/sheet1.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/></Types>`},
		{"_rels/.rels", `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="xl/workbook.xml"/></Relationships>`},
		{"xl/workbook.xml", `<workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><sheets><sheet name="Usage" sheetId="1" r:id="rId1"/></sheets></workbook>`},
		{"xl/_rels/workbook.xml.rels", `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet1.xml"/></Relationships>`},
	}
	for _, part := range parts {
		entry, err := book.Create(part.name)
		if err != nil {
			return nil, err
		}
		if _, err := io.WriteString(entry, part.body); err != nil {
			return nil, err
		}
	}
	var sheet bytes.Buffer
	sheet.WriteString(`<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData>`)
	for i, row := range cells {
		fmt.Fprintf(&sheet, `<row r="%d">`, i+1)
		for j, value := range row {
			if i > 0 && j > 0 && value != "" {
				fmt.Fprintf(&sheet, `<c><v>%s</v></c>`, value)
			} else {
				sheet.WriteString(`<c t="inlineStr"><is><t>`)
				if err := xml.EscapeText(&sheet, []byte(value)); err != nil {
					return nil, err
				}
				sheet.WriteString(`</t></is></c>`)
			}
		}
		sheet.WriteString("</row>")
	}
	sheet.WriteString("</sheetData></worksheet>")
	entry, err := book.Create("xl/worksheets/sheet1.xml")
	if err != nil {
		return nil, err
	}
	if _, err := entry.Write(sheet.Bytes()); err != nil {
		return nil, err
	}
	if err := book.Close(); err != nil {
		return nil, err
	}
	return data.Bytes(), nil
}

func reportRoutes(r chi.Router, repo repository) {
	r.Get("/reports", func(w http.ResponseWriter, r *http.Request) {
		period, ok := reportPeriod(r.URL.Query().Get("month"))
		offset := 0
		if value := r.URL.Query().Get("offset"); value != "" {
			var err error
			offset, err = strconv.Atoi(value)
			ok = ok && err == nil && offset >= 0 && offset <= 100000
		}
		format := r.URL.Query().Get("format")
		if !ok || format != "" && format != "csv" && format != "xlsx" {
			fail(w, 400, "invalid_report", "Invalid month, offset or format")
			return
		}
		limit := 20
		if format != "" {
			limit = 5001
			offset = 0
		}
		var rows []reportRow
		err := financeTransaction(repo, r, func(tx pgx.Tx, company int64) error {
			var err error
			rows, err = reportRows(r.Context(), tx, company, period, offset, limit)
			return err
		})
		if err != nil || format == "" {
			staffResult(w, 200, rows, err)
			return
		}
		if len(rows) > 5000 {
			fail(w, 413, "report_too_large", "Report exceeds export limit")
			return
		}
		cells := reportCells(rows)
		var data []byte
		if format == "csv" {
			var buf bytes.Buffer
			writer := csv.NewWriter(&buf)
			if err := writer.WriteAll(cells); err != nil {
				staffResult(w, 200, nil, err)
				return
			}
			data = buf.Bytes()
			w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		} else {
			data, err = reportWorkbook(cells)
			if err != nil {
				staffResult(w, 200, nil, err)
				return
			}
			w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
		}
		w.Header().Set("Content-Disposition", `attachment; filename="company-usage.`+format+`"`)
		_, _ = w.Write(data)
	})
}
