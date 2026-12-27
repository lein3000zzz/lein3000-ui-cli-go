package tui

import (
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/lein3000zzz/lein3000-ui-cli-go/internal/draw"
	"github.com/lein3000zzz/lein3000-ui-cli-go/internal/look"
)

// A Dialog asks something in the middle of the screen. Show it instead of the
// page behind it, and hand it the messages, until it is answered.
type Dialog struct {
	title, text string
	choices     []string
	at          int
}

// NewDialog returns a dialog with the first choice current. Make that the one
// that does no harm.
func NewDialog(title, text string, choices ...string) *Dialog {
	d := &Dialog{title: look.PlainLine(title), text: strings.TrimRight(look.Block(text), "\n")}
	for _, choice := range choices {
		d.choices = append(d.choices, look.PlainLine(choice))
	}
	return d
}

// Update moves between the choices with the arrow keys and Tab. Enter answers
// with the current one. Escape answers with -1.
func (d *Dialog) Update(msg tea.Msg) (choice int, answered bool) {
	key, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return -1, false
	}
	n := max(1, len(d.choices))
	switch key.String() {
	case "left", "up", "shift+tab":
		d.at = (d.at + n - 1) % n
	case "right", "down", "tab":
		d.at = (d.at + 1) % n
	case "enter":
		return position(d.at, len(d.choices)), true
	case "esc":
		return -1, true
	}
	return -1, false
}

// View draws the dialog in the middle of a space this big.
func (d *Dialog) View(columns, rows int) string {
	t := theme()
	room := max(1, columns-4)
	lines := []string{t.Strong(look.Cut(d.title, room))}
	if d.text != "" {
		lines = append(lines, strings.Split(look.TrimEnds(look.Wrap(d.text, room)), "\n")...)
	}
	if len(d.choices) > 0 {
		var row strings.Builder
		for i, choice := range d.choices {
			if i > 0 {
				row.WriteString(draw.Gap)
			}
			if i == d.at {
				row.WriteString(t.Accent("› " + choice))
			} else {
				row.WriteString("  " + choice)
			}
		}
		choices := row.String()
		if look.Width(choices) > room {
			// Too wide side by side, so one under another.
			choices = (&cursor{at: d.at}).view(t, d.choices, room, len(d.choices))
		}
		lines = append(lines, "")
		lines = append(lines, strings.Split(choices, "\n")...)
	}

	widest := 0
	for i, line := range lines {
		widest = max(widest, look.Width(line))
		if line != "" {
			lines[i] = "  " + line
		}
	}
	width := min(widest+5, max(1, columns))
	lines = append([]string{t.Accent("┌")}, lines...)
	lines = append(lines, strings.Repeat(" ", width-1)+t.Accent("┘"))

	left := strings.Repeat(" ", max(0, (columns-width)/2))
	for i, line := range lines {
		if line != "" {
			lines[i] = left + line
		}
	}
	return strings.Repeat("\n", max(0, (rows-len(lines))/2)) + strings.Join(lines, "\n")
}
