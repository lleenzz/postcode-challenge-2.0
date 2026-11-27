package demand

import (
	"bytes"
	"context"
	"encoding/csv"
	"net/http"
	"strconv"
	"time"
)

func (s Service) exportEvents(w http.ResponseWriter, r *http.Request) {
	limit, before := int64(100), int64(0)
	for key, values := range r.URL.Query() {
		if len(values) != 1 {
			fail(w, 400, "invalid_request", "Invalid event cursor or limit")
			return
		}
		value, err := strconv.ParseInt(values[0], 10, 64)
		switch {
		case err == nil && key == "before" && value > 0:
			before = value
		case err == nil && key == "limit" && value > 0 && value <= 500:
			limit = value
		default:
			fail(w, 400, "invalid_request", "Invalid event cursor or limit")
			return
		}
	}
	ctx, cancel := context.WithTimeout(r.Context(), 4*time.Second)
	defer cancel()
	rows, err := s.pool.Query(ctx, `SELECT e.id,e.occurred_at,e.event_type,coalesce(v.variant,'unattributed'),
		CASE WHEN e.plan_code IN ('standard','pro','ultra','business') THEN e.plan_code ELSE '' END
		FROM funnel_events e LEFT JOIN demand_visits v ON v.id=e.visit_id
		WHERE ($1::bigint=0 OR e.id<$1) AND e.event_type=ANY($2)
		ORDER BY e.id DESC LIMIT $3`, before, steps[:], limit)
	if err != nil {
		internal(w)
		return
	}
	defer rows.Close()
	var buffer bytes.Buffer
	writer := csv.NewWriter(&buffer)
	_ = writer.Write([]string{"id", "occurred_at", "event", "variant", "plan_code"})
	for rows.Next() {
		var id int64
		var occurred time.Time
		var event, variant, plan string
		if err := rows.Scan(&id, &occurred, &event, &variant, &plan); err != nil {
			internal(w)
			return
		}
		_ = writer.Write([]string{strconv.FormatInt(id, 10), occurred.UTC().Format(time.RFC3339Nano), event, variant, plan})
	}
	writer.Flush()
	if rows.Err() != nil || writer.Error() != nil {
		internal(w)
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="analytics-events.csv"`)
	_, _ = w.Write(buffer.Bytes())
}
