package lein

import (
	"fmt"
	"image/color"
	"io"
	"os"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/lein3000zzz/lein3000-ui-cli-go/internal/bridge"
	"github.com/lein3000zzz/lein3000-ui-cli-go/internal/look"
)

// A Printer prints the pieces. Results go to one output and everything else to
// another, normally stdout and stderr. It is safe for concurrent use. Two
// Printers don't know about each other, so only one of them should show bars,
// steps or loading on a terminal.
//
// The functions of this package use the default one. Make another to change the
// accent or the outputs.
type Printer struct {
	out, err *sink
	hue      float64
	env      []string

	mu       sync.Mutex
	writeErr error
	live     live
	midLine  bool // The terminal has a line that isn't ended yet.
	held     bool // A question is open, so nothing is written.
	kept     []kept
}

// kept is something printed while a question was open.
type kept struct {
	to   *sink
	text string
}

// An Option changes a Printer made by New.
type Option func(*config)

type config struct {
	out, err io.Writer
	env      []string
	hue      float64
}

// WithOutputs sets where results go, and where everything else goes.
func WithOutputs(results, rest io.Writer) Option {
	return func(c *config) { c.out, c.err = results, rest }
}

// WithAccentHue sets the hue of the accent, in OKLCH degrees: 25 is red, 150
// green, 250 the usual blue. How light it is follows from the hue, so that it
// can be read on black and on white.
func WithAccentHue(degrees float64) Option {
	return func(c *config) { c.hue = degrees }
}

// WithEnv replaces the environment that TERM, NO_COLOR and the like come from.
func WithEnv(env []string) Option {
	return func(c *config) { c.env = env }
}

// New returns a Printer for stdout and stderr, with the usual accent.
func New(options ...Option) *Printer {
	c := config{out: os.Stdout, err: os.Stderr, env: os.Environ(), hue: look.AccentHue}
	for _, option := range options {
		option(&c)
	}
	return &Printer{
		out: newSink(c.out, c.env, c.hue),
		err: newSink(c.err, c.env, c.hue),
		hue: c.hue,
		env: c.env,
	}
}

var (
	standard     atomic.Pointer[Printer]
	standardOnce sync.Once
)

// Default returns the Printer behind the functions of this package.
func Default() *Printer {
	standardOnce.Do(func() { standard.CompareAndSwap(nil, New()) })
	return standard.Load()
}

// SetDefault replaces the Printer behind the functions of this package. Call it
// first thing in main.
func SetDefault(p *Printer) { standard.Store(p) }

func init() {
	bridge.Open = func() bridge.Screen {
		p := Default()
		return bridge.Screen{
			Full: p.out.w, FullTheme: p.out.theme, FullTerminal: p.out.terminal,
			W: p.err.w, Env: p.env, Theme: p.err.theme, Terminal: p.err.terminal, Hold: p.hold,
		}
	}
}

func (p *Printer) hold() (release func(), ok bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.held {
		return nil, false
	}
	p.write(p.err, p.erase()+p.endLine())
	p.held = true
	return func() {
		p.mu.Lock()
		defer p.mu.Unlock()
		p.held = false
		for _, k := range p.kept {
			p.write(k.to, k.text)
		}
		p.kept = nil
		p.write(p.err, p.redraw())
	}, true
}

// endLine returns what ends a line that a tool printed only the start of, so
// that what is redrawn next doesn't wipe it.
func (p *Printer) endLine() string {
	if !p.midLine {
		return ""
	}
	p.midLine = false
	return "\n"
}

// AccentColor returns the accent, for styling something of your own.
func (p *Printer) AccentColor() color.Color { return look.Accent(p.hue) }

// Err returns the first error from writing a result, such as a full disk. A
// tool whose results matter checks it before it exits.
func (p *Printer) Err() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.writeErr
}

// Err returns the first error from writing a result. See Printer.Err.
func Err() error { return Default().Err() }

// Println prints a result, like fmt.Println. Unlike it, it is safe to use while
// a bar, steps or loading are on screen, and it makes text from outside safe:
// only line breaks, tabs, bold, faint and the colour of the text get through.
func (p *Printer) Println(a ...any) { p.print(p.out, look.Output(fmt.Sprintln(a...))) }

// Println prints a result. See Printer.Println.
func Println(a ...any) { Default().Println(a...) }

// Printf prints a result, like fmt.Printf, with the same care as Println. The
// text has to end in a line break while a bar, steps or loading are on screen.
func (p *Printer) Printf(format string, a ...any) {
	p.print(p.out, look.Output(fmt.Sprintf(format, a...)))
}

// Printf prints a result. See Printer.Printf.
func Printf(format string, a ...any) { Default().Printf(format, a...) }

// print writes s above whatever is being redrawn.
func (p *Printer) print(to *sink, s string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	s = to.theme.Fit(s)
	if to.terminal && s != "" {
		// One write, so that nothing flickers.
		p.midLine = !strings.HasSuffix(s, "\n")
		s = p.erase() + s + p.redraw()
	}
	p.write(to, s)
}

func (p *Printer) write(to *sink, s string) {
	if s == "" {
		return
	}
	if p.held {
		p.kept = append(p.kept, kept{to, s})
		return
	}
	if _, err := io.WriteString(to.w, s); err != nil && to == p.out && p.writeErr == nil {
		p.writeErr = fmt.Errorf("write the output: %w", err)
	}
}

// A sink is one output and what it can do.
type sink struct {
	w        io.Writer
	theme    look.Theme
	terminal bool
	size     func() (columns, rows int)
}

func newSink(w io.Writer, env []string, hue float64) *sink {
	profile, terminal := look.Detect(w, env)
	return &sink{
		w:        w,
		theme:    look.NewTheme(profile, hue),
		terminal: terminal,
		size:     func() (int, int) { return look.Size(w) },
	}
}
