package subscription

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"net/http"
	"strings"

	"postcode-challenge/backend/internal/auth"
)

const exportLimit = 1000

func exportHistory(s *Service, kind string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		page, ok := pagination(r, kind)
		if !ok || r.URL.Query().Has("limit") || r.URL.Query().Has("offset") {
			send(w, failure(400, "INVALID_REQUEST", "Invalid export filters"), nil)
			return
		}
		page.Limit = exportLimit + 1
		user := auth.CustomerID(r.Context())
		result, err := s.List(r.Context(), user, kind, page)
		var data struct {
			Items []map[string]json.RawMessage
		}
		if err != nil || json.Unmarshal(result.Body, &data) != nil {
			send(w, failure(500, "internal_error", "Export unavailable"), nil)
			return
		}
		if len(data.Items) > exportLimit {
			send(w, failure(422, "EXPORT_LIMIT_EXCEEDED", "Select a shorter period"), nil)
			return
		}
		columns := []string{"bonus_id", "quantity", "saved_minor", "occurred_at"}
		if kind == "payments" {
			columns = []string{"kind", "amount_minor", "currency", "status", "decline_code", "created_at"}
		}
		var buffer bytes.Buffer
		buffer.WriteString("\uFEFF")
		writer := csv.NewWriter(&buffer)
		_ = writer.Write(columns)
		for _, item := range data.Items {
			row := make([]string, 0, len(columns))
			for _, column := range columns {
				row = append(row, csvValue(item[column]))
			}
			_ = writer.Write(row)
		}
		writer.Flush()
		if _, err := s.Pool.Exec(r.Context(), "INSERT INTO audit_log(actor_id,action) VALUES($1,$2)", user, "export_"+kind); err != nil {
			send(w, failure(500, "internal_error", "Export unavailable"), nil)
			return
		}
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		w.Header().Set("Content-Disposition", "attachment; filename="+kind+".csv")
		_, _ = w.Write(buffer.Bytes())
	}
}

func csvValue(raw json.RawMessage) string {
	if len(raw) == 0 || string(raw) == "null" {
		return ""
	}
	var value string
	if json.Unmarshal(raw, &value) != nil {
		return string(raw)
	}
	trimmed := strings.TrimLeft(value, " \t\r\n")
	if trimmed != "" && strings.ContainsRune("=+-@", rune(trimmed[0])) {
		return "'" + value
	}
	return value
}
