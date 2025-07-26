package habit

import (
	"sort"
	"strings"
	"time"
)

// DateLayout is the canonical YYYY-MM-DD storage format.
const DateLayout = "2006-01-02"

// Habit is a single tracked routine plus the days it has been completed.
type Habit struct {
	ID      string    `json:"id"`
	Name    string    `json:"name"`
	Created time.Time `json:"created"`
	Days    []string  `json:"days"`
}

// Slug derives a stable, lowercase id from a habit name.
func Slug(name string) string {
	s := strings.ToLower(strings.TrimSpace(name))
	var b strings.Builder
	prevDash := false
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
			prevDash = false
		case r == ' ' || r == '-' || r == '_':
			if !prevDash && b.Len() > 0 {
				b.WriteRune('-')
				prevDash = true
			}
		}
	}
	return strings.TrimRight(b.String(), "-")
}

// HasDay returns true if the habit has been marked complete on the given date.
func (h *Habit) HasDay(d string) bool {
	for _, x := range h.Days {
		if x == d {
			return true
		}
	}
	return false
}

// Mark adds a date if not already present. Idempotent.
func (h *Habit) Mark(d string) {
	if h.HasDay(d) {
		return
	}
	h.Days = append(h.Days, d)
	sort.Strings(h.Days)
}

// Unmark removes a date if present. Idempotent.
func (h *Habit) Unmark(d string) {
	out := h.Days[:0]
	for _, x := range h.Days {
		if x != d {
			out = append(out, x)
		}
	}
	h.Days = out
}
