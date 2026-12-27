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
	lines   int    // How many are on screen now.
	shown   string // What they say.
	stop    chan struct{}
}

// A region is a bar, some steps or a loading line. Its methods are called with
// the printer locked.
type region interface {
	// frame returns the lines to show now, trying to stay within rows if that
	// isn't 0.
	frame(now time.Time, rows int) []string
}

// add puts r on screen under the others.
func (p *Printer) add(r region) {
	p.live.regions = append(p.live.regions, r)
	p.draw()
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
				p.draw()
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
	p.erase()
	p.write(p.err, joinLines(last))
	p.draw()
}

func (p *Printer) erase() {
	if p.live.lines > 0 {
		p.write(p.err, fmt.Sprintf("\x1b[%dA\x1b[J", p.live.lines))
	}
	p.live.lines, p.live.shown = 0, ""
}

func (p *Printer) draw() {
	if len(p.live.regions) == 0 {
		return
	}
	now := time.Now()
	columns, rows := p.err.size()
	var lines []string
	for _, r := range p.live.regions {
		lines = append(lines, r.frame(now, max(0, rows-1))...)
	}
	// Lines that scrolled off the top can't be redrawn, so show the last ones.
	if rows > 1 && len(lines) > rows-1 {
		lines = lines[len(lines)-(rows-1):]
	}
	for i, line := range lines {
		// A line that wraps would throw off the count. The last column stays
		// free because some terminals wrap as soon as it is filled.
		lines[i] = look.Cut(line, columns-1)
	}
	text := p.err.theme.Fit(joinLines(lines))
	if text == p.live.shown {
		return
	}
	var b strings.Builder
	if p.live.lines > 0 {
		fmt.Fprintf(&b, "\x1b[%dA", p.live.lines)
	}
	b.WriteString(strings.ReplaceAll(text, "\n", "\x1b[K\n"))
	if p.live.lines > len(lines) {
		b.WriteString("\x1b[J")
	}
	p.write(p.err, b.String())
	p.live.lines, p.live.shown = len(lines), text
}

// joinLines ends every line, the last one too.
func joinLines(lines []string) string {
	if len(lines) == 0 {
		return ""
	}
	return strings.Join(lines, "\n") + "\n"
}
