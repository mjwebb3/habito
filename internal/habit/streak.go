package habit

import (
	"sort"
	"time"
)

// CurrentStreak returns the number of consecutive days ending on `today`
// (or yesterday if today isn't marked yet) that the habit has been done.
//
// We accept "yesterday" as the latest valid day so that someone running
// `habito streak` in the morning before they've done anything still sees
// a non-zero streak. As soon as today ends without a `done`, the streak
// resets.
func CurrentStreak(h *Habit, today time.Time) int {
	if len(h.Days) == 0 {
		return 0
	}
	set := make(map[string]struct{}, len(h.Days))
	for _, d := range h.Days {
		set[d] = struct{}{}
	}

	cur := today
	if _, ok := set[cur.Format(DateLayout)]; !ok {
		cur = cur.AddDate(0, 0, -1)
		if _, ok := set[cur.Format(DateLayout)]; !ok {
			return 0
		}
	}

	n := 0
	for {
		if _, ok := set[cur.Format(DateLayout)]; !ok {
			break
		}
		n++
		cur = cur.AddDate(0, 0, -1)
	}
	return n
}

// LongestStreak returns the longest run of consecutive done days ever.
func LongestStreak(h *Habit) int {
	if len(h.Days) == 0 {
		return 0
	}
	days := make([]string, len(h.Days))
	copy(days, h.Days)
	sort.Strings(days)

	best, run := 1, 1
	for i := 1; i < len(days); i++ {
		prev, _ := time.Parse(DateLayout, days[i-1])
		cur, _ := time.Parse(DateLayout, days[i])
		if cur.Sub(prev) == 24*time.Hour {
			run++
			if run > best {
				best = run
			}
		} else {
			run = 1
		}
	}
	return best
}
