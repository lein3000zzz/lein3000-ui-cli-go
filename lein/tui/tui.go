// Package tui has styled pieces for full-screen Bubble Tea apps.
// docs/terminal.md shows how each looks.
//
// An app is a normal Bubble Tea program. Its model keeps the pieces it needs,
// hands them messages in Update, and puts what they draw into a Frame in View.
// The example below is a whole one.
//
// Colours come from lein.Default. This package is new and likely to change.
package tui

import (
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/lein3000zzz/lein3000-ui-cli-go/internal/bridge"
	"github.com/lein3000zzz/lein3000-ui-cli-go/internal/draw"
	"github.com/lein3000zzz/lein3000-ui-cli-go/internal/look"
	_ "github.com/lein3000zzz/lein3000-ui-cli-go/lein" // Sets bridge.Open.
)

func theme() look.Theme { return bridge.Open().FullTheme }

// Options returns what a program needs to show the same colours as the rest of
// the tool. Run already uses them.
func Options() []tea.ProgramOption {
	s := bridge.Open()
	return []tea.ProgramOption{
		tea.WithOutput(s.Full),
		tea.WithEnvironment(s.Env),
		tea.WithColorProfile(s.FullTheme.Profile),
	}
}

// Screen returns a view that fills the terminal and leaves what was there before
// untouched.
func Screen(content string) tea.View {
	v := tea.NewView(content)
	v.AltScreen = true
	// Tells which key it is on any layout, so that "ctrl+c" matches on all.
	v.KeyboardEnhancements.ReportAlternateKeys = true
	return v
}

// Keys returns a line of key hints for a Frame, from keys and what they do:
//
//	tui.Keys("↑↓", "move", "q", "quit")
func Keys(keysAndActions ...string) string {
	var b strings.Builder
	for i, s := range keysAndActions {
		switch {
		case i == 0:
		case i%2 == 0:
			b.WriteString(draw.Gap)
		default:
			b.WriteString(" ")
		}
		b.WriteString(look.PlainLine(s))
	}
	return b.String()
}

// Bar draws how far a piece of work has got.
func Bar(label string, done, total, columns int) string {
	return draw.Bar(theme(), look.Line(label), done, total, columns)
}

// A Frame is what surrounds every page of an app: a title, a status on the
// right, and key hints at the bottom.
type Frame struct {
	Title  string
	Status string
	Keys   string // See the function Keys.
}

// The title, the line under it, an empty line and the keys.
const frameRows = 4

// Body returns how much room a terminal of this size leaves inside the frame.
func (f Frame) Body(columns, rows int) (bodyColumns, bodyRows int) {
	return max(0, columns), max(0, rows-frameRows)
}

// View draws the frame around body, which is cut or filled to fit.
func (f Frame) View(columns, rows int, body string) string {
	if columns <= 0 || rows <= 0 {
		return ""
	}
	t := theme()
	title, status := look.Cut(look.PlainLine(f.Title), columns), look.PlainLine(f.Status)
	head := t.Strong(title)
	// Without room for both, the title stays.
	if apart := columns - look.Width(title) - look.Width(status); status != "" && (apart >= len(draw.Gap) || title == "" && apart >= 0) {
		head += strings.Repeat(" ", apart) + t.Dim(status)
	}

	_, bodyRows := f.Body(columns, rows)
	lines := append([]string{head, t.Dim(strings.Repeat("─", columns))}, fill(body, columns, bodyRows)...)
	lines = append(lines, "", t.Dim(look.Cut(look.PlainLine(f.Keys), columns)))
	// On a terminal too small for all of it, the title and the keys go last.
	if len(lines) > rows {
		lines = append(lines[:max(0, rows-1)], lines[len(lines)-1])
	}
	return strings.Join(lines, "\n")
}

// fill cuts or fills text to exactly rows lines.
func fill(text string, columns, rows int) []string {
	out := make([]string, rows)
	i := 0
	for line := range strings.SplitSeq(text, "\n") {
		if i == rows {
			break
		}
		out[i] = look.Cut(line, columns)
		i++
	}
	return out
}
