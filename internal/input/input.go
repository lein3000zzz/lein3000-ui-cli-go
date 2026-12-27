// Package input makes the field that questions and full-screen apps type into.
package input

import (
	"errors"
	"io"
	"os"
	"strings"

	"charm.land/bubbles/v2/textinput"
)

// Unsafe is why a hidden field refuses some pasted text.
var Unsafe = errors.New("The pasted text has a line break, a tab or another hidden character.") //nolint:revive,staticcheck // Shown as a sentence.

// New returns a field that is ready to type in and has no look of its own.
func New() textinput.Model {
	field := textinput.New()
	field.Prompt = ""
	field.SetVirtualCursor(false)
	field.SetStyles(textinput.Styles{}) // The colours come from the theme.
	// Ctrl+V would read the clipboard past every check on pasted text. Pasting in
	// the terminal itself still works.
	field.KeyMap.Paste.SetEnabled(false)
	field.Focus()
	return field
}

// View returns the part of the text that fits in width, and the column of the
// cursor in it. Hidden text shows as a dot for each character.
func View(field *textinput.Model, hidden bool, width int) (text string, cursor int) {
	width = max(1, width)
	if hidden {
		// The dots of the field itself are one for each column.
		all, at := len([]rune(field.Value())), field.Position()
		from := max(0, at-width+1)
		return strings.Repeat("•", min(all-from, width)), at - from
	}
	field.SetWidth(width)
	field.SetCursor(field.Position()) // Scrolls the text to fit the new width.
	if c := field.Cursor(); c != nil {
		cursor = c.X
	}
	if field.Value() == "" {
		return "", 0
	}
	return strings.TrimRight(field.View(), " "), cursor
}

// ErrGone means the terminal closed.
var ErrGone = errors.New("the terminal is gone")

// Terminal is an input that fails when it closes. An end of input is normal to
// Bubble Tea, which would wait for more forever.
type Terminal struct{ *os.File }

func (t Terminal) Read(b []byte) (int, error) {
	n, err := t.File.Read(b)
	if errors.Is(err, io.EOF) {
		err = ErrGone
	}
	return n, err
}
