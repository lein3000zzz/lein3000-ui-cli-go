//go:build !windows

package ask

import (
	"bytes"
	"errors"
	"os"
	"reflect"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/charmbracelet/x/term"
	"github.com/creack/pty"

	"github.com/lein3000zzz/lein3000-ui-cli-go/internal/input"
	"github.com/lein3000zzz/lein3000-ui-cli-go/lein"
)

// desk is a real terminal with someone at it.
type desk struct {
	t               *testing.T
	outside, inside *os.File

	mu        sync.Mutex
	output    bytes.Buffer
	hangingUp bool
	done      chan struct{}
}

func newDesk(t *testing.T) *desk {
	outside, inside, err := pty.Open()
	if err != nil {
		t.Skipf("no terminal to test with: %v", err)
	}
	if err := pty.Setsize(inside, &pty.Winsize{Cols: 80, Rows: 24}); err != nil {
		t.Fatal(err)
	}
	d := &desk{t: t, outside: outside, inside: inside, done: make(chan struct{})}
	go func() {
		defer close(d.done)
		b := make([]byte, 4096)
		for {
			n, err := outside.Read(b)
			d.mu.Lock()
			d.output.Write(b[:n])
			stop := err != nil || d.hangingUp
			d.mu.Unlock()
			if bytes.Contains(b[:n], []byte("\x1b[c")) {
				_, _ = outside.WriteString("\x1b[?1;2c") // What kind of terminal it is.
			}
			if stop {
				return
			}
		}
	}()

	beforePrinter, beforeInput := lein.Default(), stdin
	stdin = input.Terminal{File: inside}
	beforeCheck := inputIsTerminal
	inputIsTerminal = func([]string) bool { return true }
	env := []string{"TERM=xterm-256color"}
	lein.SetDefault(lein.New(lein.WithOutputs(inside, inside), lein.WithEnv(env)))
	t.Cleanup(func() {
		lein.SetDefault(beforePrinter)
		stdin, inputIsTerminal = beforeInput, beforeCheck
		_, _ = outside.Close(), inside.Close()
	})
	return d
}

func (d *desk) shown() string {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.output.String()
}

// wait returns once text has been on screen.
func (d *desk) wait(text string) {
	d.t.Helper()
	for range 400 {
		if strings.Contains(d.shown(), text) {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	d.t.Fatalf("%q never showed in %q", text, d.shown())
}

// hangUp closes the terminal, like closing its window. A read that is under way
// would keep it open, so that has to end first.
func (d *desk) hangUp() {
	d.mu.Lock()
	d.hangingUp = true
	d.mu.Unlock()
	_, _ = d.inside.WriteString("x")
	<-d.done
	_ = d.outside.Close()
}

func (d *desk) typeKeys(keys string) { _, _ = d.outside.WriteString(keys) }

// ended returns what the question returned, unless it hangs.
func ended(t *testing.T, result <-chan error) error {
	t.Helper()
	select {
	case err := <-result:
		return err
	case <-time.After(5 * time.Second):
		t.Fatal("the question never ended")
		return nil
	}
}

func askText(options ...Option) <-chan error {
	result := make(chan error, 1)
	go func() {
		_, err := Text("Name?", options...)
		result <- err
	}()
	return result
}

func TestEveryWayOut(t *testing.T) {
	signal := func(s syscall.Signal) func(*desk) {
		return func(*desk) { _ = syscall.Kill(os.Getpid(), s) }
	}
	for _, tt := range []struct {
		name  string
		leave func(*desk)
		want  error
	}{
		{"answer", func(d *desk) { d.typeKeys("a\r") }, nil},
		{"escape", func(d *desk) { d.typeKeys("\x1b") }, ErrCancelled},
		{"ctrl+c", func(d *desk) { d.typeKeys("\x03") }, ErrCancelled},
		{"ctrl+c on a Cyrillic layout", func(d *desk) { d.typeKeys("\x1b[1089;5u") }, ErrCancelled},
		{"SIGINT", signal(syscall.SIGINT), ErrCancelled},
		{"SIGTERM", signal(syscall.SIGTERM), ErrTerminated},
	} {
		t.Run(tt.name, func(t *testing.T) {
			d := newDesk(t)
			before, err := term.GetState(d.inside.Fd())
			if err != nil {
				t.Fatal(err)
			}
			result := askText()
			d.wait("Name?")
			tt.leave(d)
			if err := ended(t, result); !errors.Is(err, tt.want) {
				t.Errorf("got %v, want %v", err, tt.want)
			}
			if after, err := term.GetState(d.inside.Fd()); err != nil || !reflect.DeepEqual(before, after) {
				t.Errorf("the terminal isn't as it was: %v", err)
			}
			// Paste mode is off again and the cursor shows.
			out := d.shown()
			if strings.LastIndex(out, "\x1b[?2004l") < strings.LastIndex(out, "\x1b[?2004h") {
				t.Error("paste mode is still on")
			}
			if strings.LastIndex(out, "\x1b[?25l") > strings.LastIndex(out, "\x1b[?25h") {
				t.Error("the cursor is still hidden")
			}
		})
	}
}

func TestTerminalCloses(t *testing.T) {
	d := newDesk(t)
	result := askText()
	d.wait("Name?")
	d.hangUp()
	if err := ended(t, result); err == nil || errors.Is(err, ErrCancelled) {
		t.Errorf("got %v", err)
	}
}

func TestCheckThatPrints(t *testing.T) {
	d := newDesk(t)
	result := askText(WithCheck(func(string) error {
		lein.Println("from the check")
		if _, err := Confirm("Another?"); !errors.Is(err, errOpen) {
			t.Errorf("a question inside a question: %v", err)
		}
		return lein.Err()
	}))
	d.wait("Name?")
	d.typeKeys("a\r")
	if err := ended(t, result); err != nil {
		t.Error(err)
	}
	d.wait("from the check")
}

func TestKeysTypedDuringACheck(t *testing.T) {
	d := newDesk(t)
	started, finish := make(chan struct{}, 2), make(chan struct{})
	result := make(chan string, 1)
	go func() {
		got, _ := Text("Name?", WithCheck(func(s string) error {
			started <- struct{}{}
			<-finish
			return lowercase(s)
		}))
		result <- got
	}()
	d.wait("Name?")
	d.typeKeys("A\r")
	<-started
	d.typeKeys("\x7fbc\r")
	time.Sleep(50 * time.Millisecond) // Let the keys arrive before the check ends.
	close(finish)
	select {
	case got := <-result:
		if got != "bc" {
			t.Errorf("got %q", got)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the keys got lost")
	}
}

func TestSlowCheckCanBeCancelled(t *testing.T) {
	d := newDesk(t)
	started, finish := make(chan struct{}), make(chan struct{})
	defer close(finish)
	result := askText(WithCheck(func(string) error {
		close(started)
		<-finish
		return nil
	}))
	d.wait("Name?")
	d.typeKeys("a\r")
	<-started
	d.typeKeys("\x03")
	if err := ended(t, result); !errors.Is(err, ErrCancelled) {
		t.Errorf("got %v", err)
	}
}

func TestBarAroundAQuestion(t *testing.T) {
	d := newDesk(t)
	bar := lein.Bar("Copying", 2)
	d.wait("0 of 2")
	result := askText()
	d.wait("Name?")
	bar.Add(1)
	lein.Println("printed meanwhile")
	time.Sleep(150 * time.Millisecond) // Long enough for a redraw, if there were one.
	if out := d.shown(); strings.Contains(out, "1 of 2") || strings.Contains(out, "printed meanwhile") {
		t.Errorf("something was drawn over the question: %q", out)
	}
	d.typeKeys("a\r")
	if err := ended(t, result); err != nil {
		t.Error(err)
	}
	bar.Done()
	d.wait("1 of 2")
	out := d.shown()
	if answer, printed := strings.LastIndex(out, "Name?"), strings.Index(out, "printed meanwhile"); printed < answer {
		t.Errorf("not in order: %q", out)
	}
}

func TestInputThatIsNoTerminal(t *testing.T) {
	newDesk(t)
	inputIsTerminal = func([]string) bool { return false }
	var none *NoTerminalError
	if err := ended(t, askText()); !errors.As(err, &none) {
		t.Errorf("got %v", err)
	}
}
