package tui

import (
	"errors"
	"os"
	"os/signal"
	"sync/atomic"
	"syscall"

	tea "charm.land/bubbletea/v2"

	"github.com/lein3000zzz/lein3000-ui-cli-go/internal/bridge"
	"github.com/lein3000zzz/lein3000-ui-cli-go/internal/input"
	"github.com/lein3000zzz/lein3000-ui-cli-go/internal/look"
	"github.com/lein3000zzz/lein3000-ui-cli-go/lein"
)

// ErrNoTerminal means there is no terminal to fill.
var ErrNoTerminal = errors.New("a full-screen app needs a terminal")

// Tests replace these.
var (
	stdin           = os.Stdin // As it is, so that tea.ExecProcess can hand it on.
	inputIsTerminal = func(env []string) bool { return look.IsTerminal(stdin, env) }
)

// Run runs an app until it quits, and returns its last model. Return
// tea.Interrupt from Update on Ctrl+C, and tea.Quit for any other way out.
//
// The error is lein.ErrCancelled after Ctrl+C, lein.ErrTerminated after SIGTERM,
// and ErrNoTerminal at once if the output or the input isn't a terminal.
// lein.Report knows what to do with each.
func Run(app tea.Model, options ...tea.ProgramOption) (tea.Model, error) {
	s := bridge.Open()
	if !s.FullTerminal || !inputIsTerminal(s.Env) {
		return app, ErrNoTerminal
	}
	program := tea.NewProgram(app, append(append(Options(), tea.WithInput(stdin)), options...)...)

	// Bubble Tea ends the app on SIGTERM as on any other quit, so remember it.
	terminated := make(chan os.Signal, 1)
	signal.Notify(terminated, syscall.SIGTERM)
	defer signal.Stop(terminated)

	// It doesn't notice that the terminal is gone, and would wait for keys
	// forever where SIGHUP is ignored, as under nohup.
	hungUp, done := make(chan os.Signal, 1), make(chan struct{})
	signal.Notify(hungUp, syscall.SIGHUP)
	defer signal.Stop(hungUp)
	defer close(done)
	var gone atomic.Bool
	go func() {
		select {
		case <-hungUp:
			gone.Store(true)
			program.Kill()
		case <-done:
		}
	}()

	last, err := program.Run()
	switch {
	case gone.Load():
		return last, input.ErrGone
	case errors.Is(err, tea.ErrInterrupted):
		return last, lein.ErrCancelled
	case err != nil:
		return last, err
	}
	select {
	case <-terminated:
		return last, lein.ErrTerminated
	default:
		return last, nil
	}
}
