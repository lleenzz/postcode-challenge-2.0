package bonus

import "time"

func Available(status string, end, now time.Time) bool {
	return (status == "active" || status == "trial" || status == "cancelled") && now.Before(end)
}
