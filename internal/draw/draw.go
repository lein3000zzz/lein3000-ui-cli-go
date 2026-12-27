// Package draw draws what looks the same printed, in a question and in a
// full-screen app.
package draw

import (
	"fmt"
	"strings"
	"time"

	"github.com/lein3000zzz/lein3000-ui-cli-go/internal/look"
)

const (
	// Gap goes between things on one line.
	Gap = "  "
	// FrameEvery is how long one frame of an animation shows.
	FrameEvery = 300 * time.Millisecond

	barCells = 20
)

// Cells draws a row of cells, the first ones lit.
func Cells(t look.Theme, lit, all int) string {
	return t.Accent(strings.Repeat("■", lit)) + t.Dim(strings.Repeat("□", all-lit))
}

// Bar draws a label, 20 cells and a count. The label is cut to fit columns, and
// the cells go if there is no room for them.
func Bar(t look.Theme, label string, done, total, columns int) string {
	done, total = max(0, done), max(0, total)
	lit := barCells
	if done < total {
		// In floats, because a count of bytes times 20 can overflow an int.
		lit = min(barCells-1, int(float64(done)/float64(total)*barCells))
	}
	count := t.Dim(fmt.Sprintf("%d of %d", done, total))
	bar := Cells(t, lit, barCells) + Gap + count
	if look.Width(bar) > columns {
		bar = look.Cut(count, columns)
	}
	if label = look.Cut(label, columns-look.Width(Gap+bar)); label == "" {
		return bar
	}
	return label + Gap + bar
}

// Loading draws a loading line as it is after some time.
func Loading(t look.Theme, text string, after time.Duration) string {
	return Cells(t, int(after/FrameEvery)%4, 3) + Gap + text
}

// Window returns which of n items to show in rows lines, with item at in view.
func Window(at, n, rows int) (from, to int) {
	if rows >= n {
		return 0, n
	}
	rows = max(1, rows)
	from = min(max(0, at-rows/2), n-rows)
	return from, from + rows
}

// Move returns where a key goes in a list of n items, and whether it is a key
// for moving. Single steps go round at the ends, and pages stop there.
func Move(key string, at, n, page int) (int, bool) {
	if n == 0 {
		return 0, false
	}
	switch key {
	case "up", "k", "ctrl+p":
		return (at + n - 1) % n, true
	case "down", "j", "ctrl+n":
		return (at + 1) % n, true
	case "home":
		return 0, true
	case "end":
		return n - 1, true
	case "pgup":
		return max(0, at-max(1, page)), true
	case "pgdown":
		return min(n-1, at+max(1, page)), true
	}
	return at, false
}
