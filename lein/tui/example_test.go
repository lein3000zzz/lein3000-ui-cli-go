package tui_test

import (
	"os"

	tea "charm.land/bubbletea/v2"

	"github.com/lein3000zzz/lein3000-ui-cli-go/lein"
	"github.com/lein3000zzz/lein3000-ui-cli-go/lein/tui"
)

type app struct {
	columns, rows int
	list          *tui.List
}

func (a *app) Init() tea.Cmd { return nil }

func (a *app) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		a.columns, a.rows = msg.Width, msg.Height
	case tea.KeyPressMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return a, tea.Quit
		}
		a.list.Update(msg)
	}
	return a, nil
}

func (a *app) View() tea.View {
	frame := tui.Frame{Title: "Projects", Keys: tui.Keys("↑↓", "move", "q", "quit")}
	columns, rows := frame.Body(a.columns, a.rows)
	return tui.Screen(frame.View(a.columns, a.rows, a.list.View(columns, rows)))
}

// A whole app: a list in a frame.
func Example() {
	a := &app{list: tui.NewList("my-service", "search", "billing")}
	if _, err := tea.NewProgram(a, tui.Options()...).Run(); err != nil {
		lein.Error(err)
		os.Exit(1)
	}
}
