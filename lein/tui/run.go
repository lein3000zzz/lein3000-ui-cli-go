package tui

import (
	"errors"
	"os"
	"os/signal"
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
	stdin           = input.Terminal{File: os.Stdin}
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
	options = append(append(Options(), tea.WithInput(stdin), tea.WithoutSignalHandler()), options...)
	program := tea.NewProgram(app, options...)

	// Bubble Tea takes SIGTERM for an ordinary quit, so signals are handled here.
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(signals)
	stop, stopped := make(chan struct{}), make(chan error, 1)
	go func() {
		select {
		case s := <-signals:
			if s == os.Interrupt {
				stopped <- lein.ErrCancelled
			} else {
				stopped <- lein.ErrTerminated
			}
			program.Quit()
		case <-stop:
			stopped <- nil
		}
	}()

	last, err := program.Run()
	close(stop)
	if why := <-stopped; why != nil {
		return last, why
	}
	if errors.Is(err, tea.ErrInterrupted) {
		return last, lein.ErrCancelled
	}
	return last, err
}
