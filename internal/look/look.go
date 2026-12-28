// Package look holds what every package here shares: the colours, what an
// output can show, and making text safe to print.
package look

import (
	"io"
	"runtime"
	"slices"
	"strconv"
	"strings"

	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/term"
)

// DefaultWidth is used when a terminal doesn't say how wide it is.
const DefaultWidth = 80

// Detect reports which colours w can show, and whether it is a terminal that
// can redraw in place. Any other output is plain.
func Detect(w io.Writer, env []string) (profile colorprofile.Profile, terminal bool) {
	if IsTerminal(w, env) {
		terminal = enableEscapes(w.(file).Fd())
	}
	// Any value counts here. The detection below only knows words like "true".
	noColor := lookup(env, "NO_COLOR") != ""
	forced, _ := strconv.ParseBool(lookup(env, "CLICOLOR_FORCE"))
	switch {
	case noColor && terminal:
		return colorprofile.ASCII, true
	case noColor, !terminal && !forced:
		return colorprofile.NoTTY, false
	}
	env = slices.DeleteFunc(slices.Clone(env), func(kv string) bool {
		return strings.HasPrefix(kv, "NO_COLOR=") || strings.HasPrefix(kv, "TTY_FORCE=")
	})
	return colorprofile.Detect(w, env), terminal
}

type file interface{ Fd() uintptr }

// IsTerminal reports whether v is a terminal that can redraw in place.
func IsTerminal(v any, env []string) bool {
	f, ok := v.(file)
	if !ok || !term.IsTerminal(f.Fd()) {
		return false
	}
	name := lookup(env, "TERM")
	// Windows terminals don't set TERM.
	return name != "dumb" && (name != "" || runtime.GOOS == "windows")
}

// Size returns the columns and rows of w, or DefaultWidth and 0 if unknown.
func Size(w io.Writer) (columns, rows int) {
	if f, ok := w.(file); ok {
		if columns, rows, err := term.GetSize(f.Fd()); err == nil && columns > 0 {
			return columns, rows
		}
	}
	return DefaultWidth, 0
}

// lookup returns the last value of name, which is the one that counts.
func lookup(env []string, name string) string {
	for _, kv := range slices.Backward(env) {
		if n, value, ok := strings.Cut(kv, "="); ok && n == name {
			return value
		}
	}
	return ""
}

// Width returns how many columns s takes.
func Width(s string) int { return ansi.StringWidth(s) }

// Rows returns how many rows a line takes in a terminal this wide.
func Rows(line string, columns int) int {
	return strings.Count(ansi.Hardwrap(line, max(1, columns), true), "\n") + 1
}

// Cut shortens s to width columns, ending in "…" if anything is lost.
func Cut(s string, width int) string { return ansi.Truncate(s, max(0, width), "…") }
