//go:build !windows

package tui

import (
	"errors"
	"os"
	"os/exec"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/creack/pty"

	"github.com/lein3000zzz/lein3000-ui-cli-go/internal/bridge"
	"github.com/lein3000zzz/lein3000-ui-cli-go/internal/input"
	"github.com/lein3000zzz/lein3000-ui-cli-go/lein"
)

// leaver quits on q, is interrupted by Ctrl+C, panics on p, and on x runs a
// command that needs the terminal.
type leaver struct{}

type ran struct{ err error }

func (l leaver) Init() tea.Cmd { return nil }
func (l leaver) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if k, ok := msg.(tea.KeyPressMsg); ok {
		switch k.String() {
		case "q":
			return l, tea.Quit
		case "ctrl+c":
			return l, tea.Interrupt
		case "p":
			panic("on purpose")
		case "x":
			return l, tea.ExecProcess(exec.Command("sh", "-c", "test -t 0 && test -t 1"), func(err error) tea.Msg { return ran{err} })
		}
	}
	if r, ok := msg.(ran); ok {
		if r.err != nil {
			return l, tea.Interrupt // Not what the test wants to see.
		}
		return l, tea.Quit
	}
	return l, nil
}
func (l leaver) View() tea.View { return Screen("here") }

func TestRun(t *testing.T) {
	kill := func(s syscall.Signal) func(*os.File) {
		return func(*os.File) { _ = syscall.Kill(os.Getpid(), s) }
	}
	keys := func(s string) func(*os.File) {
		return func(f *os.File) { _, _ = f.WriteString(s) }
	}
	for _, tt := range []struct {
		name  string
		leave func(*os.File)
		want  error
	}{
		{"quit", keys("q"), nil},
		{"ctrl+c", keys("\x03"), lein.ErrCancelled},
		{"SIGINT", kill(syscall.SIGINT), lein.ErrCancelled},
		{"SIGTERM", kill(syscall.SIGTERM), lein.ErrTerminated},
		{"SIGHUP", kill(syscall.SIGHUP), input.ErrGone},
		{"panic", keys("p"), tea.ErrProgramPanic},
		{"a command in the terminal", keys("x"), nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			outside, inside, err := pty.Open()
			if err != nil {
				t.Skipf("no terminal to test with: %v", err)
			}
			got, shown := make(chan string, 1), make(chan struct{})
			var once sync.Once
			go func() {
				var all strings.Builder
				b := make([]byte, 4096)
				for {
					n, err := outside.Read(b)
					all.Write(b[:n])
					if strings.Contains(string(b[:n]), "\x1b[c") {
						_, _ = outside.WriteString("\x1b[?1;2c")
					}
					if strings.Contains(all.String(), "here") {
						once.Do(func() { close(shown) })
					}
					if err != nil || strings.Contains(all.String(), "THE END") {
						got <- all.String()
						return
					}
				}
			}()
			before, beforeInput := lein.Default(), stdin
			defer func() { stdin = beforeInput; lein.SetDefault(before) }()
			stdin = inside
			lein.SetDefault(lein.New(lein.WithOutputs(inside, inside), lein.WithEnv([]string{"TERM=xterm-256color"})))

			result := make(chan error, 1)
			go func() { _, err := Run(leaver{}); result <- err }()
			select {
			case <-shown:
			case <-time.After(5 * time.Second):
				t.Fatal("nothing was drawn")
			}
			tt.leave(outside)
			select {
			case err := <-result:
				if !errors.Is(err, tt.want) || tt.want == nil && err != nil {
					t.Errorf("got %v, want %v", err, tt.want)
				}
			case <-time.After(5 * time.Second):
				t.Fatal("still running")
			}
			_, _ = inside.WriteString("THE END")
			if out := <-got; !strings.Contains(out, "\x1b[?1049l") {
				t.Errorf("the screen wasn't given back: %q", out)
			}
			// The inside stays open: after a command, Bubble Tea looks at its size
			// once more in the background, and may do so after Run returned.
			_ = outside.Close()
		})
	}
}

func TestRunWithoutATerminal(t *testing.T) {
	use(t, true)
	before, beforeCheck := bridge.Open, inputIsTerminal
	defer func() { bridge.Open, inputIsTerminal = before, beforeCheck }()
	for _, tt := range []struct{ output, input bool }{{false, false}, {false, true}, {true, false}} {
		inputIsTerminal = func([]string) bool { return tt.input }
		bridge.Open = func() bridge.Screen {
			s := before()
			s.FullTerminal = tt.output
			return s
		}
		if _, err := Run(leaver{}, tea.WithInput(strings.NewReader("q"))); !errors.Is(err, ErrNoTerminal) {
			t.Errorf("output %v, input %v: got %v", tt.output, tt.input, err)
		}
	}
}
