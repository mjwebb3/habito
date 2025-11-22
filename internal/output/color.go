package output

import (
	"os"

	"golang.org/x/term"
)

const (
	reset  = "\x1b[0m"
	green  = "\x1b[32m"
	dim    = "\x1b[2m"
	yellow = "\x1b[33m"
)

// useColor returns true if stdout looks like a terminal that can render
// ANSI escapes. Honors NO_COLOR (https://no-color.org).
func useColor() bool {
	if _, set := os.LookupEnv("NO_COLOR"); set {
		return false
	}
	return term.IsTerminal(int(os.Stdout.Fd()))
}

// Done formats a done-marker, green tick if color is available.
func Done() string {
	if useColor() {
		return green + "✓" + reset
	}
	return "✓"
}

// Skip formats a missed-marker, dim dot if color is available.
func Skip() string {
	if useColor() {
		return dim + "·" + reset
	}
	return "·"
}

// Warn formats a yellow warning marker.
func Warn(s string) string {
	if useColor() {
		return yellow + s + reset
	}
	return s
}
