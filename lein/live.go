package lein

import (
	"fmt"
	"strings"
	"time"

	"github.com/lein3000zzz/lein3000-ui-cli-go/internal/look"
)

const (
	redrawEvery = 100 * time.Millisecond
	frameEvery  = 300 * time.Millisecond
)

// live is the part of the terminal that is redrawn in place. The cursor always
// rests on the line below it, so a tool that is killed leaves a clean prompt and
// nothing to restore.
type live struct {
	regions []region
	shown   []string // The lines on screen now.
	stop    chan struct{}
}

// A region is a bar, some steps or a loading line. Its methods are called with
// the printer locked.
type region interface {
	// frame returns the lines to show now, at most rows of them if that isn't 0.
	frame(now time.Time, rows int) []string
}

// add puts r on screen under the others.
func (p *Printer) add(r region) {
	p.live.regions = append(p.live.regions, r)
	p.write(p.err, p.endLine()+p.redraw())
	if p.live.stop != nil {
		return
	}
	stop := make(chan struct{})
	p.live.stop = stop
	go func() {
		tick := time.NewTicker(redrawEvery)
		defer tick.Stop()
		for {
			select {
			case <-stop:
				return
			case <-tick.C:
				p.mu.Lock()
				p.write(p.err, p.redraw())
				p.mu.Unlock()
			}
		}
	}()
}

// remove takes r off the screen and leaves last where it can scroll away.
func (p *Printer) remove(r region, last []string) {
	kept := p.live.regions[:0]
	for _, other := range p.live.regions {
		if other != r {
			kept = append(kept, other)
		}
	}
	clear(p.live.regions[len(kept):])
	p.live.regions = kept
	if len(kept) == 0 && p.live.stop != nil {
		close(p.live.stop)
		p.live.stop = nil
	}
	p.write(p.err, p.erase()+p.err.theme.Fit(joinLines(last))+p.redraw())
}

// erase returns what takes the lines off the screen.
func (p *Printer) erase() string {
	if len(p.live.shown) == 0 {
		return ""
	}
	columns, rows := p.err.size()
	// A terminal made narrower since has wrapped the lines.
	up := 0
	for _, line := range p.live.shown {
		up += look.Rows(line, columns)
	}
	if rows > 1 {
		up = min(up, rows-1)
	}
	p.live.shown = nil
	// The cursor may not be in the first column: someone may have typed.
	return fmt.Sprintf("\r\x1b[%dA\x1b[J", up)
}

// redraw returns what brings the lines up to date, or nothing if they are.
func (p *Printer) redraw() string {
	if len(p.live.regions) == 0 || p.held {
		return ""
	}
	now := time.Now()
	columns, rows := p.err.size()
	var lines []string
	for i, r := range p.live.regions {
		room := 0
		if rows > 1 {
			// The others need a line each, and the cursor one.
			room = max(1, rows-1-len(lines)-(len(p.live.regions)-1-i))
		}
		lines = append(lines, r.frame(now, room)...)
	}
	// Lines that scrolled off the top can't be redrawn, so show the last ones.
	if rows > 1 && len(lines) > rows-1 {
		lines = lines[len(lines)-(rows-1):]
	}
	for i, line := range lines {
		// A line that wraps would throw off the count. The last column stays
		// free because some terminals wrap as soon as it is filled.
		lines[i] = p.err.theme.Fit(look.TrimEnds(look.Cut(line, columns-1)))
	}

	narrower, same := false, len(lines) == len(p.live.shown)
	for i, line := range p.live.shown {
		narrower = narrower || look.Width(line) > columns
		same = same && line == lines[i]
	}
	if same {
		return ""
	}
	var b strings.Builder
	switch {
	case narrower:
		b.WriteString(p.erase())
	case len(p.live.shown) > 0:
		fmt.Fprintf(&b, "\r\x1b[%dA", len(p.live.shown))
	}
	for _, line := range lines {
		b.WriteString(line + "\x1b[K\n")
	}
	b.WriteString("\x1b[J")
	p.live.shown = lines
	return b.String()
}

// joinLines ends every line, the last one too, and leaves no spaces before it.
func joinLines(lines []string) string {
	if len(lines) == 0 {
		return ""
	}
	return look.TrimEnds(strings.Join(lines, "\n")) + "\n"
}
