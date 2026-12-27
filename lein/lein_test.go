package lein

import (
	"bytes"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/charmbracelet/colorprofile"

	"github.com/lein3000zzz/lein3000-ui-cli-go/internal/examples"
	"github.com/lein3000zzz/lein3000-ui-cli-go/internal/look"
)

// plain returns a printer for files, and what it writes to them.
func plain() (p *Printer, out, err *bytes.Buffer) {
	out, err = &bytes.Buffer{}, &bytes.Buffer{}
	return New(WithOutputs(out, err), WithEnv(nil)), out, err
}

// onScreen returns a printer whose two outputs are one terminal, without
// colours.
func onScreen(t *testing.T, columns, rows int) (*Printer, *screen) {
	s := &screen{t: t, rows: rows, lines: []string{""}}
	p := New(WithOutputs(s, s), WithEnv(nil))
	for _, to := range []*sink{p.out, p.err} {
		to.terminal = true
		to.theme = look.NewTheme(colorprofile.NoTTY, look.AccentHue)
		to.size = func() (int, int) { return columns, rows }
	}
	return p, s
}

// A screen understands what this package sends to a terminal, and nothing else.
type screen struct {
	t    *testing.T
	rows int

	mu     sync.Mutex
	lines  []string
	at     int
	writes int
}

var sequence = regexp.MustCompile(`^\x1b\[(\d*)([A-Za-z])`)

func (s *screen) Write(b []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.writes++
	for rest := string(b); rest != ""; {
		if rest[0] == '\r' {
			rest = rest[1:]
			continue
		}
		if m := sequence.FindStringSubmatch(rest); m != nil {
			rest = rest[len(m[0]):]
			switch m[2] {
			case "A":
				n, _ := strconv.Atoi(m[1])
				if n > s.at || s.rows > 0 && n > s.rows-1 {
					s.t.Errorf("moved up %d lines, off the screen", n)
					n = min(n, s.at)
				}
				s.at -= n
			case "J":
				s.lines = append(s.lines[:s.at], "")
			case "K":
			default:
				s.t.Errorf("unexpected sequence %q", m[0])
			}
			continue
		}
		end := strings.IndexAny(rest, "\r\n\x1b")
		switch {
		case end == 0 && rest[0] == '\n':
			s.at++
			if s.at == len(s.lines) {
				s.lines = append(s.lines, "")
			}
			rest = rest[1:]
		case end == 0:
			s.t.Fatalf("unexpected sequence in %q", rest)
		default:
			if end < 0 {
				end = len(rest)
			}
			old := s.lines[s.at]
			if old != "" && !strings.HasPrefix(rest[end:], "\x1b[K") {
				s.t.Errorf("%q was written over %q without clearing the rest", rest[:end], old)
			}
			s.lines[s.at] = rest[:end]
			rest = rest[end:]
		}
	}
	return len(b), nil
}

// text returns everything on screen, with what scrolled away.
func (s *screen) text() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return strings.TrimSuffix(strings.Join(s.lines, "\n"), "\n")
}

func equal(t *testing.T, got, want string) {
	t.Helper()
	if got != want {
		t.Errorf("got:\n%s\n\nwant:\n%s\n\ngot %q", got, want, got)
	}
}

func TestPrintedPieces(t *testing.T) {
	for _, tt := range []struct {
		example string
		toErr   bool
		print   func(*Printer)
	}{
		{"notice", true, func(p *Printer) {
			p.Notice("Index copied", "The old one is kept. Delete it once search looks right.")
		}},
		{"error", true, func(p *Printer) {
			p.Error(errors.New("can't reach the search service"), "Start it with `make up`, then run this again.")
		}},
		{"facts", false, func(p *Printer) {
			p.Facts("Model", "bge-m3", "Chunks", "48210", "Updated", "2 hours ago")
		}},
		{"table", false, func(p *Printer) {
			p.Table([]string{"mode", "nDCG@10", "MRR@10"}, [][]string{
				{"hybrid", "0.812", "0.774"}, {"dense", "0.781", "0.741"}, {"bm25", "0.702", "0.688"},
			})
		}},
		{"tree", false, func(p *Printer) {
			p.Tree("my-service", "cmd/api/main.go", "internal/orders/orders.go", "internal/orders/orders_test.go", "go.mod")
		}},
		{"box", false, func(p *Printer) {
			p.Box("Your key is nk_7f3a91c2", "Keep it somewhere safe. It won't be shown again.")
		}},
		{"chip", false, func(p *Printer) { p.Println(p.Chip("draft")) }},
		{"chip-live", false, func(p *Printer) { p.Println(p.ChipLive("running")) }},
		{"code", false, func(p *Printer) { p.Code("cd my-service", "go test ./...") }},
	} {
		t.Run(tt.example, func(t *testing.T) {
			want := examples.Get(t, tt.example)
			p, out, err := plain()
			tt.print(p)
			got, other := out, err
			if tt.toErr {
				got, other = err, out
			}
			equal(t, got.String(), want+"\n")
			if other.Len() > 0 {
				t.Errorf("the other output got %q", other)
			}
			// The same characters on a terminal, once the colours are gone.
			term, s := onScreen(t, 80, 24)
			tt.print(term)
			equal(t, s.text(), want)
		})
	}
}

func TestColoursOfPieces(t *testing.T) {
	theme := look.NewTheme(colorprofile.TrueColor, look.AccentHue)
	strong, dim, accent, failure := theme.Strong, theme.Dim, theme.Accent, theme.Error
	for _, tt := range []struct {
		name  string
		print func(*Printer)
		want  string
	}{
		{"notice", func(p *Printer) { p.Notice("a", "b\nc") }, strong("a") + "\n" + dim("b") + "\n" + dim("c") + "\n"},
		{"error", func(p *Printer) { p.Error(errors.New("a"), "b") }, theme.ErrorStrong("error:") + " a\n" + dim("b") + "\n"},
		{"facts", func(p *Printer) { p.Facts("a", "b") }, dim("a") + "  b\n"},
		{"table", func(p *Printer) { p.Table([]string{"a"}, [][]string{{"b"}}) }, dim("a") + "\n" + dim("─") + "\nb\n"},
		{"tree", func(p *Printer) { p.Tree("a", "b") }, strong("a") + "\n" + dim("└─ ") + "b\n"},
		{"box", func(p *Printer) { p.Box("a") }, accent("┌") + "\n  a\n     " + accent("┘") + "\n"},
		{"chips", func(p *Printer) { p.Println(p.Chip("a"), p.ChipStrong("b"), p.ChipLive("c")) },
			dim("[a]") + " " + dim("[") + strong("b") + dim("]") + " " + dim("[") + accent("●") + dim(" c]") + "\n"},
		{"steps", func(p *Printer) {
			s := p.Steps("a", "b", "c", "d")
			s.Done("x")
			s.Skip("y")
			s.Fail("z")
		}, accent("■") + " a  " + dim("x") + "\n" + dim("- b") + "  " + dim("y") + "\n" + failure("×") + " c  " + failure("z") + "\n"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			p, out, err := plain()
			p.out.theme, p.err.theme = theme, theme
			tt.print(p)
			equal(t, out.String()+err.String(), tt.want)
		})
	}
}

func TestTableOnANarrowTerminal(t *testing.T) {
	p, s := onScreen(t, 40, 24)
	header := []string{"page", "chunks"}
	rows := [][]string{{"docs.example.com/getting-started/install", "42"}, {"docs.example.com/faq", "7"}}
	p.Table(header, rows)
	equal(t, s.text(), examples.Get(t, "table-narrow"))

	file, out, _ := plain()
	file.Table(header, rows)
	if !strings.Contains(out.String(), rows[0][0]) {
		t.Errorf("a file got a shortened table:\n%s", out)
	}
}

func TestTableShapes(t *testing.T) {
	for _, tt := range []struct {
		name   string
		header []string
		rows   [][]string
		want   string
	}{
		{"nothing", nil, nil, ""},
		{"no rows", []string{"a", "b"}, nil, "a  b\n────\n"},
		{"uneven rows", []string{"a"}, [][]string{{"x", "y"}, {}, {"z"}}, "a\n────\nx  y\n\nz\n"},
		{"empty cells", []string{"a", "b", "c"}, [][]string{{"", "1", ""}, {"x", "", "y"}}, "a  b  c\n───────\n   1\nx     y\n"},
		{"wide characters", []string{"a", "b"}, [][]string{{"世界", "x"}, {"y", "z"}}, "a     b\n───────\n世界  x\ny     z\n"},
		{"line break", []string{"a"}, [][]string{{"x\ny"}}, "a\n───\nx y\n"},
		{"numbers", []string{"n", "t"}, [][]string{{"1,204", "a"}, {"-", "b"}, {"", "c"}, {"+7.5%", "d"}, {"48 210", "e"}},
			"     n  t\n─────────\n 1,204  a\n     -  b\n        c\n +7.5%  d\n48 210  e\n"},
		{"not numbers", []string{"long"}, [][]string{{"1.2.3"}, {"7"}}, "long\n─────\n1.2.3\n7\n"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			p, out, _ := plain()
			p.Table(tt.header, tt.rows)
			equal(t, out.String(), tt.want)
		})
	}
}

func TestBoxOnANarrowTerminal(t *testing.T) {
	p, s := onScreen(t, 20, 24)
	p.Box("one two three four five")
	equal(t, s.text(), "┌\n  one two three\n  four five\n"+strings.Repeat(" ", 17)+"┘")
}

func TestBoxKeepsAKeyWhole(t *testing.T) {
	p, s := onScreen(t, 30, 24)
	p.Box("Your key is sk-live-7f3a91c2-aaaa")
	equal(t, s.text(), "┌\n  Your key is\n  sk-live-7f3a91c2-aaaa\n"+strings.Repeat(" ", 25)+"┘")
}

func TestBoxNarrowerThanAKey(t *testing.T) {
	p, s := onScreen(t, 16, 24)
	p.Box("sk-live-7f3a91c2-aaaa")
	equal(t, s.text(), "┌\n  sk-live-7f3a91c2-aaaa\n"+strings.Repeat(" ", 15)+"┘")
}

func TestOddInput(t *testing.T) {
	for _, tt := range []struct {
		name  string
		print func(*Printer)
		want  string
	}{
		{"no facts", func(p *Printer) { p.Facts() }, ""},
		{"a name without a value", func(p *Printer) { p.Facts("long", "x", "a") }, "long  x\na\n"},
		{"nil error", func(p *Printer) { p.Error(nil, "detail") }, ""},
		{"joined errors", func(p *Printer) { p.Error(errors.Join(errors.New("a"), errors.New("b"))) }, "error: a\nb\n"},
		{"tree with nothing in it", func(p *Printer) { p.Tree("a") }, "a\n"},
		{"tree paths", func(p *Printer) { p.Tree("a", "./b//c", "b/", "d/") }, "a\n├─ b\n│  └─ c\n└─ d\n"},
		{"names that only look the same", func(p *Printer) { p.Tree("a", "caf\xe9", "caf\xe8", "caf\xe9") }, "a\n├─ caf\ufffd\n└─ caf\ufffd\n"},
		{"a style that isn't closed", func(p *Printer) { p.Box("\x1b[31ma", "b") }, "┌\n  a\n  b\n     ┘\n"},
		{"a style after the last line break", func(p *Printer) { p.Error(errors.New("\x1b[31ma\n\x1b[0m")) }, "error: a\n"},
		{"box with a line break at the end", func(p *Printer) { p.Box("a\n") }, "┌\n  a\n     ┘\n"},
		{"spaces behind a colour", func(p *Printer) { p.Facts("a", "\x1b[31mb \x1b[39m") }, "a  b\n"},
		{"no code", func(p *Printer) { p.Code() }, ""},
		{"detail with a line break", func(p *Printer) { p.Notice("a", "b\n") }, "a\nb\n"},
		{"tabs a tool prints itself", func(p *Printer) { p.Println("a\tb") }, "a\tb\n"},
		{"no steps", func(p *Printer) { p.Steps().Done() }, ""},
		{"hostile text", func(p *Printer) { p.Facts("a", "\x1b[2J\x1b]0;owned\x07b\x1b[31mc") }, "a  bc\n"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			p, out, err := plain()
			tt.print(p)
			equal(t, out.String()+err.String(), tt.want)
		})
	}
}

// hostile clears the screen, moves up, hides itself and paints the background.
const hostile = "a\x1b[2J\x1b[3A\x1b[8m\x1b[41mb\x1b]0;c\x07\rd\x9b\u202e\x1b[38m"

func TestHostileText(t *testing.T) {
	for name, print := range map[string]func(*Printer){
		"notice":  func(p *Printer) { p.Notice(hostile, hostile) },
		"error":   func(p *Printer) { p.Error(errors.New(hostile), hostile) },
		"facts":   func(p *Printer) { p.Facts(hostile, hostile) },
		"table":   func(p *Printer) { p.Table([]string{hostile}, [][]string{{hostile}}) },
		"tree":    func(p *Printer) { p.Tree(hostile, hostile+"/"+hostile) },
		"box":     func(p *Printer) { p.Box(hostile) },
		"code":    func(p *Printer) { p.Code(hostile) },
		"println": func(p *Printer) { p.Println(hostile) },
		"printf":  func(p *Printer) { p.Printf("%s\n", hostile) },
		"text": func(p *Printer) {
			p.Println(p.Strong(hostile), p.Dim(hostile), p.Accent(hostile), p.Chip(hostile), p.ChipStrong(hostile), p.ChipLive(hostile))
		},
		"bar":     func(p *Printer) { p.Bar(hostile, 1).Done() },
		"loading": func(p *Printer) { p.Loading(hostile).Done() },
		"steps": func(p *Printer) {
			s := p.Steps(hostile, hostile, hostile)
			s.Done(hostile)
			s.Skip(hostile)
			s.Fail(hostile)
		},
	} {
		t.Run(name, func(t *testing.T) {
			for _, profile := range []colorprofile.Profile{colorprofile.NoTTY, colorprofile.ANSI, colorprofile.TrueColor} {
				p, out, err := plain()
				p.out.theme = look.NewTheme(profile, look.AccentHue)
				p.err.theme = p.out.theme
				print(p)
				got := out.String() + err.String()
				if !strings.Contains(got, "abd\ufffd") {
					t.Errorf("%v: the text itself is gone: %q", profile, got)
				}
				for _, bad := range []string{"\x1b[2J", "\x1b[3A", "\x1b[8m", "41", "\x1b]", "\a", "\r", "\x9b", "\u202e", "\x1b[38m"} {
					if strings.Contains(got, bad) {
						t.Errorf("%v: %q got through in %q", profile, bad, got)
					}
				}
			}
		})
	}
}

func TestNoLineEndsInASpace(t *testing.T) {
	p, out, err := plain()
	p.out.theme = look.NewTheme(colorprofile.TrueColor, look.AccentHue)
	p.err.theme = p.out.theme
	p.Facts("a", "b\t", "c", "\n", "d ", "")
	p.Table([]string{"a ", "b "}, [][]string{{"x", "7 "}, {"y ", ""}})
	p.Error(errors.New(""), "detail ")
	p.Notice("a ", "b ", "", "\n")
	p.Box("a ", "", " ")
	p.Code("a ", " ")
	p.Tree("a ", "b ")
	p.Steps("a ").Done(" ")
	p.Loading("a ").Done()
	for line := range strings.SplitSeq(out.String()+err.String(), "\n") {
		if look.TrimEnds(line) != line {
			t.Errorf("%q ends in a space", line)
		}
	}
}

func TestAccentHue(t *testing.T) {
	var out bytes.Buffer
	env := []string{"TERM=xterm-256color", "COLORTERM=truecolor", "CLICOLOR_FORCE=1"}
	p := New(WithOutputs(&out, &out), WithEnv(env), WithAccentHue(150))
	p.Println(p.Accent("a"))
	equal(t, out.String(), "\x1b[38;2;3;136;61ma\x1b[m\n")
	if r, g, b, _ := p.AccentColor().RGBA(); r>>8 != 3 || g>>8 != 136 || b>>8 != 61 {
		t.Errorf("AccentColor is %d, %d, %d", r>>8, g>>8, b>>8)
	}
}

func TestVeryNarrowTable(t *testing.T) {
	p, s := onScreen(t, 12, 24)
	p.Table([]string{"aaaaaaaa", "bbbbbbbb", "n"}, [][]string{{"aaaaaaaa", "bbbbbbbb", "123456"}})
	// Nothing goes under four columns, and numbers are never cut.
	equal(t, s.text(), "aaa…  bbb…       n\n──────────────────\naaa…  bbb…  123456")

	p, s = onScreen(t, 17, 24)
	p.Table([]string{"a", "b"}, [][]string{{"aaaaaaaa", "bbbbbbbb"}})
	equal(t, s.text(), "a        b\n─────────────────\naaaaaa…  bbbbbbbb")

	p, s = onScreen(t, 16, 24)
	p.Table([]string{"a", "b"}, [][]string{{"aaaaaaaaaa", "bbbbbbbb"}})
	equal(t, s.text(), "a        b\n────────────────\naaaaaa…  bbbbbb…")
}

type fullDisk struct{}

func (fullDisk) Write([]byte) (int, error) { return 0, errors.New("no space left") }

type hinted struct{ error }

func (hinted) Hint() string { return "do this" }

func TestErrorWithAHint(t *testing.T) {
	p, _, err := plain()
	p.Error(fmt.Errorf("outer: %w", hinted{errors.New("inner")}), "detail")
	equal(t, err.String(), "error: outer: inner\ndetail\ndo this\n")
}

func TestErr(t *testing.T) {
	p := New(WithOutputs(fullDisk{}, fullDisk{}), WithEnv(nil))
	p.Notice("not a result")
	if err := p.Err(); err != nil {
		t.Errorf("a notice that got lost counts as a result: %v", err)
	}
	p.Println("a result")
	if err := p.Err(); err == nil || err.Error() != "write the output: no space left" {
		t.Errorf("got %v", err)
	}
}

func TestReport(t *testing.T) {
	for _, tt := range []struct {
		name string
		err  error
		code int
		says string
	}{
		{"nothing wrong", nil, 0, ""},
		{"cancelled", fmt.Errorf("ask: %w", ErrCancelled), 130, ""},
		{"terminated", ErrTerminated, 143, ""},
		{"failed", errors.New("no"), 1, "error: no\n"},
		{"cancelled and cleaned up", errors.Join(ErrCancelled, nil), 130, ""},
		{"cancelled, then terminated", errors.Join(ErrCancelled, ErrTerminated), 143, ""},
		{"cancelled, but not cleaned up", errors.Join(ErrCancelled, errors.New("no")), 1, "error: cancelled\nno\n"},
		{"the same in one sentence", fmt.Errorf("%w (%w)", errors.New("no"), ErrTerminated), 1, "error: no (terminated)\n"},
	} {
		p, out, err := plain()
		if code := p.Report(tt.err); code != tt.code {
			t.Errorf("%s: exit code %d, want %d", tt.name, code, tt.code)
		}
		equal(t, err.String(), tt.says)
		equal(t, out.String(), "")
	}
	p := New(WithOutputs(fullDisk{}, &bytes.Buffer{}), WithEnv(nil))
	p.Println("a result")
	if code := p.Report(nil); code != 1 {
		t.Errorf("a lost result gives exit code %d", code)
	}
}

func TestLog(t *testing.T) {
	p, out, err := plain()
	p.Log("wrote", "a\x1b[2J.go")
	equal(t, err.String(), "wrote a.go\n")
	equal(t, out.String(), "")
}

func TestDefault(t *testing.T) {
	before := Default()
	defer SetDefault(before)
	p, out, _ := plain()
	SetDefault(p)
	Println("a")
	Facts("b", "c")
	equal(t, out.String(), "a\nb  c\n")
}
