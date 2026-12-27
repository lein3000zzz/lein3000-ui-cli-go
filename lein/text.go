package lein

import "github.com/lein3000zzz/lein3000-ui-cli-go/internal/look"

// Strong returns s in bold, for the one thing to read first, or for a command
// inside a sentence.
//
// Strong, Dim, Accent and the chips return text to put inside a sentence or
// another piece. It is styled for where results go, so it is plain when that is
// a file or a pipe, even inside a notice that goes to a terminal.
func (p *Printer) Strong(s string) string { return p.out.theme.Strong(look.Line(s)) }

// Strong returns s in bold. See Printer.Strong.
func Strong(s string) string { return Default().Strong(s) }

// Dim returns s made faint, for details.
func (p *Printer) Dim(s string) string { return p.out.theme.Dim(look.Line(s)) }

// Dim returns s made faint. See Printer.Dim.
func Dim(s string) string { return Default().Dim(s) }

// Accent returns s in the accent, for what is done, chosen or running.
func (p *Printer) Accent(s string) string { return p.out.theme.Accent(look.Line(s)) }

// Accent returns s in the accent. See Printer.Accent.
func Accent(s string) string { return Default().Accent(s) }

// Chip returns a small label: [draft].
func (p *Printer) Chip(s string) string { return p.out.theme.Dim("[" + look.PlainLine(s) + "]") }

// Chip returns a small label. See Printer.Chip.
func Chip(s string) string { return Default().Chip(s) }

// ChipStrong returns a small label that stands out.
func (p *Printer) ChipStrong(s string) string {
	t := p.out.theme
	return t.Dim("[") + t.Strong(look.PlainLine(s)) + t.Dim("]")
}

// ChipStrong returns a small label that stands out. See Printer.ChipStrong.
func ChipStrong(s string) string { return Default().ChipStrong(s) }

// ChipLive returns a small label for something that is running: [● running].
func (p *Printer) ChipLive(s string) string {
	t := p.out.theme
	return t.Dim("[") + t.Accent("●") + t.Dim(" "+look.PlainLine(s)+"]")
}

// ChipLive returns a small label for something that is running. See
// Printer.ChipLive.
func ChipLive(s string) string { return Default().ChipLive(s) }
