package lein

import (
	"fmt"
	"strings"
	"time"

	"github.com/lein3000zzz/lein3000-ui-cli-go/internal/look"
)

const (
	barCells       = 20
	plainLineEvery = 10 * time.Second
)

// Progress is a bar on screen. It is safe for concurrent use.
type Progress struct {
	p           *Printer
	label       string
	done, total int
	ended       bool
	lastLine    time.Time
	lastDone    int
}

// Bar shows how far a piece of work with a known size has got. Call Done when it
// ends, whether it worked or not:
//
//	bar := lein.Bar("Copying pages", len(pages))
//	defer bar.Done()
func (p *Printer) Bar(label string, total int) *Progress {
	b := &Progress{p: p, label: look.Line(label), total: total}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.err.terminal {
		p.add(b)
	} else {
		b.line()
	}
	return b
}

// Bar shows how far a piece of work with a known size has got. See Printer.Bar.
func Bar(label string, total int) *Progress { return Default().Bar(label, total) }

// Add moves the bar on by n.
func (b *Progress) Add(n int) {
	b.p.mu.Lock()
	defer b.p.mu.Unlock()
	b.set(b.done + n)
}

// Set moves the bar to n.
func (b *Progress) Set(n int) {
	b.p.mu.Lock()
	defer b.p.mu.Unlock()
	b.set(n)
}

func (b *Progress) set(n int) {
	if b.ended {
		return
	}
	b.done = max(0, n)
	if !b.p.err.terminal && b.done != b.lastDone && time.Since(b.lastLine) >= plainLineEvery {
		b.line()
	}
}

// Done leaves the bar where it got to. Later calls do nothing.
func (b *Progress) Done() {
	b.p.mu.Lock()
	defer b.p.mu.Unlock()
	if b.ended {
		return
	}
	b.ended = true
	if b.p.err.terminal {
		b.p.remove(b, b.frame(time.Now(), 0))
	} else if b.done != b.lastDone {
		b.line()
	}
}

func (b *Progress) line() {
	b.lastLine, b.lastDone = time.Now(), b.done
	b.p.write(b.p.err, b.p.err.theme.Fit(fmt.Sprintf("%s: %d of %d\n", b.label, b.done, b.total)))
}

func (b *Progress) frame(time.Time, int) []string {
	lit := barCells
	if b.done < b.total {
		// In floats, because a count of bytes times 20 can overflow an int.
		lit = min(barCells-1, int(float64(b.done)/float64(b.total)*barCells))
	}
	t := b.p.err.theme
	bar := cells(t, lit, barCells) + gap + t.Dim(fmt.Sprintf("%d of %d", b.done, b.total))
	columns, _ := b.p.err.size()
	label := look.Cut(b.label, columns-1-look.Width(gap+bar))
	if label == "" {
		return []string{bar}
	}
	return []string{label + gap + bar}
}

func cells(t look.Theme, lit, all int) string {
	return t.Accent(strings.Repeat("■", lit)) + t.Dim(strings.Repeat("□", all-lit))
}

// Waiting is a loading line on screen. It is safe for concurrent use.
type Waiting struct {
	p     *Printer
	text  string
	start time.Time
	ended bool
}

// Loading shows that work of unknown size is going on, until Done:
//
//	loading := lein.Loading("Loading the model")
//	defer loading.Done()
func (p *Printer) Loading(text string) *Waiting {
	w := &Waiting{p: p, text: look.Line(text), start: time.Now()}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.err.terminal {
		p.add(w)
	} else {
		p.write(p.err, p.err.theme.Fit(joinLines([]string{w.text})))
	}
	return w
}

// Loading shows that work of unknown size is going on. See Printer.Loading.
func Loading(text string) *Waiting { return Default().Loading(text) }

// Done takes the line away. Later calls do nothing.
func (w *Waiting) Done() {
	w.p.mu.Lock()
	defer w.p.mu.Unlock()
	if !w.ended && w.p.err.terminal {
		w.p.remove(w, nil)
	}
	w.ended = true
}

func (w *Waiting) frame(now time.Time, _ int) []string {
	return []string{cells(w.p.err.theme, int(now.Sub(w.start)/frameEvery)%4, 3) + gap + w.text}
}

type stepState int

const (
	stepWaiting stepState = iota
	stepRunning
	stepDone
	stepFailed
	stepSkipped
)

type step struct {
	name, detail string
	state        stepState
}

// StepList is a list of steps on screen. It is safe for concurrent use.
type StepList struct {
	p     *Printer
	steps []step
	at    int
	start time.Time
	ended bool
}

// Steps shows a list of things to do and starts the first. Done, Skip and Fail
// say how the running one went:
//
//	steps := lein.Steps("Create the folders", "Write the files")
//	defer steps.Stop()
//	...
//	steps.Done()
//	...
//	steps.Done("14 files")
func (p *Printer) Steps(names ...string) *StepList {
	s := &StepList{p: p, start: time.Now()}
	for _, name := range names {
		s.steps = append(s.steps, step{name: look.Line(name)})
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if len(s.steps) == 0 {
		s.ended = true
		return s
	}
	s.steps[0].state = stepRunning
	if p.err.terminal {
		p.add(s)
	}
	return s
}

// Steps shows a list of things to do and starts the first. See Printer.Steps.
func Steps(names ...string) *StepList { return Default().Steps(names...) }

// Done ticks off the running step and starts the next. A detail goes next to it.
func (s *StepList) Done(detail ...string) { s.finish(stepDone, strings.Join(detail, " ")) }

// Skip marks the running step as not needed and starts the next.
func (s *StepList) Skip(reason string) { s.finish(stepSkipped, reason) }

// Fail marks the running step as failed and ends the list. The steps after it
// stay as they are.
func (s *StepList) Fail(reason string) { s.finish(stepFailed, reason) }

// Stop ends the list early, with the running step not done. After the last step,
// or after Fail, it does nothing, so it can be deferred.
func (s *StepList) Stop() {
	s.p.mu.Lock()
	defer s.p.mu.Unlock()
	if !s.ended {
		s.steps[s.at].state = stepWaiting
		s.end()
	}
}

func (s *StepList) finish(state stepState, detail string) {
	s.p.mu.Lock()
	defer s.p.mu.Unlock()
	if s.ended {
		return
	}
	now := time.Now()
	s.steps[s.at].state, s.steps[s.at].detail = state, look.Line(detail)
	if !s.p.err.terminal {
		s.p.write(s.p.err, s.p.err.theme.Fit(joinLines([]string{s.line(s.steps[s.at], now)})))
	}
	s.at++
	if state == stepFailed || s.at == len(s.steps) {
		s.end()
		return
	}
	s.steps[s.at].state, s.start = stepRunning, now
}

func (s *StepList) end() {
	s.ended = true
	if s.p.err.terminal {
		s.p.remove(s, s.frame(time.Now(), 0))
	}
}

func (s *StepList) frame(now time.Time, rows int) []string {
	steps := s.steps
	if rows > 0 && len(steps) > rows {
		from := min(max(0, s.at-rows/2), len(steps)-rows)
		steps = steps[from : from+rows]
	}
	lines := make([]string, len(steps))
	for i, step := range steps {
		lines[i] = s.line(step, now)
	}
	return lines
}

func (s *StepList) line(step step, now time.Time) string {
	t := s.p.err.theme
	var line string
	detail := t.Dim
	switch step.state {
	case stepRunning:
		mark := "◧"
		if int(now.Sub(s.start)/frameEvery)%2 == 1 {
			mark = "◨"
		}
		line = t.Accent(mark) + " " + step.name
	case stepDone:
		line = t.Accent("■") + " " + step.name
	case stepFailed:
		line, detail = t.Error("×")+" "+step.name, t.Error
	case stepSkipped:
		line = t.Dim("- " + step.name)
	default:
		line = t.Dim("□ " + step.name)
	}
	if step.detail != "" {
		line += gap + detail(step.detail)
	}
	return line
}
