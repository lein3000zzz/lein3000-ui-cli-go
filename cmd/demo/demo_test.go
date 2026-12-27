package main

import (
	"bytes"
	"errors"
	"math"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"

	"github.com/lein3000zzz/lein3000-ui-cli-go/internal/look"
	"github.com/lein3000zzz/lein3000-ui-cli-go/lein"
	"github.com/lein3000zzz/lein3000-ui-cli-go/lein/tui"
)

func TestGorillaKeepsItsSize(t *testing.T) {
	for _, profile := range []colorprofile.Profile{colorprofile.ASCII, colorprofile.ANSI256, colorprofile.TrueColor} {
		for step := range spinSteps {
			lines := strings.Split(drawGorilla(2*math.Pi*float64(step)/spinSteps, profile), "\n")
			if len(lines) != gorillaRows {
				t.Fatalf("step %d has %d rows", step, len(lines))
			}
			empty := true
			for _, line := range lines {
				if look.Width(line) != gorillaColumns {
					t.Fatalf("step %d has a line of %d columns", step, look.Width(line))
				}
				empty = empty && strings.TrimSpace(line) == ""
			}
			if empty {
				t.Errorf("the gorilla is gone at step %d", step)
			}
		}
	}
}

func TestGorillaIsMirroredFromBehind(t *testing.T) {
	front := strings.Split(drawGorilla(0, colorprofile.ASCII), "\n")
	back := strings.Split(drawGorilla(math.Pi, colorprofile.ASCII), "\n")
	for i := range front {
		r := []rune(front[i])
		for a, b := 0, len(r)-1; a < b; a, b = a+1, b-1 {
			r[a], r[b] = r[b], r[a]
		}
		if string(r) != back[i] {
			t.Fatalf("row %d is %q from behind, want %q", i, back[i], string(r))
		}
	}
}

func TestPrintingWithoutATerminal(t *testing.T) {
	before, beforePause := lein.Default(), pause
	defer func() { lein.SetDefault(before); pause = beforePause }()
	pause = 0
	var out, err bytes.Buffer
	lein.SetDefault(lein.New(lein.WithOutputs(&out, &err), lein.WithEnv(nil)))
	if e := run(nil); e != nil {
		t.Fatal(e)
	}
	if strings.Contains(out.String()+err.String(), "\x1b") {
		t.Error("escape codes in a file")
	}
	for _, want := range []string{"bge-m3", "hybrid", "main.go", "nk_7f3a91c2", "■ Table"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("stdout lacks %q", want)
		}
	}
	for _, want := range []string{"Copying pages: 40 of 40", "■ Write the files  14 files", "error: ", "■ Notice and error"} {
		if !strings.Contains(err.String(), want) {
			t.Errorf("stderr lacks %q", want)
		}
	}
}

func TestUnknownDemo(t *testing.T) {
	for _, args := range [][]string{{"x"}, {"print", "ask"}} {
		if run(args) == nil {
			t.Errorf("%q is accepted", args)
		}
	}
}

func TestScreensFitAnySize(t *testing.T) {
	h, p := newHome(), newPages()
	models := map[string]tea.Model{"home": h, "pages": p}
	for name, m := range models {
		for range 5 {
			for columns := 1; columns < 90; columns += 4 {
				for rows := 1; rows < 30; rows++ {
					m.Update(tea.WindowSizeMsg{Width: columns, Height: rows})
					lines := strings.Split(m.View().Content, "\n")
					if len(lines) != rows {
						t.Fatalf("%s has %d rows at %d by %d", name, len(lines), columns, rows)
					}
					for _, line := range lines {
						if look.Width(line) > columns {
							t.Fatalf("%s is %d wide at %d by %d", name, look.Width(line), columns, rows)
						}
					}
				}
			}
			m.Update(tea.KeyPressMsg{Code: tea.KeyTab})
		}
	}
}

func TestCtrlCInterrupts(t *testing.T) {
	for name, m := range map[string]tea.Model{"home": newHome(), "pages": newPages()} {
		_, cmd := m.Update(tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl})
		if cmd == nil || cmd() != (tea.InterruptMsg{}) {
			t.Errorf("%s doesn't take Ctrl+C for a cancel", name)
		}
	}
}

func TestFullScreenNeedsATerminal(t *testing.T) {
	before := lein.Default()
	defer lein.SetDefault(before)
	var out bytes.Buffer
	lein.SetDefault(lein.New(lein.WithOutputs(&out, &out), lein.WithEnv(nil)))
	if err := run([]string{"full"}); !errors.Is(err, tui.ErrNoTerminal) || out.Len() > 0 {
		t.Errorf("got %v and output %q", err, out.String())
	}
}

func TestFields(t *testing.T) {
	p := newPages()
	p.tabs.Select(fieldPage)
	p.Update(tea.KeyPressMsg{Code: 'a', Text: "a"})
	p.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	p.Update(tea.KeyPressMsg{Code: 'b', Text: "b"})
	if got := p.fields[0].Value() + "," + p.fields[1].Value(); got != "a,b" {
		t.Errorf("typed %q", got)
	}
	// The cursor is on the field, or nowhere if that doesn't show.
	for rows := 1; rows < 20; rows++ {
		p.Update(tea.WindowSizeMsg{Width: 60, Height: rows})
		v := p.View()
		lines := strings.Split(v.Content, "\n")
		switch shows := strings.Contains(v.Content, "Password"); {
		case v.Cursor == nil && shows:
			t.Errorf("no cursor at %d rows", rows)
		case v.Cursor != nil && !strings.Contains(lines[v.Cursor.Y], "Password"):
			t.Errorf("at %d rows the cursor is on %q", rows, lines[v.Cursor.Y])
		}
	}
}

func TestLeavingAsksFirst(t *testing.T) {
	p := newPages()
	p.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	if p.dialog == nil {
		t.Fatal("no dialog")
	}
	p.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if p.dialog != nil {
		t.Error("still asking after an answer")
	}
	p.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	p.Update(tea.KeyPressMsg{Code: tea.KeyRight})
	_, cmd := p.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if cmd == nil || cmd() != (tea.QuitMsg{}) {
		t.Error("choosing to leave doesn't")
	}
}
