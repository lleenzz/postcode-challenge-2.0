package subscription

import (
	"net/http/httptest"
	"testing"
	"time"
)

func TestMonthEnd(t *testing.T) {
	for _, pair := range [][2]string{{"2028-01-31", "2028-02-29"}, {"2027-01-31", "2027-02-28"}, {"2026-12-15", "2027-01-15"}} {
		start, err := time.Parse(time.DateOnly, pair[0])
		if err != nil {
			t.Fatal(err)
		}
		if got := monthEnd(start).Format(time.DateOnly); got != pair[1] {
			t.Errorf("%s -> %s", pair[0], got)
		}
	}
}
func TestPagination(t *testing.T) {
	for _, tc := range []struct {
		query string
		valid bool
	}{{"", true}, {"limit=100&offset=0", true}, {"limit=0", false}, {"limit=101", false}, {"offset=-1", false}, {"user_id=1", false}, {"limit=1&limit=2", false}, {"from=2026-11-25T10:00:00Z&to=2026-11-24T10:00:00Z", false}} {
		if _, ok := pagination(httptest.NewRequest("GET", "/usage?"+tc.query, nil), "usage"); ok != tc.valid {
			t.Error(tc.query)
		}
	}
}

func TestProrate(t *testing.T) {
	for _, tc := range []struct {
		difference, remaining, total, want int64
	}{
		{12000, 30, 30, 12000},
		{12000, 10, 30, 4000},
		{-12000, 10, 30, -4000},
		{100, 1, 31, 3},
		{-100, 1, 31, -3},
		{1<<63 - 1, 30, 30, 1<<63 - 1},
	} {
		if got := prorate(tc.difference, tc.remaining, tc.total); got != tc.want {
			t.Errorf("prorate(%d, %d, %d) = %d, want %d", tc.difference, tc.remaining, tc.total, got, tc.want)
		}
	}
}
