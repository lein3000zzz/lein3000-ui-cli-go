package main

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/lein3000zzz/lein3000-ui-cli-go/lein/tui"
)

// pages shows the full-screen pieces, one tab each.
type pages struct {
	columns, rows int

	tabs    *tui.Tabs
	list    *tui.List
	table   *tui.Table
	fields  [2]*tui.Field
	field   int // The one that takes keys.
	text    *tui.Scroll
	loading *tui.Loading
	dialog  *tui.Dialog
}

const (
	listPage = iota
	tablePage
	fieldPage
	textPage
)

func newPages() *pages {
	var log strings.Builder
	for i := range 200 {
		fmt.Fprintf(&log, "%03d  copied page %d of 200\n", i+1, i+1)
	}
	p := &pages{
		tabs: tui.NewTabs("List", "Table", "Field", "Long text"),
		list: tui.NewList("my-service", "search", "billing", "orders", "accounts"),
		table: tui.NewTable([]string{"mode", "nDCG@10", "MRR@10"},
			[]string{"hybrid", "0.812", "0.774"}, []string{"dense", "0.781", "0.741"}, []string{"bm25", "0.702", "0.688"}),
		fields:  [2]*tui.Field{tui.NewField("Name    ", "my-service"), tui.NewHiddenField("Password")},
		text:    tui.NewScroll(log.String()),
		loading: tui.NewLoading("Watching for changes"),
	}
	p.fields[0].Focus()
	return p
}

func (p *pages) Init() tea.Cmd { return p.loading.Init() }

func (p *pages) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if size, ok := msg.(tea.WindowSizeMsg); ok {
		p.columns, p.rows = size.Width, size.Height
	}
	key, isKey := msg.(tea.KeyPressMsg)
	switch {
	case isKey && key.String() == "ctrl+c":
		return p, tea.Interrupt
	case p.dialog != nil:
		choice, answered := p.dialog.Update(msg)
		if answered {
			p.dialog = nil
		}
		if choice == 1 {
			return p, tea.Quit
		}
	case isKey && key.String() == "esc":
		p.dialog = tui.NewDialog("Leave the demo?", "Nothing here is real, so nothing gets lost.", "Stay", "Leave")
	case p.tabs.Update(msg):
	case p.tabs.At() == listPage:
		p.list.Update(msg)
	case p.tabs.At() == tablePage:
		p.table.Update(msg)
	case p.tabs.At() == fieldPage:
		if isKey && (key.String() == "up" || key.String() == "down" || key.String() == "enter") {
			p.fields[p.field].Blur()
			p.field = 1 - p.field
			p.fields[p.field].Focus()
			break
		}
		return p, tea.Batch(p.fields[p.field].Update(msg), p.loading.Update(msg))
	case p.tabs.At() == textPage:
		p.text.Update(msg)
	}
	return p, p.loading.Update(msg)
}

func (p *pages) View() tea.View {
	frame := tui.Frame{Title: "Full-screen pieces", Keys: tui.Keys("↑↓", "move", "tab", "next", "esc", "leave")}
	columns, rows := frame.Body(p.columns, p.rows)
	if p.dialog != nil {
		frame.Keys = tui.Keys("←→", "move", "enter", "choose", "esc", "stay")
		return tui.Screen(frame.View(p.columns, p.rows, p.dialog.View(columns, rows)))
	}

	above := p.tabs.View(columns) + "\n\n"
	room := max(0, rows-3)
	var page string
	var cursor *tea.Cursor
	switch p.tabs.At() {
	case listPage:
		page = p.list.View(columns, max(1, room-3)) + "\n\n" + p.loading.View(columns) + "\n" + tui.Bar("Copying pages", 7, 10, columns)
	case tablePage:
		page = p.table.View(columns, room)
	case fieldPage:
		var lines [2]string
		for i, field := range p.fields {
			var at *tea.Cursor
			if lines[i], at = field.View(columns); at != nil && i < room {
				cursor = at
				cursor.Y += i
			}
		}
		page = strings.Join(lines[:], "\n")
	case textPage:
		page = p.text.View(columns, room)
		frame.Status = p.text.Position(columns, room)
	}
	view := tui.Screen(frame.View(p.columns, p.rows, above+page))
	if cursor != nil {
		cursor.Y += 5 // Under the title, its line, the tabs, theirs and an empty line.
		view.Cursor = cursor
	}
	return view
}
