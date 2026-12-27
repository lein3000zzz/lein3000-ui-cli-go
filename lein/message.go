package lein

import (
	"errors"
	"slices"
	"strings"

	"github.com/lein3000zzz/lein3000-ui-cli-go/internal/look"
)

// Notice says what happened, then in detail what it means or what to do next.
func (p *Printer) Notice(title string, detail ...string) {
	t := p.err.theme
	p.print(p.err, joinLines(append([]string{t.Strong(look.Line(title))}, dimmed(t, detail)...)))
}

// Notice says what happened. See Printer.Notice.
func Notice(title string, detail ...string) { Default().Notice(title, detail...) }

// Error says what went wrong, then in detail what to do about it. It doesn't
// end the program. A nil error prints nothing.
//
// An error that knows what to do about itself has a method Hint() string. The
// hint is printed after the detail.
func (p *Printer) Error(err error, detail ...string) {
	if err == nil {
		return
	}
	t := p.err.theme
	lines := []string{t.ErrorStrong("error:") + " " + strings.TrimRight(look.Block(err.Error()), "\n")}
	var h interface{ Hint() string }
	if errors.As(err, &h) && h.Hint() != "" {
		detail = append(slices.Clone(detail), h.Hint())
	}
	p.print(p.err, joinLines(append(lines, dimmed(t, detail)...)))
}

// Error says what went wrong. See Printer.Error.
func Error(err error, detail ...string) { Default().Error(err, detail...) }

func dimmed(t look.Theme, detail []string) []string {
	text := strings.TrimRight(blocks(detail), "\n")
	if text == "" {
		return nil
	}
	return []string{t.Dim(text)}
}

// blocks makes each text safe by itself, so a style can't run on into the next.
func blocks(texts []string) string {
	safe := make([]string, len(texts))
	for i, text := range texts {
		safe[i] = look.Block(text)
	}
	return strings.Join(safe, "\n")
}

// Box prints the one thing that must not be missed, such as a key that is shown
// once. Use it at most once in a command's output.
func (p *Printer) Box(lines ...string) {
	text := strings.TrimRight(blocks(lines), "\n")
	columns, _ := p.out.size()
	if p.out.terminal {
		text = look.Wrap(text, max(1, columns-4))
	}
	lines = strings.Split(look.TrimEnds(text), "\n")
	widest := 0
	for i, line := range lines {
		widest = max(widest, look.Width(line))
		if line != "" {
			lines[i] = "  " + line
		}
	}
	corner := widest + 4
	if p.out.terminal {
		corner = min(corner, columns-1)
	}
	t := p.out.theme
	p.print(p.out, t.Accent("┌")+"\n"+joinLines(lines)+strings.Repeat(" ", max(0, corner))+t.Accent("┘")+"\n")
}

// Box prints the one thing that must not be missed. See Printer.Box.
func Box(lines ...string) { Default().Box(lines...) }

// Code prints commands or code to copy. For a command inside a sentence, use
// Strong. Tabs become four spaces.
func (p *Printer) Code(lines ...string) {
	text := strings.TrimRight(look.Plain(strings.Join(lines, "\n")), "\n")
	if text == "" {
		return
	}
	lines = strings.Split(text, "\n")
	for i, line := range lines {
		if line != "" {
			lines[i] = "  " + line
		}
	}
	p.print(p.out, joinLines(lines))
}

// Code prints commands or code to copy. See Printer.Code.
func Code(lines ...string) { Default().Code(lines...) }
