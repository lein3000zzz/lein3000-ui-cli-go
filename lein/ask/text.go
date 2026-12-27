package ask

import (
	"errors"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"

	"github.com/lein3000zzz/lein3000-ui-cli-go/internal/look"
)

type text struct {
	config
	hidden  bool
	field   textinput.Model
	refused error
	value   string
}

func newText(c config, hidden bool) *text {
	c.initial = look.PlainLine(c.initial)
	field := textinput.New()
	field.Prompt = ""
	field.SetVirtualCursor(false)
	field.SetStyles(textinput.Styles{}) // The colours come from the theme.
	if hidden {
		field.EchoMode = textinput.EchoPassword
		field.EchoCharacter = '•'
	}
	field.Focus()
	return &text{config: c, hidden: hidden, field: field}
}

func (q *text) problem() error { return nil }

func (q *text) update(msg tea.Msg) (bool, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		q.refused = nil
		if msg.String() == "enter" {
			q.value = q.field.Value()
			if !q.hidden {
				q.value = strings.TrimSpace(q.value)
			}
			if q.value == "" {
				q.value = q.initial
			}
			q.refused = q.accept(q.value)
			return q.refused == nil, nil
		}
	case tea.PasteMsg:
		q.refused = nil
	}
	var cmd tea.Cmd
	q.field, cmd = q.field.Update(msg)
	return false, cmd
}

func (q *text) accept(value string) error {
	if value == "" && !q.optional {
		return errors.New("This can't be empty.") //nolint:revive,staticcheck // Shown as a sentence.
	}
	if q.check != nil {
		return q.check(value)
	}
	return nil
}

func (q *text) view(t look.Theme, question string, columns, _ int) (string, *tea.Cursor) {
	// Leave the field at least a few columns, however long the question is.
	question = look.Cut(question, max(1, columns-12))
	before := look.Width(question) + 1
	q.field.SetWidth(max(1, columns-before-1))
	q.field.SetCursor(q.field.Position()) // Scrolls the field to fit the new width.

	line, at := strings.TrimRight(q.field.View(), " "), 0
	if q.field.Value() == "" {
		line = t.Dim(look.Cut(q.initial, columns-before-1))
	} else if c := q.field.Cursor(); c != nil {
		at = c.X
	}
	view := strings.TrimRight(t.Strong(question)+" "+line, " ")
	if q.refused != nil {
		view += "\n" + t.Error(look.Cut(look.PlainLine(q.refused.Error()), columns))
	}
	return view, tea.NewCursor(before+at, 0)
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
