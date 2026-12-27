// Package look holds what every package here shares: the colours, what an
// output can show, and making text safe to print.
package look

import (
	"bytes"
	"image/color"
	"io"
	"runtime"
	"slices"
	"strings"
	"unicode"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/term"
)

// DefaultWidth is used when a terminal doesn't say how wide it is.
const DefaultWidth = 80

// Theme styles text for one output.
type Theme struct {
	Profile colorprofile.Profile

	strong, dim, accent, failure lipgloss.Style
}

// NewTheme returns the styles for an output that supports profile.
func NewTheme(profile colorprofile.Profile, hue float64) Theme {
	accent, failure := color.Color(Accent(hue)), color.Color(Error())
	if profile == colorprofile.ANSI {
		failure = lipgloss.BrightRed
		if hue == AccentHue {
			accent = lipgloss.BrightBlue
		}
	}
	return Theme{
		Profile: profile,
		strong:  lipgloss.NewStyle().Bold(true),
		dim:     lipgloss.NewStyle().Faint(true),
		accent:  lipgloss.NewStyle().Foreground(accent),
		failure: lipgloss.NewStyle().Foreground(failure),
	}
}

// Strong makes text bold.
func (t Theme) Strong(s string) string { return t.render(t.strong, s) }

// Dim makes text faint.
func (t Theme) Dim(s string) string { return t.render(t.dim, s) }

// Accent puts text in the accent.
func (t Theme) Accent(s string) string { return t.render(t.accent, s) }

// Error puts text in the colour of errors.
func (t Theme) Error(s string) string { return t.render(t.failure, s) }

// ErrorStrong is Error in bold.
func (t Theme) ErrorStrong(s string) string { return t.render(t.failure.Bold(true), s) }

func (t Theme) render(style lipgloss.Style, s string) string {
	// Line by line, because a style pads the lines of a block to one width.
	lines := strings.Split(s, "\n")
	for i, line := range lines {
		if line != "" {
			lines[i] = style.Render(line)
		}
	}
	return t.Fit(strings.Join(lines, "\n"))
}

// Fit reduces the styling in s to what the output can show.
func (t Theme) Fit(s string) string {
	if !strings.Contains(s, "\x1b") {
		return s
	}
	var b bytes.Buffer
	w := colorprofile.Writer{Forward: &b, Profile: t.Profile}
	_, _ = w.WriteString(s) // A buffer never fails.
	return b.String()
}

// Detect reports which colours w can show, and whether it is a terminal that
// can redraw in place.
func Detect(w io.Writer, env []string) (profile colorprofile.Profile, terminal bool) {
	noColor := lookup(env, "NO_COLOR") != ""
	// Any value counts, but the detection only knows words like "1" and "true".
	env = slices.DeleteFunc(slices.Clone(env), func(kv string) bool {
		name, _, _ := strings.Cut(kv, "=")
		return name == "NO_COLOR" || noColor && name == "CLICOLOR_FORCE"
	})
	profile = colorprofile.Detect(w, env)
	if noColor {
		profile = min(profile, colorprofile.ASCII)
	}
	return profile, IsTerminal(w, env)
}

// IsTerminal reports whether v is a terminal that can redraw in place.
func IsTerminal(v any, env []string) bool {
	f, ok := v.(interface{ Fd() uintptr })
	if !ok || !term.IsTerminal(f.Fd()) {
		return false
	}
	name := lookup(env, "TERM")
	// Windows terminals don't set TERM.
	return name != "dumb" && (name != "" || runtime.GOOS == "windows")
}

// Size returns the columns and rows of w, or DefaultWidth and 0 if unknown.
func Size(w io.Writer) (columns, rows int) {
	if f, ok := w.(interface{ Fd() uintptr }); ok {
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
func Width(s string) int { return lipgloss.Width(s) }

// Cut shortens s to width columns, ending in "…" if anything is lost.
func Cut(s string, width int) string { return ansi.Truncate(s, max(0, width), "…") }

// Block makes text safe to print. Colour and bold stay, but end with the text.
// Everything else that would control the terminal goes, except line breaks.
func Block(s string) string { return clean(s, true) }

// Line is Block for text that has to stay on one line.
func Line(s string) string {
	s = strings.ReplaceAll(strings.TrimRight(s, "\r\n"), "\r\n", " ")
	return clean(strings.ReplaceAll(s, "\n", " "), true)
}

// Plain is Block without the colour and bold.
func Plain(s string) string { return clean(s, false) }

func clean(s string, keepStyle bool) string {
	if !strings.ContainsFunc(s, unsafe) {
		return s
	}
	var b strings.Builder
	styled := false
	var state byte
	for rest := s; rest != ""; {
		seq, _, n, next := ansi.DecodeSequence(rest, state, nil)
		rest, state = rest[n:], next
		switch {
		case seq == "\n":
			b.WriteByte('\n')
		case seq == "\t":
			b.WriteString("    ")
		case isStyle(seq):
			if keepStyle {
				styled = true
				b.WriteString(seq)
			}
		case strings.HasPrefix(seq, "\x1b"):
		default:
			b.WriteString(strings.Map(func(r rune) rune {
				if unsafe(r) {
					return -1
				}
				return r
			}, seq))
		}
	}
	if styled {
		b.WriteString(ansi.ResetStyle)
	}
	return b.String()
}

// isStyle reports whether seq only sets colour, bold and the like.
func isStyle(seq string) bool {
	params, ok := strings.CutPrefix(seq, "\x1b[")
	if !ok {
		return false
	}
	params, ok = strings.CutSuffix(params, "m")
	return ok && strings.Trim(params, "0123456789;:") == ""
}

// unsafe reports whether r controls the terminal, or reorders the text around it.
func unsafe(r rune) bool {
	return unicode.IsControl(r) || r == unicode.ReplacementChar ||
		r >= '\u202a' && r <= '\u202e' || r >= '\u2066' && r <= '\u2069'
}
