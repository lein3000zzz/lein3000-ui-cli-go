package tui

import (
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/lein3000zzz/lein3000-ui-cli-go/internal/draw"
	"github.com/lein3000zzz/lein3000-ui-cli-go/internal/look"
)

const nothing = "Nothing here."

// cursor is a place in a list of things.
type cursor struct {
	at, page int
}

func (c *cursor) update(msg tea.Msg, n int) bool {
	key, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return false
	}
	at, moves := draw.Move(key.String(), c.at, n, c.page)
	if moves {
		c.at = at
	}
	return moves
}

func (c *cursor) set(i, n int) { c.at = max(0, min(i, n-1)) }

// view draws the lines around the cursor, with a mark at it.
func (c *cursor) view(t look.Theme, lines []string, columns, rows int) string {
	if rows <= 0 {
		return ""
	}
	if len(lines) == 0 {
		return t.Dim(look.Cut("  "+nothing, columns))
	}
	c.page = max(1, rows)
	from, to := draw.Window(c.at, len(lines), rows)
	var out []string
	for i := from; i < to; i++ {
		line := look.Cut(lines[i], columns-2)
		if i == c.at {
			out = append(out, t.Accent("› "+line))
		} else {
			out = append(out, "  "+line)
		}
	}
	return strings.Join(out, "\n")
}

// A List is a list of names, one of them current.
type List struct {
	items []string
	cursor
}

// NewList returns a list with the first item current.
func NewList(items ...string) *List {
	l := &List{}
	l.SetItems(items...)
	return l
}

// SetItems replaces the items. The same position stays current if it still
// exists.
func (l *List) SetItems(items ...string) {
	l.items = nil
	for _, item := range items {
		l.items = append(l.items, look.Line(item))
	}
	l.set(l.at, len(items))
}

// At returns the current position, or -1 if the list is empty.
func (l *List) At() int { return position(l.at, len(l.items)) }

// Select makes position i current, or the nearest there is.
func (l *List) Select(i int) { l.set(i, len(l.items)) }

// Update moves on the arrow keys, j and k, Ctrl+N and Ctrl+P, Home, End, Page Up
// and Page Down. It reports whether it used the message.
func (l *List) Update(msg tea.Msg) bool { return l.update(msg, len(l.items)) }

// View draws the part of the list that fits.
func (l *List) View(columns, rows int) string { return l.view(theme(), l.items, columns, rows) }

func position(at, n int) int {
	if n == 0 {
		return -1
	}
	return at
}

// A Table is a table with one of its rows current.
type Table struct {
	header []string
	rows   [][]string
	cursor

	// As laid out for columns, or 0 if that has to be done again.
	columns    int
	head, line string
	body       []string
}

// NewTable returns a table with the first row current. Columns of numbers go to
// the right.
func NewTable(header []string, rows ...[]string) *Table {
	t := &Table{header: slices.Clone(header)}
	t.SetRows(rows...)
	return t
}

// SetRows replaces the rows. The same position stays current if it still exists.
func (t *Table) SetRows(rows ...[]string) {
	t.rows = nil
	for _, row := range rows {
		t.rows = append(t.rows, slices.Clone(row))
	}
	t.set(t.at, len(rows))
	t.columns = 0
}

// At returns the current row, or -1 if there are none.
func (t *Table) At() int { return position(t.at, len(t.rows)) }

// Select makes row i current, or the nearest there is.
func (t *Table) Select(i int) { t.set(i, len(t.rows)) }

// Update moves like List.Update.
func (t *Table) Update(msg tea.Msg) bool { return t.update(msg, len(t.rows)) }

// View draws the header and the rows that fit under it. With no room for both,
// the current row stays.
func (t *Table) View(columns, rows int) string {
	style := theme()
	if width := max(1, columns-2); width != t.columns {
		t.columns = width
		t.head, t.line, t.body = draw.Table(t.header, t.rows, width)
	}
	if rows < 3 {
		return t.view(style, t.body, columns, rows)
	}
	return style.Dim(look.Cut("  "+t.head, columns)) + "\n" + style.Dim(look.Cut("  "+t.line, columns)) + "\n" +
		t.view(style, t.body, columns, rows-2)
}

// Tabs is a row of names, one of them current.
type Tabs struct {
	names []string
	at    int
}

// NewTabs returns tabs with the first one current.
func NewTabs(names ...string) *Tabs {
	t := &Tabs{}
	for _, name := range names {
		t.names = append(t.names, look.PlainLine(name))
	}
	return t
}

// At returns the current tab, or -1 if there are none.
func (t *Tabs) At() int { return position(t.at, len(t.names)) }

// Select makes tab i current, or the nearest there is.
func (t *Tabs) Select(i int) { t.at = max(0, min(i, len(t.names)-1)) }

// Update goes to the next tab on Tab and to the one before on Shift+Tab. It
// reports whether it used the message.
func (t *Tabs) Update(msg tea.Msg) bool {
	key, ok := msg.(tea.KeyPressMsg)
	if !ok || len(t.names) == 0 {
		return false
	}
	switch key.String() {
	case "tab":
		t.at = (t.at + 1) % len(t.names)
	case "shift+tab":
		t.at = (t.at + len(t.names) - 1) % len(t.names)
	default:
		return false
	}
	return true
}

// View draws the names and the line under them, two rows in all. If they don't
// all fit, it starts late enough to show the current one.
func (t *Tabs) View(columns int) string {
	style := theme()
	names, at := t.names, t.at
	for at > 0 && look.Width(strings.Join(names[:at+1], draw.Gap)) > columns {
		// The first shown gives way to a mark, unless it is one already.
		drop := 1
		if names[0] == more {
			drop = 2
		}
		if drop > at {
			names, at = names[at:], 0
			break
		}
		names, at = append([]string{more}, names[drop:]...), at-drop+1
	}

	if at < len(names)-1 && columns-look.Width(strings.Join(names[:at+1], draw.Gap)) < len(draw.Gap)+1 {
		names = names[:at+1] // The next one would cost the current one a letter.
	}

	var row, line strings.Builder
	used := 0
	for i, name := range names {
		if i > 0 {
			row.WriteString(draw.Gap)
			line.WriteString(style.Dim(strings.Repeat("─", len(draw.Gap))))
			used += len(draw.Gap)
		}
		width := look.Width(name)
		if i == at {
			row.WriteString(style.Strong(name))
			line.WriteString(style.Accent(strings.Repeat("━", width)))
		} else {
			row.WriteString(style.Dim(name))
			line.WriteString(style.Dim(strings.Repeat("─", width)))
		}
		used += width
	}
	if used < columns {
		line.WriteString(style.Dim(strings.Repeat("─", columns-used)))
	}
	return look.Cut(row.String(), columns) + "\n" + ansi.Truncate(line.String(), max(0, columns), "")
}

const more = "…"
