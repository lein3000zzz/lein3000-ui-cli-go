//go:build !windows

package look

import (
	"os"
	"testing"

	"github.com/charmbracelet/colorprofile"
	"github.com/creack/pty"
)

// terminal opens a real one, 100 columns by 30 rows.
func terminal(t *testing.T) *os.File {
	outside, inside, err := pty.Open()
	if err != nil {
		t.Skipf("no terminal to test with: %v", err)
	}
	t.Cleanup(func() { _, _ = outside.Close(), inside.Close() })
	if err := pty.Setsize(inside, &pty.Winsize{Cols: 100, Rows: 30}); err != nil {
		t.Fatal(err)
	}
	return inside
}

func TestDetectTerminal(t *testing.T) {
	tty := terminal(t)
	for _, tt := range []struct {
		name     string
		env      []string
		want     colorprofile.Profile
		terminal bool
	}{
		{"256 colours", []string{"TERM=xterm-256color"}, colorprofile.ANSI256, true},
		{"16 million", []string{"TERM=xterm-256color", "COLORTERM=truecolor"}, colorprofile.TrueColor, true},
		{"NO_COLOR", []string{"TERM=xterm-256color", "NO_COLOR=yes"}, colorprofile.ASCII, true},
		{"NO_COLOR wins", []string{"TERM=xterm-256color", "NO_COLOR=1", "CLICOLOR_FORCE=1"}, colorprofile.ASCII, true},
		{"the last value counts", []string{"NO_COLOR=1", "TERM=xterm-256color", "NO_COLOR="}, colorprofile.ANSI256, true},
		{"dumb", []string{"TERM=dumb", "COLORTERM=truecolor"}, colorprofile.NoTTY, false},
		{"empty TERM", []string{"TERM=", "COLORTERM=truecolor"}, colorprofile.NoTTY, false},
		{"no TERM", []string{"COLORTERM=truecolor"}, colorprofile.NoTTY, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, terminal := Detect(tty, tt.env)
			if got != tt.want || terminal != tt.terminal {
				t.Errorf("got %v, terminal %v, want %v, %v", got, terminal, tt.want, tt.terminal)
			}
		})
	}
}

func TestSize(t *testing.T) {
	if columns, rows := Size(terminal(t)); columns != 100 || rows != 30 {
		t.Errorf("got %d by %d", columns, rows)
	}
}
