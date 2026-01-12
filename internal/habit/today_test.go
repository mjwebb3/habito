package habit

import (
	"testing"
	"time"
)

func TestToday_MatchesLocal(t *testing.T) {
	want := time.Now().Local().Format(DateLayout)
	if got := Today(); got != want {
		t.Errorf("Today() = %q, want %q", got, want)
	}
}
