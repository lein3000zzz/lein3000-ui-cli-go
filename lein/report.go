package lein

import (
	"errors"
	"fmt"

	"github.com/lein3000zzz/lein3000-ui-cli-go/internal/look"
)

var (
	// ErrCancelled means the person chose to stop, with Escape or Ctrl+C.
	ErrCancelled = errors.New("cancelled")
	// ErrTerminated means something else asked the tool to stop, with SIGTERM.
	ErrTerminated = errors.New("terminated")
)

// Report ends a tool the usual way. It prints err, if there is anything to say
// about it, and returns the exit code: 0 without an error, 130 for ErrCancelled,
// 143 for ErrTerminated, and 1 for the rest. Joined with another error, those two
// count as the other one. A result that couldn't be written, as from Err, is an
// error too.
//
// Keep everything else in a function of its own, so that its deferred calls run
// before the tool exits:
//
//	func main() { os.Exit(lein.Report(run())) }
func (p *Printer) Report(err error) (exitCode int) {
	if err == nil {
		err = p.Err()
	}
	if err == nil {
		return 0
	}
	if code, stopped := stopCode(err); stopped {
		return code
	}
	p.Error(err)
	return 1
}

// stopCode returns the exit code for an error that is only about being stopped.
// One that was joined with something else, such as a cleanup that failed, isn't.
func stopCode(err error) (code int, stopped bool) {
	switch err {
	case nil:
		return 0, false
	case ErrCancelled: //nolint:errorlint // Unwrapping happens below, along every branch.
		return 130, true
	case ErrTerminated:
		return 143, true
	}
	switch err := err.(type) { //nolint:errorlint // The same.
	case interface{ Unwrap() error }:
		return stopCode(err.Unwrap())
	case interface{ Unwrap() []error }:
		for _, branch := range err.Unwrap() {
			c, stopped := stopCode(branch)
			if !stopped {
				return 0, false
			}
			code = max(code, c)
		}
		return code, code > 0
	}
	return 0, false
}

// Report ends a tool the usual way. See Printer.Report.
func Report(err error) (exitCode int) { return Default().Report(err) }

// Log prints a line that isn't a result, such as what the tool is doing, like
// fmt.Fprintln to stderr. It is safe to use while a bar, steps or loading are on
// screen, and makes text from outside safe like Println.
func (p *Printer) Log(a ...any) { p.print(p.err, look.Output(fmt.Sprintln(a...))) }

// Log prints a line that isn't a result. See Printer.Log.
func Log(a ...any) { Default().Log(a...) }
