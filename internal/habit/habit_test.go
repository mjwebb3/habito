package habit

import "testing"

func TestSlug(t *testing.T) {
	cases := map[string]string{
		"Morning Walk":   "morning-walk",
		"  read   book ": "read-book",
		"DRINK_WATER":    "drink-water",
		"meditate":       "meditate",
		"!!!":            "",
	}
	for in, want := range cases {
		if got := Slug(in); got != want {
			t.Errorf("Slug(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestMarkUnmarkIdempotent(t *testing.T) {
	h := Habit{ID: "x"}
	h.Mark("2025-08-01")
	h.Mark("2025-08-01")
	if len(h.Days) != 1 {
		t.Errorf("Mark should be idempotent, got %v", h.Days)
	}
	h.Unmark("2025-08-01")
	h.Unmark("2025-08-01")
	if len(h.Days) != 0 {
		t.Errorf("Unmark should be idempotent, got %v", h.Days)
	}
}

func TestMarkSorted(t *testing.T) {
	h := Habit{ID: "x"}
	h.Mark("2025-08-03")
	h.Mark("2025-08-01")
	h.Mark("2025-08-02")
	if h.Days[0] != "2025-08-01" || h.Days[2] != "2025-08-03" {
		t.Errorf("days not sorted: %v", h.Days)
	}
}
