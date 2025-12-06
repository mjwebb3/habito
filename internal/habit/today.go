package habit

import "time"

// Today returns today's date in the user's local timezone, formatted as
// YYYY-MM-DD. We pin to local time deliberately so a habit done at 11pm
// PST doesn't get filed under tomorrow when the system clock is UTC.
func Today() string {
	return time.Now().Local().Format(DateLayout)
}
