package main

import (
	"math"
	"os"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"

	"github.com/lein3000zzz/lein3000-ui-cli-go/internal/look"
	"github.com/lein3000zzz/lein3000-ui-cli-go/lein/tui"
)

const (
	spinEvery = 70 * time.Millisecond
	spinSteps = 36 // For a full turn.
)

// home is the menu, with the gorilla beside it.
type home struct {
	columns, rows int
	profile       colorprofile.Profile
	list          *tui.List
	step          int
	chosen        string // Empty to quit.
}

type spinMsg struct{}

func spin() tea.Cmd {
	return tea.Tick(spinEvery, func(time.Time) tea.Msg { return spinMsg{} })
}

func newHome() *home {
	profile, _ := look.Detect(os.Stdout, os.Environ())
	return &home{profile: profile, list: tui.NewList("Printed pieces", "Questions", "Full-screen pieces")}
}

func (h *home) Init() tea.Cmd { return spin() }

func (h *home) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		h.columns, h.rows = msg.Width, msg.Height
	case spinMsg:
		h.step++
		return h, spin()
	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c":
			return h, tea.Interrupt
		case "q", "esc":
			return h, tea.Quit
		case "enter":
			h.chosen = []string{"print", "ask", "full"}[h.list.At()]
			return h, tea.Quit
		}
		h.list.Update(msg)
	}
	return h, nil
}

func (h *home) View() tea.View {
	frame := tui.Frame{Title: "lein3000-ui-cli-go", Keys: tui.Keys("↑↓", "move", "enter", "open", "q", "quit")}
	columns, rows := frame.Body(h.columns, h.rows)
	const listColumns, apart = 24, 4
	if columns < gorillaColumns+apart+listColumns || rows < gorillaRows+1 {
		return tui.Screen(frame.View(h.columns, h.rows, "\n"+h.list.View(columns, rows-1)))
	}

	picture := strings.Split(drawGorilla(2*math.Pi*float64(h.step)/spinSteps, h.profile), "\n")
	menu := strings.Split(h.list.View(listColumns, gorillaRows), "\n")
	top := (gorillaRows - len(menu)) / 2
	for i := range picture {
		if at := i - top; at >= 0 && at < len(menu) {
			picture[i] += strings.Repeat(" ", apart) + menu[at]
		}
	}
	return tui.Screen(frame.View(h.columns, h.rows, "\n"+strings.Join(picture, "\n")))
}
