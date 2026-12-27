// Package ask asks the person at the terminal a question and waits for the
// answer. docs/terminal.md shows how each question looks.
//
// A question needs a terminal. Without one, for example in CI, it returns a
// NoTerminalError at once instead of waiting. Give every question a flag that
// answers it, and name the flag with WithFlag:
//
//	if arch == "" {
//		i, err := ask.PickOne("Which architecture?", names, ask.WithFlag("--arch"))
//		...
//	}
//
// To name every missing flag in one go, look at CanAsk first.
//
// When the person cancels, the error is ErrCancelled. lein.Report prints nothing
// for it and returns the right exit code.
//
// Questions use the accent and the outputs of lein.Default. Anything printed
// with package lein meanwhile shows once the question is answered. Only one
// question can be open at a time.
package ask

import (
	"errors"
	"fmt"
	"io"
	"os"

	tea "charm.land/bubbletea/v2"

	"github.com/lein3000zzz/lein3000-ui-cli-go/internal/bridge"
	"github.com/lein3000zzz/lein3000-ui-cli-go/internal/input"
	"github.com/lein3000zzz/lein3000-ui-cli-go/internal/look"
	"github.com/lein3000zzz/lein3000-ui-cli-go/lein"
)

var (
	// ErrCancelled is lein.ErrCancelled: the person pressed Escape or Ctrl+C.
	ErrCancelled = lein.ErrCancelled
	// ErrTerminated is lein.ErrTerminated: something else asked the tool to
	// stop, with SIGTERM.
	ErrTerminated = lein.ErrTerminated

	errOpen = errors.New("another question is still open")
)

// NoTerminalError means there is nobody to ask. lein.Error prints its hint too.
type NoTerminalError struct {
	Question string
	Flag     string // From WithFlag, or empty.
}

func (e *NoTerminalError) Error() string {
	return fmt.Sprintf("can't ask %q without a terminal", e.Question)
}

// Hint says which flag to use instead.
func (e *NoTerminalError) Hint() string {
	if e.Flag == "" {
		return ""
	}
	return "Use " + e.Flag + " instead."
}

// An Option changes a question. Each says which questions it is for, and the
// others ignore it.
type Option func(*config)

type config struct {
	flag     string
	yes      bool
	chosen   []int
	initial  string
	optional bool
	least    int
	check    func(string) error
}

// WithFlag names the flag that answers any question without a terminal.
func WithFlag(name string) Option { return func(c *config) { c.flag = name } }

// WithYes makes Enter mean yes in Confirm. Don't use it for anything that can't
// be undone.
func WithYes() Option { return func(c *config) { c.yes = true } }

// WithChosen sets which choices are chosen at the start, by index. PickOne
// starts on the first of them.
func WithChosen(indexes ...int) Option { return func(c *config) { c.chosen = indexes } }

// WithAtLeast makes PickSeveral take no fewer than n choices, or all of them if
// there are fewer.
func WithAtLeast(n int) Option { return func(c *config) { c.least = n } }

// WithDefault sets what Enter answers in an empty Text. The check, if there is
// one, applies to it too.
func WithDefault(answer string) Option { return func(c *config) { c.initial = answer } }

// WithOptional lets Text and Password take an empty answer. With a default, Text
// answers that instead.
func WithOptional() Option { return func(c *config) { c.optional = true } }

// WithCheck refuses an answer to Text or Password while check returns an error,
// and shows that error. The question can be cancelled while the check runs, and
// then doesn't wait for it.
func WithCheck(check func(answer string) error) Option { return func(c *config) { c.check = check } }

func configure(options []Option) config {
	var c config
	for _, option := range options {
		option(&c)
	}
	return c
}

// Confirm asks a yes or no question. Enter means no, unless WithYes is given.
func Confirm(question string, options ...Option) (bool, error) {
	c := configure(options)
	q := &confirm{yes: c.yes}
	err := run(question, c, q)
	return err == nil && q.yes, err
}

// PickOne asks for one of the choices and returns its index, or -1 with an
// error.
func PickOne(question string, choices []string, options ...Option) (int, error) {
	c := configure(options)
	q := newPick(choices, c.chosen, false)
	if err := run(question, c, q); err != nil {
		return -1, err
	}
	return q.at, nil
}

// PickSeveral asks for any number of the choices, none included unless
// WithAtLeast says otherwise, and returns their indexes in order.
func PickSeveral(question string, choices []string, options ...Option) ([]int, error) {
	c := configure(options)
	q := newPick(choices, c.chosen, true)
	q.least = min(c.least, len(choices))
	if err := run(question, c, q); err != nil {
		return nil, err
	}
	return q.indexes(), nil
}

// Text asks for a line of text and returns it without spaces around it.
func Text(question string, options ...Option) (string, error) {
	c := configure(options)
	q := newText(c, false)
	if err := run(question, c, q); err != nil {
		return "", err
	}
	return q.value, nil
}

// Password asks for a line of text that must not be seen, and returns it exactly
// as typed. Line breaks at the end of pasted text are left out.
func Password(question string, options ...Option) (string, error) {
	c := configure(options)
	c.initial = "" // Would be shown.
	q := newText(c, true)
	if err := run(question, c, q); err != nil {
		return "", err
	}
	return q.value, nil
}

// A prompt is one kind of question.
type prompt interface {
	// update takes a message other than a cancel, and reports whether the
	// question is answered.
	update(tea.Msg) (answered bool, cmd tea.Cmd)
	// view returns what to show, and where the cursor is, if it shows.
	view(t look.Theme, question string, columns, rows int) (string, *tea.Cursor)
	// answer returns what the question shrinks to.
	answer() string
	// problem returns why the question can't be asked at all.
	problem() error
}

// Tests replace these.
var (
	stdin           io.Reader = input.Terminal{File: os.Stdin}
	inputIsTerminal           = func(env []string) bool { return look.IsTerminal(os.Stdin, env) }
)

// CanAsk reports whether there is a terminal to ask on. Without one every
// question returns a NoTerminalError. A tool with several missing answers can
// name all their flags at once instead of failing on the first:
//
//	if missing := missingFlags(); len(missing) > 0 && !ask.CanAsk() {
//		return fmt.Errorf("without a terminal, %s must be set", strings.Join(missing, ", "))
//	}
func CanAsk() bool {
	screen := bridge.Open()
	return screen.Terminal && inputIsTerminal(screen.Env)
}

func run(question string, c config, p prompt) error {
	question = look.PlainLine(question)
	if err := p.problem(); err != nil {
		return fmt.Errorf("ask %q: %w", question, err)
	}
	screen := bridge.Open()
	if !CanAsk() {
		return &NoTerminalError{Question: question, Flag: c.flag}
	}
	release, ok := screen.Hold()
	if !ok {
		return fmt.Errorf("ask %q: %w", question, errOpen)
	}
	defer release()

	m := &model{prompt: p, question: question, theme: screen.Theme, columns: look.DefaultWidth}
	_, err := tea.NewProgram(m,
		tea.WithInput(stdin),
		tea.WithOutput(screen.W),
		tea.WithEnvironment(screen.Env),
		tea.WithColorProfile(screen.Theme.Profile),
	).Run()
	if err != nil && !errors.Is(err, tea.ErrInterrupted) {
		return fmt.Errorf("ask %q: %w", question, err)
	}

	answer := "cancelled"
	if m.answered {
		answer = look.PlainLine(p.answer())
	}
	if _, err := io.WriteString(screen.W, screen.Theme.Dim(question)+"  "+answer+"\n"); err != nil {
		return fmt.Errorf("ask %q: %w", question, err)
	}
	switch {
	case m.answered:
		return nil
	case m.cancelled || errors.Is(err, tea.ErrInterrupted):
		return ErrCancelled
	default:
		return ErrTerminated
	}
}

// model runs a prompt in Bubble Tea.
type model struct {
	prompt        prompt
	question      string
	theme         look.Theme
	columns, rows int
	answered      bool
	cancelled     bool
	ended         bool
}

func (m *model) Init() tea.Cmd { return nil }

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if m.ended {
		return m, nil
	}
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		if msg.Width > 0 {
			m.columns, m.rows = msg.Width, msg.Height
		}
		return m, nil
	case tea.KeyPressMsg:
		if cancels(msg) {
			m.cancelled, m.ended = true, true
			return m, tea.Quit
		}
	}
	// Enter pressed before the question opened arrives as a line feed, and so
	// does what a script types.
	if key, ok := msg.(tea.KeyPressMsg); ok && key.String() == "ctrl+j" {
		msg = tea.KeyPressMsg{Code: tea.KeyEnter}
	}
	answered, cmd := m.prompt.update(msg)
	if answered {
		m.answered, m.ended = true, true
		return m, tea.Quit
	}
	return m, cmd
}

// cancels reports whether key is Escape or Ctrl+C. On a Cyrillic layout, some
// terminals send the letter on the C key, which looks the same but isn't.
func cancels(key tea.KeyPressMsg) bool {
	switch key.String() {
	case "esc", "ctrl+c", "ctrl+\u0441":
		return true
	}
	return false
}

func (m *model) View() tea.View {
	if m.ended {
		return tea.NewView("")
	}
	text, cursor := m.prompt.view(m.theme, m.question, m.columns, m.rows)
	v := tea.NewView(text)
	v.Cursor = cursor
	// Tells which key it is on any layout, for Ctrl+C.
	v.KeyboardEnhancements.ReportAlternateKeys = true
	return v
}
