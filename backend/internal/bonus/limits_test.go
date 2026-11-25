package bonus

import (
	"testing"
	"time"
)

func TestAvailable(t *testing.T) {
	now := time.Now()
	for _, tc := range []struct {
		status   string
		expected bool
	}{{"trial", true}, {"active", true}, {"cancelled", true}, {"paused", false}, {"expired", false}} {
		if Available(tc.status, now.Add(time.Second), now) != tc.expected || Available(tc.status, now, now) {
			t.Errorf("wrong access for %s", tc.status)
		}
	}
}
