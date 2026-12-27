// Package bridge lets the other packages here use a lein.Printer's screen
// without making that part of the public API.
package bridge

import (
	"io"

	"github.com/lein3000zzz/lein3000-ui-cli-go/internal/look"
)

// A Screen is where a printer shows what isn't a result.
type Screen struct {
	W        io.Writer
	Env      []string
	Theme    look.Theme
	Terminal bool

	// Hold takes whatever is being redrawn off the screen and makes everyone
	// else wait to print, until release is called.
	Hold func() (release func())
}

// Open returns the screen of the default printer. Package lein sets it.
var Open func() Screen
