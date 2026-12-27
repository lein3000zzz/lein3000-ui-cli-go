package tui

import (
	"fmt"
	"strings"
	"sync/atomic"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/lein3000zzz/lein3000-ui-cli-go/internal/draw"
	"github.com/lein3000zzz/lein3000-ui-cli-go/internal/look"
)

// A Scroll shows text that is longer than the screen.
type Scroll struct {
	text   string
	follow bool

	// As last drawn.
	lines         []string
	columns, rows int
	top           int
}

// NewScroll returns text to scroll through, from the start.
func NewScroll(text string) *Scroll {
	s := &Scroll{}
	s.SetText(text)
	return s
}

// SetText replaces the text and stays where it was. At the end it follows: text
// that grows, like a log, stays scrolled to its last line.
func (s *Scroll) SetText(text string) {
	s.follow = s.follow || s.top > 0 && s.top == s.last()
	s.text = strings.TrimRight(look.Block(text), "\n")
	s.columns = 0 // Wrap again.
}

// End goes to the last line and follows text that grows.
func (s *Scroll) End() { s.follow = true }

func (s *Scroll) last() int { return max(0, len(s.lines)-s.rows) }

// Update scrolls on the arrow keys, j and k, Home, End, Page Up and Page Down.
// It reports whether it used the message.
func (s *Scroll) Update(msg tea.Msg) bool {
	key, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return false
	}
	top := s.top
	switch key.String() {
	case "up", "k":
		top--
	case "down", "j":
		top++
	case "pgup":
		top -= max(1, s.rows-1)
	case "pgdown", "space":
		top += max(1, s.rows-1)
	case "home":
		top = 0
	case "end":
		top = s.last()
	default:
		return false
	}
	s.top = max(0, min(top, s.last()))
	s.follow = s.top > 0 && s.top == s.last()
	return true
}

// View draws the part of the text that fits.
func (s *Scroll) View(columns, rows int) string {
	columns, rows = max(1, columns), max(0, rows)
	if columns != s.columns {
		s.lines = nil
		if s.text != "" {
			s.lines = strings.Split(ansi.Wrap(s.text, columns, ""), "\n")
		}
	}
	s.columns, s.rows = columns, rows
	if s.follow {
		s.top = s.last()
	}
	s.top = min(s.top, s.last())
	return strings.Join(s.lines[s.top:min(len(s.lines), s.top+rows)], "\n")
}

// Position says which lines were last drawn, for the status of a Frame: "1-20 of
// 240". It is empty when everything fits.
func (s *Scroll) Position() string {
	if len(s.lines) <= s.rows {
		return ""
	}
	return fmt.Sprintf("%d-%d of %d", s.top+1, min(len(s.lines), s.top+s.rows), len(s.lines))
}

var loadings atomic.Int64

// Loading is a line that says something of unknown size is going on. Return its
// Init from the app's Init, or from Update when the work starts, and hand it
// every message.
type Loading struct {
	id    int64
	text  string
	frame int
}

type loadingMsg struct {
	id    int64
	frame int
}

// NewLoading returns a loading line.
func NewLoading(text string) *Loading {
	return &Loading{id: loadings.Add(1), text: look.Line(text)}
}

// Init starts the animation.
func (l *Loading) Init() tea.Cmd {
	next := loadingMsg{l.id, l.frame + 1}
	return tea.Tick(draw.FrameEvery, func(time.Time) tea.Msg { return next })
}

// Update shows the next frame when it is time. It ignores other messages.
func (l *Loading) Update(msg tea.Msg) tea.Cmd {
	// A frame that isn't the next one comes from an Init called twice.
	if m, ok := msg.(loadingMsg); !ok || m.id != l.id || m.frame != l.frame+1 {
		return nil
	}
	l.frame++
	return l.Init()
}

// View draws the line.
func (l *Loading) View(columns int) string {
	return look.Cut(draw.Loading(theme(), l.text, time.Duration(l.frame)*draw.FrameEvery), columns)
}
