// Package bridge lets the other packages here use a lein.Printer's screen
// without making that part of the public API.
package bridge

import (
	"io"

	"github.com/lein3000zzz/lein3000-ui-cli-go/internal/look"
)

// A Screen is where a printer shows what isn't a result.
type Screen struct {
	// Full is the output for full-screen apps, stdout unless a tool changed it.
	Full         io.Writer
	FullTheme    look.Theme
	FullTerminal bool

	W        io.Writer
	Env      []string
	Theme    look.Theme
	Terminal bool

	// Hold takes whatever is being redrawn off the screen and keeps what anyone
	// prints for later, until release is called. It reports false, and does
	// nothing, if someone else holds the screen.
	Hold func() (release func(), ok bool)
}

// Open returns the screen of the default printer. Package lein sets it.
var Open func() Screen
