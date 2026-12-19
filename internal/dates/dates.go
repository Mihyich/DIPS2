// Package dates contains the date format used by the public API.
package dates

import "time"

// Layout is the date format used by the API (ISO 8601 calendar date).
const Layout = "2006-01-02"

// Parse accepts either a plain date ("2021-10-08") or a full RFC3339
// timestamp and returns the parsed time.
func Parse(value string) (time.Time, error) {
	if t, err := time.Parse(Layout, value); err == nil {
		return t, nil
	}
	return time.Parse(time.RFC3339, value)
}

// Format renders the time using the API layout.
func Format(t time.Time) string {
	return t.Format(Layout)
}

// DaysBetween returns the absolute number of full days between two dates.
func DaysBetween(from, to time.Time) int {
	diff := to.Sub(from)
	if diff < 0 {
		diff = -diff
	}
	return int(diff.Hours() / 24)
}
