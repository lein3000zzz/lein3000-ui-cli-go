package ask

import (
	"bytes"
	"errors"
	"io"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"

	"github.com/lein3000zzz/lein3000-ui-cli-go/internal/bridge"
	"github.com/lein3000zzz/lein3000-ui-cli-go/internal/examples"
	"github.com/lein3000zzz/lein3000-ui-cli-go/internal/look"
	"github.com/lein3000zzz/lein3000-ui-cli-go/lein"
)

var (
	noColour = look.NewTheme(colorprofile.NoTTY, look.AccentHue)
	colour   = look.NewTheme(colorprofile.TrueColor, look.AccentHue)
)

// press sends keys to a question: names in <>, everything else as typed.
func press(m *model, keys string) {
	for keys != "" {
		var key tea.KeyPressMsg
		if name, rest, ok := strings.Cut(keys, ">"); ok && keys[0] == '<' {
			key = tea.KeyPressMsg{Code: map[string]rune{
				"<up": tea.KeyUp, "<down": tea.KeyDown, "<enter": tea.KeyEnter, "<esc": tea.KeyEscape,
				"<end": tea.KeyEnd, "<pgdown": tea.KeyPgDown, "<home": tea.KeyHome, "<back": tea.KeyBackspace, "<left": tea.KeyLeft,
			}[name]}
			if name == "<ctrl+c" {
				key = tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl}
			}
			keys = rest
		} else {
			r := []rune(keys)[0]
			key = tea.KeyPressMsg{Code: r, Text: string(r)}
			if r == '_' {
				key = tea.KeyPressMsg{Code: tea.KeySpace, Text: " "}
			}
			keys = keys[len(string(r)):]
		}
		send(m, key)
	}
}

// send hands over a message, and what comes back from a check.
func send(m *model, msg tea.Msg) {
	if _, cmd := m.Update(msg); cmd != nil {
		if back, ok := cmd().(checked); ok {
			m.Update(back)
		}
	}
}

func atLeast(n int, chosen ...int) *pick {
	p := newPick([]string{"a", "b", "c"}, chosen, true)
	p.least = n
	return p
}

func open(question string, p prompt) *model {
	return &model{prompt: p, question: question, theme: noColour, columns: 80, rows: 24}
}

func equal(t *testing.T, got, want string) {
	t.Helper()
	if got != want {
		t.Errorf("got:\n%s\n\nwant:\n%s\n\ngot %q", got, want, got)
	}
}

func lowercase(s string) error {
	if s != strings.ToLower(s) || strings.Contains(s, " ") {
		return errors.New("Use lowercase letters, digits and dashes.") //nolint:revive,staticcheck // Shown as a sentence.
	}
	return nil
}

func TestQuestionsLookLikeTheExamples(t *testing.T) {
	for _, tt := range []struct {
		example, question string
		prompt            prompt
		keys              string
		cursor            int // Column on the first line, or -1 if hidden.
	}{
		{"confirm", "Delete the old index?", &confirm{}, "", 28},
		{"pick-one", "Which architecture?", newPick([]string{"Hexagonal", "Vertical slice", "Modular monolith"}, nil, false), "", -1},
		{"pick-several", "Which languages?", newPick([]string{"Go", "TypeScript", "Rust"}, []int{2}, true), " <down>", -1},
		{"text", "Project name?", newText(config{}, false), "my-service", 24},
		{"text-invalid", "Project name?", newText(config{check: lowercase}, false), "My Service<enter>", 24},
		{"password", "Password?", newText(config{}, true), "12345678", 18},
	} {
		t.Run(tt.example, func(t *testing.T) {
			m := open(tt.question, tt.prompt)
			press(m, strings.ReplaceAll(tt.keys, " <down>", "\x00"))
			if tt.example == "pick-several" {
				m = open(tt.question, tt.prompt)
				m.Update(tea.KeyPressMsg{Code: tea.KeySpace, Text: " "})
				press(m, "<down>")
			}
			v := m.View()
			equal(t, v.Content, examples.Get(t, tt.example))
			switch {
			case v.Cursor == nil && tt.cursor >= 0:
				t.Error("the cursor is hidden")
			case v.Cursor != nil && (v.Cursor.X != tt.cursor || v.Cursor.Y != 0):
				t.Errorf("the cursor is at %d, %d, want %d, 0", v.Cursor.X, v.Cursor.Y, tt.cursor)
			}
		})
	}
}

func TestColoursOfQuestions(t *testing.T) {
	c := colour
	for _, tt := range []struct {
		name   string
		prompt prompt
		keys   string
		want   string
	}{
		{"confirm", &confirm{yes: true}, "", c.Strong("Q?") + " " + c.Dim("[Y/n]")},
		{"one", newPick([]string{"a", "b"}, []int{1}, false), "",
			c.Strong("Q?") + "\n  a\n" + c.Accent("› b") + "\n\n" + c.Dim("↑↓ move  enter choose  esc cancel")},
		{"several", newPick([]string{"a", "b"}, []int{1}, true), "",
			c.Strong("Q?") + "\n" + c.Accent("›") + " " + c.Dim("□") + " a\n  " + c.Accent("■") + " b\n\n" +
				c.Dim("↑↓ move  space select  enter done  esc cancel")},
		{"default", newText(config{initial: "x"}, false), "", c.Strong("Q?") + " " + c.Dim("x")},
		{"refused", newText(config{}, false), "<enter>", c.Strong("Q?") + "\n" + c.Error("This can't be empty.")},
	} {
		t.Run(tt.name, func(t *testing.T) {
			m := open("Q?", tt.prompt)
			m.theme = colour
			press(m, tt.keys)
			equal(t, m.View().Content, tt.want)
		})
	}
}

func TestAnswers(t *testing.T) {
	abc := []string{"a", "b", "c"}
	for _, tt := range []struct {
		name   string
		prompt prompt
		keys   string
		want   string // "" while the question is still open.
	}{
		{"yes", &confirm{}, "y", "yes"},
		{"no", &confirm{yes: true}, "N", "no"},
		{"enter means no", &confirm{}, "<enter>", "no"},
		{"enter means yes", &confirm{yes: true}, "<enter>", "yes"},
		{"the Y key on a Russian layout", &confirm{}, "н", ""},
		{"another key", &confirm{}, "x", ""},
		{"first", newPick(abc, nil, false), "<enter>", "a"},
		{"goes round upwards", newPick(abc, nil, false), "<up><enter>", "c"},
		{"goes round downwards", newPick(abc, nil, false), "<down><down><down><enter>", "a"},
		{"end and home", newPick(abc, nil, false), "<end><home><down><enter>", "b"},
		{"a page down stops at the end", newPick(abc, nil, false), "<down><pgdown><enter>", "c"},
		{"starts on the chosen one", newPick(abc, []int{9, 2, 1}, false), "<enter>", "c"},
		{"none of several", newPick(abc, nil, true), "<enter>", "none"},
		{"some of several", newPick(abc, []int{2, 0}, true), "<enter>", "a, c"},
		{"too few", atLeast(2, 0), "<enter>", ""},
		{"too few, then enough", atLeast(2, 0), "<enter><down>_<enter>", "a, b"},
		{"text", newText(config{}, false), " my name <enter>", "my name"},
		{"edited", newText(config{}, false), "ac<left>b<back>b<enter>", "abc"},
		{"empty", newText(config{}, false), "<enter>", ""},
		{"spaces only", newText(config{}, false), "  <enter>", ""},
		{"empty and optional", newText(config{optional: true}, false), "<enter>", "none"},
		{"default", newText(config{initial: "x"}, false), "<enter>", "x"},
		{"instead of the default", newText(config{initial: "x"}, false), "y<enter>", "y"},
		{"refused", newText(config{check: lowercase}, false), "A<enter>", ""},
		{"a refused default", newText(config{initial: "A", check: lowercase}, false), "<enter>", ""},
		{"a default with spaces", newText(config{initial: " a\tb "}, false), "<enter>", "a    b"},
		{"refused, then fixed", newText(config{check: lowercase}, false), "A<enter><back>a<enter>", "a"},
		{"password", newText(config{}, true), "secret<enter>", "hidden"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			m := open("Q?", tt.prompt)
			press(m, tt.keys)
			if tt.want == "" {
				if m.ended {
					t.Fatalf("answered %q", tt.prompt.answer())
				}
				return
			}
			if !m.answered {
				t.Fatal("still open")
			}
			equal(t, tt.prompt.answer(), tt.want)
		})
	}
}

func TestReasonGoesAwayWithTheNextKey(t *testing.T) {
	m := open("Q?", newText(config{}, false))
	press(m, "<enter>a")
	equal(t, m.View().Content, "Q? a")
}

func TestReasonSurvivesKeysTypedDuringTheCheck(t *testing.T) {
	m := open("Q?", newText(config{check: func(string) error { return errors.New("no") }}, false))
	press(m, "a")
	_, check := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	m.Update(tea.KeyPressMsg{Code: 'b', Text: "b"})
	m.Update(check())
	equal(t, m.View().Content, "Q? ab\nno")
	press(m, "c")
	equal(t, m.View().Content, "Q? abc")
}

func TestPaste(t *testing.T) {
	m := open("Q?", newText(config{}, false))
	send(m, tea.PasteMsg{Content: "one\ntwo\x1b[2J\u202e"})
	equal(t, m.View().Content, "Q? one two")
	press(m, "<enter>")
	equal(t, m.prompt.(*text).value, "one two")

	m = open("Q?", newText(config{}, true))
	send(m, tea.PasteMsg{Content: "se\tcret"})
	equal(t, m.View().Content, "Q?\nThe pasted text has a line break, a tab or another hidden character.")
	for _, lossy := range []string{"pa\xffss", "pa\ufffdss"} {
		send(m, tea.PasteMsg{Content: lossy})
		if m.prompt.(*text).refused == nil {
			t.Errorf("%q was pasted", lossy)
		}
	}
	if _, cmd := m.Update(tea.KeyPressMsg{Code: 'v', Mod: tea.ModCtrl}); cmd != nil {
		t.Error("Ctrl+V reads the clipboard by itself")
	}
	send(m, tea.PasteMsg{Content: " 密码é \r\n"})
	equal(t, m.View().Content, "Q? •••••")
	if x := m.View().Cursor.X; x != 8 {
		t.Errorf("the cursor is at %d, want 8", x)
	}
	press(m, "<enter>")
	equal(t, m.prompt.(*text).value, " 密码é ")
}

func TestLongList(t *testing.T) {
	m := open("Q?", newPick(strings.Split("abcdefghij", ""), nil, false))
	m.rows = 6
	keys := "\n\n↑↓ move  enter choose  esc cancel"
	equal(t, m.View().Content, "Q?\n› a\n  b\n  c"+keys+"  1 of 10")
	press(m, "<down><down><down><down>")
	equal(t, m.View().Content, "Q?\n  d\n› e\n  f"+keys+"  5 of 10")
	press(m, "<home><pgdown>")
	equal(t, m.View().Content, "Q?\n  c\n› d\n  e"+keys+"  4 of 10")
	press(m, "<end>")
	equal(t, m.View().Content, "Q?\n  h\n  i\n› j"+keys+"  10 of 10")
}

func TestNarrowTerminal(t *testing.T) {
	for name, p := range map[string]prompt{
		"one":     newPick([]string{strings.Repeat("a", 50)}, nil, false),
		"several": newPick([]string{strings.Repeat("a", 50)}, nil, true),
		"default": newText(config{initial: strings.Repeat("a", 50)}, false),
		"typed":   newText(config{}, false),
		"hidden":  newText(config{}, true),
		"confirm": &confirm{},
		"refused": newText(config{check: func(string) error { return errors.New(strings.Repeat("no ", 20)) }}, false),
	} {
		t.Run(name, func(t *testing.T) {
			m := open("A rather long question?", p)
			m.Update(tea.WindowSizeMsg{Width: 20, Height: 24})
			if name == "refused" {
				press(m, "a<enter>")
			}
			if name == "typed" || name == "hidden" {
				press(m, strings.Repeat("a", 50))
			}
			if c := m.View().Cursor; c != nil && c.X >= 20 {
				t.Errorf("the cursor is at %d", c.X)
			}
			for line := range strings.SplitSeq(m.View().Content, "\n") {
				if look.Width(line) > 20 {
					t.Errorf("%q is wider than the terminal", line)
				}
			}
		})
	}
}

// session replaces the terminal, with keys already typed into it.
func session(t *testing.T, keys string) *bytes.Buffer {
	var screen bytes.Buffer
	before, beforeInput, beforeCheck := bridge.Open, stdin, inputIsTerminal
	t.Cleanup(func() { bridge.Open, stdin, inputIsTerminal = before, beforeInput, beforeCheck })
	bridge.Open = func() bridge.Screen {
		return bridge.Screen{
			W: &screen, Env: []string{"TERM=xterm-256color"}, Theme: noColour, Terminal: true,
			Hold: func() (func(), bool) { return func() {}, true },
		}
	}
	stdin = strings.NewReader(keys)
	inputIsTerminal = func([]string) bool { return true }
	return &screen
}

func TestWholeQuestion(t *testing.T) {
	screen := session(t, "\x1b[B\r")
	i, err := PickOne("Which architecture?", []string{"Vertical slice", "Hexagonal"})
	if err != nil || i != 1 {
		t.Fatalf("got %d, %v", i, err)
	}
	if want := examples.Get(t, "answered") + "\n"; !strings.HasSuffix(screen.String(), want) {
		t.Errorf("the screen ends in %q, want %q", tail(screen), want)
	}

	session(t, "y")
	if yes, err := Confirm("Sure?"); err != nil || !yes {
		t.Errorf("Confirm: %v, %v", yes, err)
	}
	session(t, " \x1b[B\x1b[B \r")
	if got, err := PickSeveral("Which?", []string{"a", "b", "c"}); err != nil || !slices.Equal(got, []int{0, 2}) {
		t.Errorf("PickSeveral: %v, %v", got, err)
	}
	session(t, "my-service\r")
	if got, err := Text("Name?"); err != nil || got != "my-service" {
		t.Errorf("Text: %q, %v", got, err)
	}
	screen = session(t, " pass word \r")
	if got, err := Password("Password?"); err != nil || got != " pass word " {
		t.Errorf("Password: %q, %v", got, err)
	}
	if strings.Contains(screen.String(), "pass") {
		t.Error("the password was shown")
	}
	if want := examples.Get(t, "password-answered") + "\n"; !strings.HasSuffix(screen.String(), want) {
		t.Errorf("the screen ends in %q, want %q", tail(screen), want)
	}
}

func tail(b *bytes.Buffer) string { return b.String()[max(0, b.Len()-80):] }

func TestCancel(t *testing.T) {
	screen := session(t, "\x03")
	i, err := PickOne("Which architecture?", []string{"a"})
	if !errors.Is(err, ErrCancelled) || i != -1 {
		t.Errorf("got %d, %v", i, err)
	}
	if want := examples.Get(t, "cancelled") + "\n"; !strings.HasSuffix(screen.String(), want) {
		t.Errorf("the screen ends in %q, want %q", tail(screen), want)
	}
	session(t, "\x03")
	if yes, err := Confirm("Sure?", WithYes()); yes || !errors.Is(err, ErrCancelled) {
		t.Errorf("a cancelled Confirm says %v, %v", yes, err)
	}
}

func TestWithoutATerminal(t *testing.T) {
	before := lein.Default()
	defer lein.SetDefault(before)
	var out bytes.Buffer
	lein.SetDefault(lein.New(lein.WithOutputs(io.Discard, &out), lein.WithEnv(nil)))

	_, err := PickOne("Which architecture?", []string{"a"}, WithFlag("--arch"))
	if CanAsk() {
		t.Error("says it can ask")
	}
	var none *NoTerminalError
	if !errors.As(err, &none) || none.Flag != "--arch" {
		t.Fatalf("got %v", err)
	}
	lein.Error(err)
	equal(t, out.String(), examples.Get(t, "no-terminal")+"\n")

	// The same with someone at the keyboard, but nowhere to show the question.
	beforeCheck := inputIsTerminal
	defer func() { inputIsTerminal = beforeCheck }()
	inputIsTerminal = func([]string) bool { return true }
	if _, err := Confirm("Sure?"); !errors.As(err, &none) {
		t.Errorf("got %v", err)
	}
}

func TestNothingToChooseFrom(t *testing.T) {
	session(t, "\r")
	if !CanAsk() {
		t.Error("says it can't ask")
	}
	if _, err := PickOne("Which?", nil); err == nil {
		t.Error("no error")
	}
}

func TestAtLeast(t *testing.T) {
	p := newPick([]string{"Go", "TypeScript"}, nil, true)
	p.least = 1
	m := open("Which languages?", p)
	press(m, "<enter>")
	equal(t, m.View().Content, examples.Get(t, "pick-refused"))
	press(m, "<down>")
	if strings.Contains(m.View().Content, "Choose") {
		t.Error("the reason is still there after the next key")
	}
	// The reason takes a row of its own from a long list.
	long := newPick(strings.Split("abcdefghij", ""), nil, true)
	long.least = 1
	m = open("Q?", long)
	m.rows = 7
	press(m, "<enter>")
	if got := strings.Count(m.View().Content, "\n") + 1; got > 7 {
		t.Errorf("%d rows in a terminal of 7", got)
	}

	// Never more than there are.
	session(t, " \r")
	if got, err := PickSeveral("Q?", []string{"a"}, WithAtLeast(5)); err != nil || len(got) != 1 {
		t.Errorf("got %v, %v", got, err)
	}
	session(t, "\r \r")
	if got, err := PickSeveral("Q?", []string{"a", "b"}, WithAtLeast(1)); err != nil || !slices.Equal(got, []int{0}) {
		t.Errorf("got %v, %v", got, err)
	}
}

func TestLongQuestionsWrap(t *testing.T) {
	const long = "Delete the old index and every snapshot that was made from it?"
	m := open(long, &confirm{})
	m.columns = 40
	equal(t, m.View().Content, "Delete the old index and every\nsnapshot that was made from it? [y/N]")
	if c := m.View().Cursor; c.X != 38 || c.Y != 1 {
		t.Errorf("the cursor is at %d, %d", c.X, c.Y)
	}
	m = open(long, newText(config{}, false))
	m.columns = 40
	press(m, "ab")
	equal(t, m.View().Content, "Delete the old index and\nevery snapshot that was made\nfrom it? ab")
	if c := m.View().Cursor; c.X != 11 || c.Y != 2 {
		t.Errorf("the cursor is at %d, %d", c.X, c.Y)
	}
	m = open(long, newPick(strings.Split("abcdefghij", ""), nil, false))
	m.columns, m.rows = 40, 7
	equal(t, m.View().Content, "Delete the old index and every snapshot\nthat was made from it?\n› a\n  b\n  c\n\n↑↓ move  enter choose  esc can…  1 of 10")
}

func TestCancelKeys(t *testing.T) {
	for _, key := range []tea.KeyPressMsg{
		{Code: tea.KeyEscape}, {Code: 'c', Mod: tea.ModCtrl},
		{Code: '\u0441', Mod: tea.ModCtrl}, {Code: '\u0441', BaseCode: 'c', Mod: tea.ModCtrl},
	} {
		m := open("Q?", newText(config{}, false))
		m.Update(key)
		if !m.cancelled || m.answered {
			t.Errorf("%s doesn't cancel", key)
		}
	}
	if !open("Q?", &confirm{}).View().KeyboardEnhancements.ReportAlternateKeys {
		t.Error("the terminal isn't asked which key it was")
	}
}

func TestLineFeedIsEnter(t *testing.T) {
	session(t, "name\n")
	if got, err := Text("Q?"); err != nil || got != "name" {
		t.Errorf("got %q, %v", got, err)
	}
}

func TestOptions(t *testing.T) {
	session(t, "\r")
	if yes, err := Confirm("Q?", WithYes()); err != nil || !yes {
		t.Errorf("WithYes: %v, %v", yes, err)
	}
	session(t, "\r")
	if i, err := PickOne("Q?", []string{"a", "b"}, WithChosen(1)); err != nil || i != 1 {
		t.Errorf("WithChosen: %d, %v", i, err)
	}
	session(t, "\r")
	if got, err := Text("Q?", WithDefault("x")); err != nil || got != "x" {
		t.Errorf("WithDefault: %q, %v", got, err)
	}
	session(t, "\r")
	if got, err := Password("Q?", WithOptional()); err != nil || got != "" {
		t.Errorf("WithOptional: %q, %v", got, err)
	}
	session(t, "A\r\x7fa\r")
	if got, err := Text("Q?", WithCheck(lowercase)); err != nil || got != "a" {
		t.Errorf("WithCheck: %q, %v", got, err)
	}
	session(t, "\r\x03")
	if _, err := Password("Q?", WithDefault("shown")); !errors.Is(err, ErrCancelled) {
		t.Errorf("a password has a default: %v", err)
	}
}

func TestHostileText(t *testing.T) {
	const bad = "a\x1b[2J\x1b]0;x\x07\r\u202eb"
	screen := session(t, "\r")
	if _, err := PickOne(bad, []string{bad}); err != nil {
		t.Fatal(err)
	}
	m := open("Q?", newText(config{initial: bad, check: func(string) error { return errors.New(bad) }}, false))
	press(m, "x<enter>")
	for _, got := range []string{screen.String(), m.View().Content} {
		for _, part := range []string{"\x1b]0;x", "\u202e"} {
			if strings.Contains(got, part) {
				t.Errorf("%q got through in %q", part, got)
			}
		}
		if !strings.Contains(got, "ab") {
			t.Errorf("the text is gone from %q", got)
		}
	}
	equal(t, newPick([]string{bad}, nil, false).choices[0], "ab")
}
