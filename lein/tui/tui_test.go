package tui

import (
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"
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
	blurred.Blur()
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
		"dialog":  {NewDialog("a", "", "b").View(8, 1), c.Accent("┌") + "\n  " + c.Strong("a") + "\n\n  " + c.Accent("› b") + "\n       " + c.Accent("┘")},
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
	table.SetRows([]string{"x"})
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
		{"right esc", -1, true}, {"right", -1, false},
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
	hidden.Update(tea.PasteMsg{Content: "secret"})
	view, _ = hidden.View(40)
	equal(t, view, "Password  ••••••")
	if hidden.Value() != "secret" {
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
		equal(t, s.Position(), step.position)
	}
}

func TestScrollFollowsALog(t *testing.T) {
	use(t, false)
	s := NewScroll(numbered(5))
	s.View(20, 3)
	s.SetText(numbered(6))
	equal(t, s.View(20, 3), "1\n2\n3")
	s.End()
	equal(t, s.View(20, 3), "4\n5\n6")
	s.SetText(numbered(8))
	equal(t, s.View(20, 3), "6\n7\n8")
	s.Update(key("up"))
	s.SetText(numbered(9))
	equal(t, s.View(20, 3), "5\n6\n7")

	short := NewScroll("one two three")
	equal(t, short.View(20, 3), "one two three")
	equal(t, short.Position(), "")
	equal(t, short.View(8, 3), "one two\nthree")
	equal(t, NewScroll("").View(8, 3), "")
}

func TestLoading(t *testing.T) {
	use(t, false)
	a, b := NewLoading("a"), NewLoading("b")
	first := loadingMsg{a.id, 1}
	if a.Update(first) == nil {
		t.Error("the animation stops after one frame")
	}
	equal(t, a.View(40), "■□□  a")
	// An old frame, or one of another line, changes nothing.
	if a.Update(first) != nil || b.Update(loadingMsg{a.id, 1}) != nil || a.Update(key("x")) != nil {
		t.Error("took a message that isn't its next frame")
	}
	equal(t, a.View(40), "■□□  a")
	equal(t, b.View(40), "□□□  b")
}

func TestLoadingRuns(t *testing.T) {
	l := NewLoading("a")
	start := time.Now()
	if msg := l.Init()(); l.Update(msg) == nil {
		t.Errorf("its own message %v isn't the next frame", msg)
	}
	if time.Since(start) < 250*time.Millisecond {
		t.Error("the first frame came too early")
	}
}

func TestEverySmallSize(t *testing.T) {
	use(t, true)
	long := strings.Repeat("long 世界 ", 12)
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
				"scroll": scroll.View(columns, rows), "loading": loading.View(columns), "dialog": dialog.View(columns, rows), "field": line,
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
