package habit

import (
	"testing"
	"time"
)

func mustDate(t *testing.T, s string) time.Time {
	t.Helper()
	d, err := time.Parse(DateLayout, s)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestCurrentStreak_TodayMarked(t *testing.T) {
	h := &Habit{Days: []string{"2025-10-04", "2025-10-05", "2025-10-06"}}
	got := CurrentStreak(h, mustDate(t, "2025-10-06"))
	if got != 3 {
		t.Errorf("got %d, want 3", got)
	}
}

func TestCurrentStreak_TodayMissingButYesterdayDone(t *testing.T) {
	h := &Habit{Days: []string{"2025-10-04", "2025-10-05"}}
	got := CurrentStreak(h, mustDate(t, "2025-10-06"))
	if got != 2 {
		t.Errorf("got %d, want 2 (grace day)", got)
	}
}

func TestCurrentStreak_GapResets(t *testing.T) {
	h := &Habit{Days: []string{"2025-10-01", "2025-10-04"}}
	got := CurrentStreak(h, mustDate(t, "2025-10-04"))
	if got != 1 {
		t.Errorf("got %d, want 1", got)
	}
}

func TestCurrentStreak_TwoDaysMissing(t *testing.T) {
	h := &Habit{Days: []string{"2025-10-04"}}
	got := CurrentStreak(h, mustDate(t, "2025-10-06"))
	if got != 0 {
		t.Errorf("got %d, want 0 (grace is 1 day)", got)
	}
}

func TestLongestStreak(t *testing.T) {
	h := &Habit{Days: []string{
		"2025-10-01",
		"2025-10-02", "2025-10-03", "2025-10-04",
		"2025-10-08",
		"2025-10-10", "2025-10-11",
	}}
	if got := LongestStreak(h); got != 4 {
		t.Errorf("got %d, want 4", got)
	}
}
