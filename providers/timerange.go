package providers

import "time"

// timeRangeStart returns the earliest publish time within t, counted back from
// now, or the zero time for AnyTime.
func timeRangeStart(t TimeRange, now time.Time) time.Time {
	switch t {
	case PastDay:
		return now.AddDate(0, 0, -1)
	case PastWeek:
		return now.AddDate(0, 0, -7)
	case PastMonth:
		return now.AddDate(0, -1, 0)
	case PastYear:
		return now.AddDate(-1, 0, 0)
	}
	return time.Time{}
}
