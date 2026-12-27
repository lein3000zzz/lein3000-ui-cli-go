package tui

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/lein3000zzz/lein3000-ui-cli-go/internal/examples"
	"github.com/lein3000zzz/lein3000-ui-cli-go/internal/look"
	"github.com/lein3000zzz/lein3000-ui-cli-go/lein"
)

// use makes the default printer one without colours, or with all of them.
func use(t *testing.T, colours bool) {
	before := lein.Default()
	t.Cleanup(func() { lein.SetDefault(before) })
	var env []string
	if colours {
		env = []string{"TERM=xterm-256color", "COLORTERM=truecolor", "CLICOLOR_FORCE=1"}
	}
	lein.SetDefault(lein.New(lein.WithOutputs(io.Discard, io.Discard), lein.WithEnv(env)))
}

var keys = map[string]tea.KeyPressMsg{
	"up": {Code: tea.KeyUp}, "down": {Code: tea.KeyDown}, "left": {Code: tea.KeyLeft}, "right": {Code: tea.KeyRight},
	"home": {Code: tea.KeyHome}, "end": {Code: tea.KeyEnd}, "pgup": {Code: tea.KeyPgUp}, "pgdown": {Code: tea.KeyPgDown},
	"tab": {Code: tea.KeyTab}, "shift+tab": {Code: tea.KeyTab, Mod: tea.ModShift},
	"enter": {Code: tea.KeyEnter}, "esc": {Code: tea.KeyEscape},
}

func key(name string) tea.KeyPressMsg {
	if k, ok := keys[name]; ok {
		return k
	}
	return tea.KeyPressMsg{Code: []rune(name)[0], Text: name}
}

func equal(t *testing.T, got, want string) {
	t.Helper()
	if got != want {
		t.Errorf("got:\n%s\n\nwant:\n%s\n\ngot %q", got, want, got)
	}
}

func scores() *Table {
	return NewTable([]string{"mode", "nDCG@10", "MRR@10"},
		[]string{"hybrid", "0.812", "0.774"}, []string{"dense", "0.781", "0.741"}, []string{"bm25", "0.702", "0.688"})
}

func field(text string) *Field {
	f := NewField("Name", "")
	f.Focus()
	f.SetValue(text)
	return f
}

func TestExamples(t *testing.T) {
	use(t, false)
	tabs := NewTabs("Overview", "Steps", "Logs")
	tabs.Select(1)
	frame := Frame{Title: "Projects", Status: "3 projects", Keys: Keys("↑↓", "move", "enter", "open", "q", "quit")}
	columns, rows := frame.Body(60, 8)
	line, _ := field("my-service").View(40)
	for name, got := range map[string]string{
		"frame":         frame.View(60, 8, NewList("my-service", "search", "billing").View(columns, rows)),
		"list-empty":    NewList().View(40, 5),
		"table-current": scores().View(40, 10),
		"tabs":          tabs.View(39),
		"dialog":        NewDialog("Delete my-service?", "This can't be undone.", "Keep it", "Delete").View(26, 7),
		"field":         line,
	} {
		t.Run(name, func(t *testing.T) { equal(t, got, examples.Get(t, name)) })
	}
}

func TestColours(t *testing.T) {
	use(t, true)
	c := theme()
	refused := field("a")
	refused.Refuse(errors.New("no"))
	refusedView, _ := refused.View(40)
	blurred := NewField("b", "x")
	blurredView, cursor := blurred.View(40)
	if cursor != nil {
		t.Error("a field without the focus shows a cursor")
	}
	for name, pair := range map[string][2]string{
		"frame":   {Frame{Title: "a", Status: "b", Keys: "c"}.View(4, 5, "d"), c.Strong("a") + "  " + c.Dim("b") + "\n" + c.Dim("────") + "\nd\n\n" + c.Dim("c")},
		"list":    {NewList("a", "b").View(9, 9), c.Accent("› a") + "\n  b"},
		"empty":   {NewList().View(20, 9), c.Dim("  Nothing here.")},
		"table":   {NewTable([]string{"a"}, []string{"b"}).View(9, 9), c.Dim("  a") + "\n" + c.Dim("  ─") + "\n" + c.Accent("› b")},
		"tabs":    {NewTabs("a", "b").View(5), c.Strong("a") + "  " + c.Dim("b") + "\n" + c.Accent("━") + c.Dim("──") + c.Dim("─") + c.Dim("─")},
		"dialog":  {NewDialog("a", "", "b").View(8, 5), c.Accent("┌") + "\n  " + c.Strong("a") + "\n\n  " + c.Accent("› b") + "\n       " + c.Accent("┘")},
		"refused": {refusedView, c.Strong("Name") + "  a\n" + c.Error("no")},
		"blurred": {blurredView, c.Dim("b") + "  " + c.Dim("x")},
		"bar":     {Bar("a", 1, 2, 40), "a  " + c.Accent(strings.Repeat("■", 10)) + c.Dim(strings.Repeat("□", 10)) + "  " + c.Dim("1 of 2")},
		"loading": {NewLoading("a").View(40), c.Dim("□□□") + "  a"},
	} {
		t.Run(name, func(t *testing.T) { equal(t, pair[0], pair[1]) })
	}
}

func TestMoving(t *testing.T) {
	use(t, false)
	for _, tt := range []struct {
		keys string
		want int
	}{
		{"", 0}, {"down", 1}, {"j j k", 1}, {"up", 9}, {"end down", 0}, {"end home", 0},
		{"pgdown", 4}, {"pgdown pgdown pgdown", 9}, {"end pgup", 5}, {"down pgup", 0}, {"x enter", 0},
	} {
		list := NewList(strings.Split("abcdefghij", "")...)
		list.View(20, 4)
		table := NewTable([]string{"n"}, make([][]string, 10)...)
		table.View(20, 6)
		for _, k := range strings.Fields(tt.keys) {
			list.Update(key(k))
			table.Update(key(k))
		}
		if list.At() != tt.want || table.At() != tt.want {
			t.Errorf("%q goes to %d in a list and %d in a table, want %d", tt.keys, list.At(), table.At(), tt.want)
		}
	}
	list := NewList("a", "b")
	if !list.Update(key("down")) || list.Update(key("x")) || list.Update(tea.WindowSizeMsg{}) {
		t.Error("Update is wrong about which messages it used")
	}
}

func TestShorterList(t *testing.T) {
	use(t, false)
	list := NewList("a", "b", "c")
	list.Select(99)
	list.SetItems("a", "b")
	if list.At() != 1 {
		t.Errorf("at %d", list.At())
	}
	list.SetItems()
	if list.At() != -1 || list.Update(key("down")) {
		t.Error("an empty list has a current item")
	}
	list.SetItems("a")
	if list.At() != 0 {
		t.Errorf("at %d", list.At())
	}
	table := scores()
	table.Select(2)
	table.View(40, 9)
	table.SetRows([]string{"x"})
	equal(t, strings.Split(table.View(40, 9), "\n")[2], "› x")
	if table.At() != 0 {
		t.Errorf("table at %d", table.At())
	}
}

func TestListKeepsTheCurrentItemInView(t *testing.T) {
	use(t, false)
	list := NewList(strings.Split("abcdefghij", "")...)
	list.Select(5)
	equal(t, list.View(9, 3), "  e\n› f\n  g")
	list.Select(9)
	equal(t, list.View(9, 3), "  h\n  i\n› j")
}

func TestTabs(t *testing.T) {
	use(t, false)
	tabs := NewTabs("a", "b", "c")
	for _, step := range []struct {
		key  string
		want int
	}{{"tab", 1}, {"tab", 2}, {"tab", 0}, {"shift+tab", 2}, {"x", 2}} {
		tabs.Update(key(step.key))
		if tabs.At() != step.want {
			t.Errorf("after %s at %d, want %d", step.key, tabs.At(), step.want)
		}
	}
	if none := NewTabs(); none.At() != -1 || none.Update(key("tab")) {
		t.Error("no tabs, but one is current")
	}
}

func TestDialog(t *testing.T) {
	use(t, false)
	for _, tt := range []struct {
		keys     string
		want     int
		answered bool
	}{
		{"enter", 0, true}, {"right enter", 1, true}, {"left enter", 1, true}, {"tab tab enter", 0, true},
		{"right esc", -1, true}, {"right", -1, false}, {"up enter", 1, true}, {"down enter", 1, true}, {"shift+tab enter", 1, true},
	} {
		d := NewDialog("a", "b", "Keep it", "Delete")
		got, answered := -1, false
		for _, k := range strings.Fields(tt.keys) {
			got, answered = d.Update(key(k))
		}
		if got != tt.want || answered != tt.answered {
			t.Errorf("%q answers %d, %v, want %d, %v", tt.keys, got, answered, tt.want, tt.answered)
		}
	}
	if got, answered := NewDialog("a", "b").Update(key("enter")); got != -1 || !answered {
		t.Errorf("without choices: %d, %v", got, answered)
	}
	// In the middle, and with the choices one under another when it is narrow.
	equal(t, NewDialog("a", "", "b").View(18, 9), "\n\n     ┌\n       a\n\n       › b\n            ┘")
	equal(t, NewDialog("a", "", "Keep it", "Delete").View(15, 7), "┌\n  a\n\n  › Keep it\n    Delete\n             ┘")
}

func TestField(t *testing.T) {
	use(t, false)
	f := NewField("Name", "my-service")
	f.Update(key("z"))
	f.Focus()
	view, cursor := f.View(40)
	equal(t, view, "Name  my-service")
	if cursor == nil || cursor.X != 6 {
		t.Errorf("the cursor of an empty field is at %v", cursor)
	}
	for _, k := range []string{"a", "c", "left", "b"} {
		f.Update(key(k))
	}
	view, cursor = f.View(40)
	equal(t, view, "Name  abc")
	if cursor == nil || cursor.X != 8 {
		t.Errorf("the cursor is at %v, want 8", cursor)
	}
	f.Refuse(errors.New("no"))
	view, _ = f.View(40)
	equal(t, view, "Name  abc\nno")
	f.Update(key("d"))
	view, _ = f.View(40)
	equal(t, view, "Name  abdc")
	f.Blur()
	f.Update(key("e"))
	if f.Value() != "abdc" {
		t.Errorf("typed %q without the focus", f.Value())
	}

	hidden := NewHiddenField("Password")
	hidden.Focus()
	hidden.Update(tea.PasteMsg{Content: "secret"})
	view, _ = hidden.View(40)
	equal(t, view, "Password  ••••••")
	hidden.Update(tea.PasteMsg{Content: "a\tb"})
	hidden.Update(tea.PasteMsg{Content: "密\n"})
	view, cursor = hidden.View(40)
	equal(t, view, "Password  •••••••")
	if cursor.X != 17 {
		t.Errorf("the cursor is at %d, want 17", cursor.X)
	}
	if hidden.Update(tea.KeyPressMsg{Code: 'v', Mod: tea.ModCtrl}) != nil {
		t.Error("Ctrl+V reads the clipboard by itself")
	}
	if hidden.Value() != "secret密" {
		t.Errorf("got %q", hidden.Value())
	}
}

func numbered(n int) string {
	var lines []string
	for i := range n {
		lines = append(lines, fmt.Sprint(i+1))
	}
	return strings.Join(lines, "\n")
}

func TestScroll(t *testing.T) {
	use(t, false)
	s := NewScroll(numbered(10))
	for _, step := range []struct{ key, want, position string }{
		{"", "1\n2\n3", "1-3 of 10"}, {"down", "2\n3\n4", "2-4 of 10"}, {"pgdown", "4\n5\n6", "4-6 of 10"},
		{"up", "3\n4\n5", "3-5 of 10"}, {"home", "1\n2\n3", "1-3 of 10"}, {"up", "1\n2\n3", "1-3 of 10"},
		{"end", "8\n9\n10", "8-10 of 10"}, {"down", "8\n9\n10", "8-10 of 10"}, {"pgup", "6\n7\n8", "6-8 of 10"},
	} {
		if step.key != "" {
			s.Update(key(step.key))
		}
		equal(t, s.View(20, 3), step.want)
		equal(t, s.Position(20, 3), step.position)
	}
}

func TestScrollFollowsALog(t *testing.T) {
	use(t, false)
	log := NewScroll("")
	for i := range 6 {
		log.Append(fmt.Sprint(i + 1))
		log.View(20, 3)
	}
	equal(t, log.View(20, 3), "4\n5\n6")
	log.Update(key("up"))
	log.Append("7")
	equal(t, log.View(20, 3), "3\n4\n5")
	log.Update(key("end"))
	log.Append("8\n9")
	equal(t, log.View(20, 3), "7\n8\n9")
	equal(t, log.Position(20, 3), "7-9 of 9")
	equal(t, log.Position(20, 9), "")

	early := NewScroll("")
	early.Append(numbered(6))
	equal(t, early.View(20, 3), "4\n5\n6")

	// Empty lines count, and a line break at the end is not one.
	gaps := NewScroll("")
	for _, text := range []string{"one", "", "two\n", "three\n\n", "four"} {
		gaps.Append(text)
	}
	equal(t, gaps.View(20, 9), "one\n\ntwo\nthree\n\nfour")

	// But End asks for the end, even when there is nowhere to go yet.
	asked := NewScroll("a")
	asked.View(20, 3)
	asked.Update(key("end"))
	asked.SetText(numbered(6))
	equal(t, asked.View(20, 3), "4\n5\n6")

	// A key that moves nothing doesn't make the next text open at its end.
	for _, k := range []string{"down", "pgdown", "home", "up"} {
		for _, first := range []string{"", "a"} {
			next := NewScroll(first)
			next.View(20, 3)
			next.Update(key(k))
			next.SetText(numbered(6))
			equal(t, next.View(20, 3), "1\n2\n3")
		}
	}

	// Another text, after going up in a short one, starts at its start.
	other := NewScroll("a")
	other.View(20, 3)
	other.Update(key("up"))
	other.SetText(numbered(6))
	equal(t, other.View(20, 3), "1\n2\n3")

	// From the start, a long text doesn't jump to its end.
	long := NewScroll(numbered(5))
	long.Append("6")
	equal(t, long.View(20, 3), "1\n2\n3")
	long.Append("7")
	equal(t, long.View(20, 3), "1\n2\n3")

	// The end stays the end, also while everything still fits.
	short := NewScroll(numbered(2))
	short.View(20, 3)
	short.End()
	short.View(20, 3)
	short.Update(key("down"))
	short.SetText(numbered(8))
	equal(t, short.View(20, 3), "6\n7\n8")
}

func TestScrollWraps(t *testing.T) {
	use(t, true)
	c := theme()
	s := NewScroll("\x1b[31mone two three")
	red := func(s string) string { return "\x1b[31m" + s + "\x1b[m" }
	equal(t, s.View(8, 1), red("one two"))
	s.Update(key("down"))
	equal(t, s.View(8, 1), red("three"))
	// Nothing red reaches the keys.
	frame := Frame{Keys: "q"}.View(8, 5, NewScroll("\x1b[31mone two three").View(8, 1))
	if !strings.HasSuffix(frame, "\n\n"+c.Dim("q")) {
		t.Errorf("the frame ends in %q", frame)
	}

	use(t, false)
	equal(t, NewScroll("abcdefghij").View(4, 9), "abcd\nefgh\nij")
	resized := NewScroll(strings.Repeat("aaaa bbbb\n", 20) + "here\n" + strings.Repeat("cccc dddd\n", 20))
	resized.View(9, 5)
	for range 20 {
		resized.Update(key("down"))
	}
	equal(t, resized.View(9, 1), "here")
	equal(t, resized.View(4, 1), "here")
	equal(t, resized.View(9, 1), "here")
}

func TestResizeInsideALongLine(t *testing.T) {
	use(t, false)
	s := NewScroll("first\n" + strings.Repeat("word ", 400))
	s.View(40, 5)
	for range 26 {
		s.Update(key("down"))
	}
	s.View(20, 5)
	if s.top != 51 {
		t.Errorf("half the width goes from line 26 to %d, want 51", s.top)
	}
	s.View(40, 5)
	if s.top != 26 {
		t.Errorf("and back to %d, want 26", s.top)
	}
}

func TestShortScroll(t *testing.T) {
	use(t, false)
	short := NewScroll("one two three")
	equal(t, short.View(20, 3), "one two three")
	equal(t, short.Position(20, 3), "")
	equal(t, short.View(8, 3), "one two\nthree")
	equal(t, NewScroll("").View(8, 3), "")
}

func TestLoading(t *testing.T) {
	use(t, false)
	a, b := NewLoading("a"), NewLoading("b")
	b.Init()
	a.Init()
	first := loadingMsg{a.run}
	if a.Update(first) == nil {
		t.Error("the animation stops after one frame")
	}
	if b.Update(first) != nil || a.Update(key("x")) != nil {
		t.Error("took a message that isn't its own")
	}
	equal(t, a.View(40), "■□□  a")
	equal(t, b.View(40), "□□□  b")
	// Started again, it begins anew and ignores what is left of the first run.
	a.Init()
	if a.Update(first) != nil {
		t.Error("two animations run at once")
	}
	equal(t, a.View(40), "□□□  a")
	last := loadingMsg{a.run}
	a.Stop()
	if a.Update(last) != nil {
		t.Error("still running after Stop")
	}
}

func TestLoadingRuns(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		l := NewLoading("a")
		start := time.Now()
		if l.Update(l.Init()()) == nil {
			t.Error("its own message isn't the next frame")
		}
		if took := time.Since(start); took != 300*time.Millisecond {
			t.Errorf("the first frame came after %v", took)
		}
	})
}

func TestDialogInALittleRoom(t *testing.T) {
	use(t, false)
	d := NewDialog("Title", numbered(20), "Keep it", "Delete")
	for rows, want := range map[int]string{
		1: "  › Keep it    Delete",
		2: "  Title\n  › Keep it    Delete",
		4: "  Title\n  1…\n\n  › Keep it    Delete",
		5: "  Title\n  1\n  2…\n\n  › Keep it    Delete",
		6: "┌\n  Title\n  1…\n\n  › Keep it    Delete\n                       ┘",
		7: "┌\n  Title\n  1\n  2…\n\n  › Keep it    Delete\n                       ┘",
	} {
		equal(t, d.View(25, rows), want)
	}
	d.Update(key("right"))
	equal(t, d.View(14, 1), "  › Delete")
	for columns := range 8 {
		fits(t, "dialog", d.View(columns, 9), columns, -1)
	}
	equal(t, NewDialog("a", "abcdefgh ijkl", "b").View(12, 4), "  a\n  abcdefg…\n\n  › b")
	equal(t, NewDialog("a", "/a/very/long/path", "b").View(12, 8), "┌\n  a\n  /a/very/\n  long/pat\n  h\n\n  › b\n           ┘")
}

func TestTabsInALittleRoom(t *testing.T) {
	use(t, false)
	tabs := NewTabs("one", "two", "three", "four", "five")
	equal(t, tabs.View(16), "one  two  three…\n━━━─────────────")
	tabs.Select(9)
	equal(t, tabs.View(16), "…  four  five\n─────────━━━━───")
	tabs.Select(2)
	equal(t, tabs.View(8), "…  three\n───━━━━━")
	equal(t, tabs.View(5), "three\n━━━━━")
	tabs.Select(-1)
	if tabs.At() != 0 {
		t.Errorf("at %d", tabs.At())
	}
}

func TestFrameInALittleRoom(t *testing.T) {
	use(t, false)
	f := Frame{Title: "Projects", Status: "1-20 of 240", Keys: "q quit"}
	for columns, want := range map[int]string{21: "Projects  1-20 of 240", 20: "Projects", 8: "Projects", 5: "Proj…"} {
		equal(t, strings.Split(f.View(columns, 5, ""), "\n")[0], want)
	}
	equal(t, f.View(8, 1, "x"), "q quit")
	equal(t, f.View(8, 2, "x"), "Projects\nq quit")
	equal(t, f.View(8, 3, "x"), "Projects\n────────\nq quit")
	equal(t, Frame{Keys: "a\n\x1b[2Jb"}.View(4, 4, ""), "\n────\n\na b")
}

func TestFewRows(t *testing.T) {
	use(t, false)
	table := scores()
	table.Select(1)
	equal(t, table.View(40, 2), "  hybrid    0.812   0.774\n› dense     0.781   0.741")
	equal(t, table.View(40, 0), "")
	equal(t, NewList("a").View(40, 0), "")
}

func TestBarAtOddCounts(t *testing.T) {
	use(t, false)
	equal(t, Bar("a", -1, 2, 40), "a  "+strings.Repeat("□", 20)+"  0 of 2")
	equal(t, Bar("a", 3, 2, 40), "a  "+strings.Repeat("■", 20)+"  3 of 2")
	equal(t, Bar("abc", 1, 2, 12), "abc  1 of 2")
	equal(t, Bar("abc", 1, 2, 4), "1 o…")
}

func TestAFieldWithoutTheFocusStaysAsItIs(t *testing.T) {
	use(t, false)
	f := NewField("Name", "")
	f.Refuse(errors.New("no"))
	f.Update(key("a"))
	f.Update(tea.PasteMsg{Content: "b"})
	view, _ := f.View(40)
	equal(t, view, "Name\nno")
}

func TestSetValueMovesTheCursor(t *testing.T) {
	use(t, false)
	f := field("abc")
	f.SetValue("much-longer")
	f.Update(key("X"))
	equal(t, f.Value(), "much-longerX")
	f.Refuse(errors.New("no"))
	f.Update(tea.PasteMsg{Content: "\u202ea\nb"})
	view, _ := f.View(40)
	equal(t, view, "Name  much-longerXa b")
}

// quitter shows one list and quits on q.
type quitter struct{ *List }

func (quitter) Init() tea.Cmd { return nil }
func (q quitter) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if k, ok := msg.(tea.KeyPressMsg); ok && k.String() == "q" {
		return q, tea.Quit
	}
	return q, nil
}
func (q quitter) View() tea.View { return Screen(q.List.View(20, 5) + "\n\x1b[31mits own red") }

func TestWholeProgram(t *testing.T) {
	before := lein.Default()
	defer lein.SetDefault(before)
	const accent = "\x1b[38;2;5;120;206m"
	for _, tt := range []struct {
		env    string
		accent bool
	}{{"NO_COLOR=", true}, {"NO_COLOR=yes", false}} {
		var out, rest bytes.Buffer
		lein.SetDefault(lein.New(lein.WithOutputs(&out, &rest), lein.WithEnv([]string{"TERM=xterm-256color", "COLORTERM=truecolor", "CLICOLOR_FORCE=1", tt.env})))
		options := append(Options(), tea.WithInput(strings.NewReader("q")), tea.WithWindowSize(40, 10))
		if _, err := tea.NewProgram(quitter{NewList("a", "b")}, options...).Run(); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(out.String(), "\x1b[?1049h") || !strings.Contains(out.String(), "\x1b[?1049l") {
			t.Errorf("%s: the app didn't take over the screen and give it back: %q", tt.env, out.String())
		}
		if strings.Contains(out.String(), accent) != tt.accent {
			t.Errorf("%s: accent shown: %v", tt.env, !tt.accent)
		}
		if strings.Contains(out.String(), "\x1b[31m") != tt.accent {
			t.Errorf("%s: a colour of the app's own shown: %v", tt.env, !tt.accent)
		}
		if rest.Len() > 0 {
			t.Errorf("%s: %q went to stderr", tt.env, rest.String())
		}
	}
}

func TestEverySmallSize(t *testing.T) {
	use(t, true)
	long := strings.Repeat("long 世界 "+strings.Repeat("世", 30), 4)
	list, table := NewList(long, long, "c", "d", "e"), NewTable([]string{long, "n"}, []string{long, "1"}, []string{"b", "2"}, []string{"c", "3"})
	tabs, scroll, loading := NewTabs(long, "b"), NewScroll(long+"\n"+long), NewLoading(long)
	dialog, typed := NewDialog(long, long, long, "b"), field(long)
	typed.Refuse(errors.New(long))
	frame := Frame{Title: long, Status: "status", Keys: Keys("a", long)}
	for columns := range 45 {
		for rows := range 12 {
			line, _ := typed.View(columns)
			for name, view := range map[string]string{
				"list": list.View(columns, rows), "table": table.View(columns, rows), "tabs": tabs.View(columns),
				"bar": Bar(long, 3, 10, columns), "scroll": scroll.View(columns, rows), "loading": loading.View(columns), "dialog": dialog.View(columns, rows), "field": line,
			} {
				// Narrower than this, a mark or a corner has to stick out.
				if columns >= 8 {
					fits(t, name, view, columns, -1)
				}
				fits(t, "frame with "+name, frame.View(columns, rows, view), columns, rows)
			}
		}
	}
}

func fits(t *testing.T, name, view string, columns, rows int) {
	t.Helper()
	lines := strings.Split(view, "\n")
	if rows > 0 && columns > 0 && len(lines) != rows {
		t.Fatalf("%s has %d rows at %d by %d", name, len(lines), columns, rows)
	}
	for _, line := range lines {
		if look.Width(line) > columns {
			t.Fatalf("%s is %d wide at %d by %d: %q", name, look.Width(line), columns, rows, line)
		}
	}
}

func TestHostileText(t *testing.T) {
	use(t, true)
	const bad = "a\x1b[2J\x1b]0;x\x07\r\u202eb"
	f := NewField(bad, bad)
	f.SetValue(bad)
	f.Refuse(errors.New(bad))
	line, _ := f.View(60)
	for name, view := range map[string]string{
		"frame": Frame{Title: bad, Status: bad, Keys: Keys(bad, bad)}.View(60, 5, ""),
		"list":  NewList(bad).View(60, 5), "table": NewTable([]string{bad}, []string{bad}).View(60, 5),
		"tabs": NewTabs(bad).View(60), "dialog": NewDialog(bad, bad, bad).View(60, 9), "field": line,
		"scroll": NewScroll(bad).View(60, 5), "loading": NewLoading(bad).View(60), "bar": Bar(bad, 1, 2, 60),
	} {
		for _, part := range []string{"\x1b[2J", "\x1b]", "\a", "\r", "\u202e"} {
			if strings.Contains(view, part) {
				t.Errorf("%s let %q through", name, part)
			}
		}
		if !strings.Contains(view, "ab") {
			t.Errorf("%s lost the text: %q", name, view)
		}
	}
}
