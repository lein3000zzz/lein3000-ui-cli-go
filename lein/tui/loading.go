package tui

import (
	"sync/atomic"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/lein3000zzz/lein3000-ui-cli-go/internal/draw"
	"github.com/lein3000zzz/lein3000-ui-cli-go/internal/look"
)

// Loading is a line that says something of unknown size is going on. Return its
// Init from the app's Init, or from Update when the work starts, and hand it
// every message. Call Stop when the work ends.
type Loading struct {
	text  string
	run   int64 // Tells its messages from those of others and of earlier runs.
	frame int
}

type loadingMsg struct{ run int64 }

var runs atomic.Int64

// NewLoading returns a loading line that doesn't move yet.
func NewLoading(text string) *Loading { return &Loading{text: look.Line(text)} }

// Init starts the animation from its first frame.
func (l *Loading) Init() tea.Cmd {
	l.run, l.frame = runs.Add(1), 0
	return l.next()
}

// Stop ends the animation. Init starts it again.
func (l *Loading) Stop() { l.run = 0 }

func (l *Loading) next() tea.Cmd {
	msg := loadingMsg{l.run}
	return tea.Tick(draw.FrameEvery, func(time.Time) tea.Msg { return msg })
}

// Update shows the next frame when it is time. It ignores other messages.
func (l *Loading) Update(msg tea.Msg) tea.Cmd {
	if m, ok := msg.(loadingMsg); !ok || m.run != l.run {
		return nil
	}
	l.frame++
	return l.next()
}

// View draws the line.
func (l *Loading) View(columns int) string {
	return look.Cut(draw.Loading(theme(), l.text, time.Duration(l.frame)*draw.FrameEvery), columns)
}
