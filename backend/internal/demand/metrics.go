package demand

import (
	"context"
	"encoding/csv"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
)

var steps = [...]string{"landing_view", "calc_used", "plan_select", "cta_click", "preorder_submit", "trial_start", "subscribe", "activate_bonus", "pause", "cancel"}

type metric struct {
	Variant    string   `json:"variant"`
	Event      string   `json:"event"`
	Count      int64    `json:"count"`
	Conversion *float64 `json:"conversion_percent"`
}

func (s Service) loadMetrics(ctx context.Context) ([]metric, error) {
	ctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	rows, err := s.pool.Query(ctx, `SELECT coalesce(v.variant,'unattributed'),e.event_type,count(*)
		FROM funnel_events e LEFT JOIN demand_visits v ON v.id=e.visit_id
		WHERE e.event_type=ANY($1) GROUP BY 1,2`, steps[:])
	if err != nil {
		return nil, fmt.Errorf("query funnel metrics: %w", err)
	}
	data, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (metric, error) {
		var m metric
		err := row.Scan(&m.Variant, &m.Event, &m.Count)
		return m, err
	})
	if err != nil {
		return nil, fmt.Errorf("read funnel metrics: %w", err)
	}
	return summarize(data), nil
}

func summarize(data []metric) []metric {
	counts := make(map[[2]string]int64, len(data))
	for _, m := range data {
		counts[[2]string{m.Variant, m.Event}] = m.Count
	}
	result := make([]metric, 0, 3*len(steps))
	for _, variant := range []string{"A", "B", "unattributed"} {
		baseline := counts[[2]string{variant, "landing_view"}]
		for _, step := range steps {
			row := metric{Variant: variant, Event: step, Count: counts[[2]string{variant, step}]}
			if baseline > 0 {
				percent := float64(row.Count) * 100 / float64(baseline)
				row.Conversion = &percent
			}
			result = append(result, row)
		}
	}
	return result
}

func (s Service) metrics(w http.ResponseWriter, r *http.Request) {
	params := r.URL.Query()
	format := params.Get("format")
	if len(params) > 1 || len(params["format"]) > 1 || len(params) == 1 && format == "" || format != "" && format != "csv" && format != "json" {
		fail(w, 400, "invalid_request", "Unknown report format")
		return
	}
	items, err := s.loadMetrics(r.Context())
	if err != nil {
		internal(w)
		return
	}
	if format != "csv" {
		write(w, 200, map[string]any{"items": items, "limit": len(items), "offset": 0})
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="demand.csv"`)
	writer := csv.NewWriter(w)
	_ = writer.Write([]string{"variant", "event", "count", "conversion_percent"})
	for _, item := range items {
		percent := ""
		if item.Conversion != nil {
			percent = strconv.FormatFloat(*item.Conversion, 'f', 2, 64)
		}
		_ = writer.Write([]string{item.Variant, item.Event, strconv.FormatInt(item.Count, 10), percent})
	}
	writer.Flush()
}
