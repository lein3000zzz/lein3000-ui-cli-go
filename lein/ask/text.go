package ask

import (
	"errors"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"

	"github.com/lein3000zzz/lein3000-ui-cli-go/internal/input"
	"github.com/lein3000zzz/lein3000-ui-cli-go/internal/look"
)

type text struct {
	config
	hidden   bool
	field    textinput.Model
	checking bool
	waiting  []tea.Msg // What was typed while checking.
	refused  error
	value    string
}

// checked brings back what a check said about an answer.
type checked struct{ refused error }

func newText(c config, hidden bool) *text {
	c.initial = strings.TrimSpace(look.PlainLine(c.initial))
	return &text{config: c, hidden: hidden, field: input.New()}
}

func (q *text) problem() error { return nil }

func (q *text) update(msg tea.Msg) (bool, tea.Cmd) {
	if c, ok := msg.(checked); ok {
		q.checking, q.refused = false, c.refused
		if q.refused == nil {
			return true, nil
		}
		typed := q.waiting
		q.waiting = nil
		var cmds []tea.Cmd
		for _, msg := range typed {
			_, cmd := q.update(msg)
			cmds = append(cmds, cmd)
		}
		if !q.checking {
			q.refused = c.refused // The keys were typed before anyone saw why.
		}
		return false, tea.Batch(cmds...)
	}
	if q.checking {
		q.waiting = append(q.waiting, msg)
		return false, nil
	}
	switch m := msg.(type) {
	case tea.KeyPressMsg:
		q.refused = nil
		if m.String() == "enter" {
			return false, q.enter()
		}
	case tea.PasteMsg:
		q.refused = nil
		if q.hidden {
			// Dots would hide any change, so nothing gets changed but the line
			// break that copying a whole line brings along.
			m.Content = strings.TrimRight(m.Content, "\r\n")
			if !look.Safe(m.Content) {
				q.refused = errors.New("The pasted text has a line break, a tab or another hidden character.") //nolint:revive,staticcheck // Shown as a sentence.
				return false, nil
			}
		} else {
			m.Content = look.PlainLine(m.Content)
		}
		msg = m
	}
	var cmd tea.Cmd
	q.field, cmd = q.field.Update(msg)
	return false, cmd
}

// enter takes what was typed. The check runs beside the question, so that a slow
// one can still be cancelled.
func (q *text) enter() tea.Cmd {
	q.value = q.field.Value()
	if !q.hidden {
		q.value = strings.TrimSpace(q.value)
	}
	if q.value == "" {
		q.value = q.initial
	}
	q.checking = true
	value, check := q.value, q.check
	if value == "" && !q.optional {
		check = func(string) error {
			return errors.New("This can't be empty.") //nolint:revive,staticcheck // Shown as a sentence.
		}
	}
	return func() tea.Msg {
		if check == nil {
			return checked{}
		}
		return checked{check(value)}
	}
}

func (q *text) view(t look.Theme, question string, columns, _ int) (string, *tea.Cursor) {
	// Leave the field at least a few columns, however long the question is.
	lines := strings.Split(look.WrapHard(question, columns-12), "\n")
	last := len(lines) - 1
	before := look.Width(lines[last]) + 1
	room := columns - before - 1

	typed, at := input.View(&q.field, q.hidden, room)
	if q.field.Value() == "" {
		typed = t.Dim(look.Cut(q.initial, room))
	}
	for i, line := range lines {
		lines[i] = t.Strong(line)
	}
	lines[last] = strings.TrimRight(lines[last]+" "+typed, " ")
	if q.refused != nil {
		lines = append(lines, t.Error(look.WrapHard(look.PlainLine(q.refused.Error()), columns)))
	}
	return strings.Join(lines, "\n"), tea.NewCursor(before+at, last)
}

func (q *text) answer() string {
	switch {
	case q.hidden && q.value != "":
		return "hidden"
	case q.value == "":
		return "none"
	default:
		return q.value
	}
}
