package tui

import (
	"fmt"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/lein3000zzz/lein3000-ui-cli-go/internal/look"
)

// A Scroll shows text that is longer than the screen.
type Scroll struct {
	source []string // The lines of the text, safe to print.
	follow bool     // Stay at the end.
	top    int      // The first line on screen, in lines.

	// The text wrapped to columns, and where in lines each line of source starts.
	columns, rows int
	lines         []string
	starts        []int
}

// NewScroll returns text to scroll through, from the start.
func NewScroll(text string) *Scroll {
	s := &Scroll{}
	s.SetText(text)
	return s
}

// SetText replaces the text and stays at the same place, or at the end after
// End. For a log that grows, use Append.
func (s *Scroll) SetText(text string) {
	s.source, s.lines, s.starts = nil, nil, nil
	s.add(text)
}

// Append adds lines at the end. It stays at the end if it was there, also when
// everything still fitted. However long the text is, it only costs the new
// lines.
func (s *Scroll) Append(text string) {
	if len(s.source) == 0 || s.rows > 0 && s.top >= s.last() {
		s.follow = true
	}
	s.add(text)
}

func (s *Scroll) add(text string) {
	if text = strings.TrimRight(look.Block(text), "\n"); text == "" {
		return
	}
	lines := strings.Split(text, "\n")
	s.source = append(s.source, lines...)
	if s.columns > 0 {
		s.wrap(lines)
	}
}

func (s *Scroll) wrap(source []string) {
	for _, line := range source {
		s.starts = append(s.starts, len(s.lines))
		s.lines = append(s.lines, strings.Split(look.WrapHard(line, s.columns), "\n")...)
	}
}

// layout fits the text to a size.
func (s *Scroll) layout(columns, rows int) {
	columns, rows = max(1, columns), max(0, rows)
	if columns != s.columns {
		// Keep the same line of the text on top, wherever it wraps to.
		at, found := slices.BinarySearch(s.starts, s.top)
		if !found {
			at--
		}
		s.columns, s.lines, s.starts = columns, nil, nil
		s.wrap(s.source)
		if at >= 0 && at < len(s.starts) {
			s.top = s.starts[at]
		}
	}
	s.rows = rows
	if s.follow || s.top > s.last() {
		s.top = s.last()
	}
}

func (s *Scroll) last() int { return max(0, len(s.lines)-s.rows) }

// End goes to the last line and stays there when the text changes.
func (s *Scroll) End() { s.follow = true }

// Update scrolls on the arrow keys, j and k, Home, End, Page Up, Page Down and
// Space. It reports whether it used the message.
func (s *Scroll) Update(msg tea.Msg) bool {
	key, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return false
	}
	page := max(1, s.rows-1)
	by := 0
	switch key.String() {
	case "up", "k":
		by = -1
	case "down", "j":
		by = 1
	case "pgup":
		by = -page
	case "pgdown", "space":
		by = page
	case "home":
		by = -len(s.lines)
	case "end":
		by = len(s.lines)
	default:
		return false
	}
	s.top = max(0, min(s.top+by, s.last()))
	s.follow = by >= 0 && s.top == s.last()
	return true
}

// View draws the part of the text that fits.
func (s *Scroll) View(columns, rows int) string {
	s.layout(columns, rows)
	return strings.Join(s.lines[s.top:min(len(s.lines), s.top+s.rows)], "\n")
}

// Position says which lines View shows at this size, for the status of a Frame:
// "1-20 of 240". It is empty when everything fits.
func (s *Scroll) Position(columns, rows int) string {
	s.layout(columns, rows)
	if s.rows == 0 || len(s.lines) <= s.rows {
		return ""
	}
	return fmt.Sprintf("%d-%d of %d", s.top+1, s.top+s.rows, len(s.lines))
}
