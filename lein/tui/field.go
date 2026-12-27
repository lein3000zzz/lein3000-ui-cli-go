package tui

import (
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"

	"github.com/lein3000zzz/lein3000-ui-cli-go/internal/draw"
	"github.com/lein3000zzz/lein3000-ui-cli-go/internal/input"
	"github.com/lein3000zzz/lein3000-ui-cli-go/internal/look"
)

// A Field is a line of text to type in, after a label.
type Field struct {
	label, example, refused string
	hidden                  bool

	input textinput.Model
}

// NewField returns an empty field. It takes keys once Focus is called, on one
// field of a page at a time. The example shows while it is empty.
func NewField(label, example string) *Field { return newField(label, example, false) }

// NewHiddenField returns a field that shows a dot for each character.
func NewHiddenField(label string) *Field { return newField(label, "", true) }

func newField(label, example string, hidden bool) *Field {
	f := &Field{label: look.PlainLine(label), example: look.PlainLine(example), hidden: hidden, input: input.New()}
	f.Blur()
	return f
}

// Value returns the text exactly as typed.
func (f *Field) Value() string { return f.input.Value() }

// SetValue replaces the text and puts the cursor after it.
func (f *Field) SetValue(s string) {
	f.input.SetValue(look.PlainLine(s))
	f.input.CursorEnd()
}

// Focus makes the field take keys.
func (f *Field) Focus() { f.input.Focus() }

// Blur makes the field ignore keys.
func (f *Field) Blur() { f.input.Blur() }

// Focused reports whether the field takes keys.
func (f *Field) Focused() bool { return f.input.Focused() }

// Refuse shows under the field why its text won't do, until the next key. A nil
// error clears it.
func (f *Field) Refuse(err error) {
	f.refused = ""
	if err != nil {
		f.refused = look.PlainLine(err.Error())
	}
}

// Update takes keys and pasted text while the field has the focus.
func (f *Field) Update(msg tea.Msg) tea.Cmd {
	if !f.Focused() {
		return nil
	}
	switch m := msg.(type) {
	case tea.KeyPressMsg:
		f.refused = ""
	case tea.PasteMsg:
		f.refused = ""
		if f.hidden {
			// Dots would hide any change, so nothing gets changed but the line
			// break that copying a whole line brings along.
			m.Content = strings.TrimRight(m.Content, "\r\n")
			if !look.Safe(m.Content) {
				f.refused = input.Unsafe.Error()
				return nil
			}
		} else {
			m.Content = look.PlainLine(m.Content)
		}
		msg = m
	}
	var cmd tea.Cmd
	f.input, cmd = f.input.Update(msg)
	return cmd
}

// View draws the field, with a second line if its text was refused. The cursor
// is relative to the field, and nil without the focus: move it to where the
// field is and put it in the tea.View.
func (f *Field) View(columns int) (string, *tea.Cursor) {
	t := theme()
	// Leave the text at least a few columns, however long the label is.
	label := look.Cut(f.label, max(1, columns-12))
	before := look.Width(label + draw.Gap)
	text, at := input.View(&f.input, f.hidden, columns-before-1)
	if f.input.Value() == "" {
		text = t.Dim(look.Cut(f.example, columns-before))
	}
	styled := t.Dim(label)
	var cursor *tea.Cursor
	if f.Focused() {
		styled = t.Strong(label)
		cursor = tea.NewCursor(before+at, 0)
	}
	view := look.TrimEnds(styled + draw.Gap + text)
	if f.refused != "" {
		view += "\n" + t.Error(look.Cut(f.refused, columns))
	}
	return view, cursor
}
