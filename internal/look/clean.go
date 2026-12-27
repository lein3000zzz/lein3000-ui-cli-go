package look

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"
)

// Block makes text safe to print. Bold, faint and the colour of the text stay,
// but end with it. Everything else that would control the terminal goes, except
// line breaks. Bytes that aren't UTF-8 become "�".
func Block(s string) string { return clean(s, true, "    ") }

// Line is Block for text that has to stay on one line.
func Line(s string) string { return clean(oneLine(s), true, "    ") }

// Plain is Block without any styling.
func Plain(s string) string { return clean(s, false, "    ") }

// PlainLine is Line without any styling.
func PlainLine(s string) string { return clean(oneLine(s), false, "    ") }

// Output is Block for text a tool lays out itself: tabs stay.
func Output(s string) string { return clean(s, true, "\t") }

func oneLine(s string) string {
	s = strings.ReplaceAll(strings.TrimRight(s, "\r\n"), "\r\n", " ")
	return strings.ReplaceAll(s, "\n", " ")
}

func clean(s string, keepStyle bool, tab string) string {
	s = string([]rune(s)) // Turns every byte that isn't UTF-8 into "�".
	if !strings.ContainsFunc(s, unsafe) {
		return s
	}
	var b strings.Builder
	var state byte
	for rest := s; rest != ""; {
		seq, _, n, next := ansi.DecodeSequence(rest, state, nil)
		rest, state = rest[n:], next
		switch {
		case seq == "\n":
			b.WriteByte('\n')
		case seq == "\t":
			b.WriteString(tab)
		case strings.HasPrefix(seq, "\x1b"):
			if keepStyle && styleCode.FindString(seq) == seq {
				b.WriteString(seq)
			}
		default:
			b.WriteString(strings.Map(func(r rune) rune {
				if unsafe(r) {
					return -1
				}
				return r
			}, seq))
		}
	}
	return paint(b.String(), style{}, colorprofile.TrueColor)
}

// Safe reports whether s is text without anything hidden: valid UTF-8, and
// nothing that cleaning would change. "�" doesn't count, as it stands for a
// character that got lost.
func Safe(s string) bool {
	return !strings.ContainsFunc(s, func(r rune) bool { return unsafe(r) || r == utf8.RuneError })
}

// unsafe reports whether r controls the terminal, or reorders the text around it.
func unsafe(r rune) bool {
	return unicode.IsControl(r) || r >= '\u202a' && r <= '\u202e' || r >= '\u2066' && r <= '\u2069'
}

var lastCode = regexp.MustCompile(`\x1b\[[0-9;:]*m$`)

// TrimEnds takes the spaces off the end of every line, also from inside a style.
// The text has to come from this package, where a reset ends every style.
func TrimEnds(s string) string {
	lines := strings.Split(s, "\n")
	for i, line := range lines {
		rest, styled := line, false
		for {
			if cut, ok := strings.CutSuffix(rest, reset); ok {
				rest, styled = cut, true
			} else if cut, ok := strings.CutSuffix(rest, " "); ok {
				rest = cut
			} else if at := lastCode.FindStringIndex(rest); at != nil {
				rest, styled = rest[:at[0]], false // It has nothing left to style.
			} else {
				break
			}
		}
		if styled {
			rest += reset
		}
		lines[i] = rest
	}
	return strings.Join(lines, "\n")
}

// WrapHard is Wrap, but breaks a word that doesn't fit by itself. A style that
// runs over several lines ends and starts again on each, so they can be shown
// apart.
func WrapHard(s string, width int) string {
	return paint(ansi.Wrap(s, max(1, width), ""), style{}, colorprofile.TrueColor)
}

// Wrap breaks lines at spaces so they fit in width. A longer word gets a line of
// its own and stays whole.
func Wrap(s string, width int) string {
	var out []string
	for line := range strings.SplitSeq(s, "\n") {
		if Width(line) <= width {
			out = append(out, line)
			continue
		}
		words := strings.Split(line, " ")
		current := words[0]
		for _, word := range words[1:] {
			if Width(current)+1+Width(word) > width && strings.TrimSpace(ansi.Strip(current)) != "" {
				out = append(out, current)
				current = word
				continue
			}
			current += " " + word
		}
		out = append(out, current)
	}
	return strings.Join(out, "\n")
}
