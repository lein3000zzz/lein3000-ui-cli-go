package look

import (
	"bytes"
	"fmt"
	"math"
	"runtime"
	"strings"
	"testing"

	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"
)

func TestColours(t *testing.T) {
	if got := hex(Accent(AccentHue).RGBA()); got != "#0578ce" {
		t.Errorf("accent is %s", got)
	}
	if got := hex(Error().RGBA()); got != "#da373a" {
		t.Errorf("error is %s", got)
	}
}

func hex(r, g, b, _ uint32) string { return fmt.Sprintf("#%02x%02x%02x", r>>8, g>>8, b>>8) }

func TestEveryHueReadsOnBlackAndWhite(t *testing.T) {
	for hue := range 360 {
		c := Accent(float64(hue))
		l := 0.2126*channel(c.R) + 0.7152*channel(c.G) + 0.0722*channel(c.B)
		if white, black := 1.05/(l+0.05), (l+0.05)/0.05; white < 4.5 || black < 4.5 {
			t.Errorf("hue %d: contrast %.2f on white, %.2f on black", hue, white, black)
		}
	}
}

func channel(v uint8) float64 {
	c := float64(v) / 255
	if c <= 0.04045 {
		return c / 12.92
	}
	return math.Pow((c+0.055)/1.055, 2.4)
}

func TestThemeByProfile(t *testing.T) {
	for _, tt := range []struct {
		profile               colorprofile.Profile
		strong, accent, error string
	}{
		{colorprofile.TrueColor, "\x1b[1mx\x1b[m", "\x1b[38;2;5;120;206mx\x1b[m", "\x1b[38;2;218;55;58mx\x1b[m"},
		{colorprofile.ANSI256, "\x1b[1mx\x1b[m", "\x1b[38;5;32mx\x1b[m", "\x1b[38;5;167mx\x1b[m"},
		{colorprofile.ANSI, "\x1b[1mx\x1b[m", "\x1b[94mx\x1b[m", "\x1b[91mx\x1b[m"},
		{colorprofile.NoTTY, "x", "x", "x"},
	} {
		t.Run(tt.profile.String(), func(t *testing.T) {
			theme := NewTheme(tt.profile, AccentHue)
			for name, pair := range map[string][2]string{
				"strong": {theme.Strong("x"), tt.strong},
				"accent": {theme.Accent("x"), tt.accent},
				"error":  {theme.Error("x"), tt.error},
			} {
				if pair[0] != pair[1] {
					t.Errorf("%s is %q, want %q", name, pair[0], pair[1])
				}
			}
		})
	}
}

func TestDetectPlainOutput(t *testing.T) {
	for _, tt := range []struct {
		name string
		env  []string
		want colorprofile.Profile
	}{
		{"nothing set", []string{"TERM=xterm-256color"}, colorprofile.NoTTY},
		{"forced", []string{"TERM=xterm-256color", "CLICOLOR_FORCE=1"}, colorprofile.ANSI256},
		{"forced on a dumb terminal", []string{"TERM=dumb", "CLICOLOR_FORCE=1"}, colorprofile.ANSI},
		{"forced by the detection's own switch", []string{"TERM=xterm-256color", "TTY_FORCE=1"}, colorprofile.NoTTY},
		{"both", []string{"TERM=xterm-256color", "CLICOLOR_FORCE=1", "NO_COLOR=yes"}, colorprofile.NoTTY},
		{"empty NO_COLOR", []string{"TERM=xterm-256color", "CLICOLOR_FORCE=1", "NO_COLOR="}, colorprofile.ANSI256},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, terminal := Detect(&bytes.Buffer{}, tt.env)
			if runtime.GOOS == "windows" && tt.want >= colorprofile.ANSI && got > tt.want {
				got = tt.want // Windows itself says how many colours it has, whatever TERM is.
			}
			if got != tt.want || terminal {
				t.Errorf("got %v, terminal %v, want %v and no terminal", got, terminal, tt.want)
			}
		})
	}
}

func TestNestedStyles(t *testing.T) {
	theme := NewTheme(colorprofile.ANSI256, AccentHue)
	if got, want := theme.Dim("a "+theme.Strong("b")+" c"), "\x1b[2ma \x1b[m\x1b[1;2mb\x1b[m\x1b[2m c\x1b[m"; got != want {
		t.Errorf("bold inside faint: %q, want %q", got, want)
	}
	theme = NewTheme(colorprofile.ASCII, AccentHue)
	if got, want := theme.Strong(theme.Accent("a")+"b"), "\x1b[1mab\x1b[m"; got != want {
		t.Errorf("no colour inside bold: %q, want %q", got, want)
	}
	if got := theme.Fit("\x1b[31ma\x1b[mb"); got != "ab" {
		t.Errorf("a colour that can't show left %q", got)
	}
	if got, want := theme.Fit("\x1b[1ma\x1b[31mb\x1b[mc"), "\x1b[1mab\x1b[mc"; got != want {
		t.Errorf("a colour within bold: %q, want %q", got, want)
	}
}

func TestStylesNeverLeak(t *testing.T) {
	theme := NewTheme(colorprofile.TrueColor, AccentHue)
	for _, tt := range []struct{ name, got, want string }{
		{"ends in the style around it", theme.Dim("\x1b[31mfoo\x1b[2m"), "\x1b[2;31mfoo\x1b[m"},
		{"an empty style", theme.Strong("\x1b[31m\x1b[1m\x1b[0m rest"), "\x1b[1m rest\x1b[m"},
		{"bold ends by itself", theme.Dim("run \x1b[1mmake\x1b[22m now"), "\x1b[2mrun \x1b[m\x1b[1;2mmake\x1b[m\x1b[2m now\x1b[m"},
		{"a colour ends by itself", theme.Error("\x1b[33ma\x1b[39mb"), "\x1b[33ma\x1b[m\x1b[38;2;218;55;58mb\x1b[m"},
		{"over two lines", theme.Dim("\x1b[31ma\nb\x1b[mc"), "\x1b[2;31ma\x1b[m\n\x1b[2;31mb\x1b[m\x1b[2mc\x1b[m"},
	} {
		if tt.got != tt.want {
			t.Errorf("%s: %q, want %q", tt.name, tt.got, tt.want)
		}
	}
}

func TestRows(t *testing.T) {
	for _, tt := range []struct {
		line          string
		columns, want int
	}{
		{"", 10, 1}, {"0123456789", 10, 1}, {"01234567890", 10, 2}, {strings.Repeat("世", 35), 15, 5}, {strings.Repeat("世", 36), 15, 6},
	} {
		if got := Rows(tt.line, tt.columns); got != tt.want {
			t.Errorf("%q takes %d rows of %d columns, want %d", tt.line, got, tt.columns, tt.want)
		}
	}
}

func TestTrimEnds(t *testing.T) {
	for in, want := range map[string]string{
		"a  \nb":            "a\nb",
		"\x1b[2ma \x1b[m ":  "\x1b[2ma\x1b[m",
		" a":                " a",
		"   ":               "",
		"a  \x1b[2m \x1b[m": "a",
		"\x1b[2ma\x1b[m\n":  "\x1b[2ma\x1b[m\n",
	} {
		if got := TrimEnds(in); got != want {
			t.Errorf("%q became %q, want %q", in, got, want)
		}
	}
}

func TestWrap(t *testing.T) {
	for _, tt := range []struct{ in, want string }{
		{"short", "short"},
		{"one two three", "one two\nthree"},
		{"key sk-live-7f3a91c2-aaaa ok", "key\nsk-live-7f3a91c2-aaaa\nok"},
		{"  indented words", "  indented\nwords"},
		{"世界 世界 世界", "世界 世界\n世界"},
	} {
		if got := Wrap(tt.in, 10); got != tt.want {
			t.Errorf("%q became %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestClean(t *testing.T) {
	for _, tt := range []struct{ name, in, line, block, plain string }{
		{"ordinary", "héllo 世界 👩‍💻", "héllo 世界 👩‍💻", "héllo 世界 👩‍💻", "héllo 世界 👩‍💻"},
		{"clears the screen", "a\x1b[2J\x1b[Hb", "ab", "ab", "ab"},
		{"sets the title", "a\x1b]0;owned\x07b", "ab", "ab", "ab"},
		{"colour", "\x1b[31mred", "\x1b[31mred\x1b[m", "\x1b[31mred\x1b[m", "red"},
		{"colour and a move", "\x1b[31mred\x1b[5A", "\x1b[31mred\x1b[m", "\x1b[31mred\x1b[m", "red"},
		{"line break", "a\nb\n", "a b", "a\nb\n", "a\nb\n"},
		{"windows line break", "a\r\nb", "a b", "a\nb", "a\nb"},
		{"goes back", "safe\rEVIL\b", "safeEVIL", "safeEVIL", "safeEVIL"},
		{"tab", "a\tb", "a    b", "a    b", "a    b"},
		{"reversed text", "a\u202egpj.exe", "agpj.exe", "agpj.exe", "agpj.exe"},
		{"eight-bit control", "a\u009b2Jb", "a2Jb", "a2Jb", "a2Jb"},
		{"unfinished sequence", "a\x1b[", "a", "a", "a"},
		{"bytes that aren't UTF-8", "caf\xe9\x9b", "caf\ufffd\ufffd", "caf\ufffd\ufffd", "caf\ufffd\ufffd"},
		{"broken colour", "a\x1b[38mb\x1b[38;5mc\x1b[38;2;1;2md\x1b[38;5;999me", "abcde", "abcde", "abcde"},
		{"hidden, blinking, reversed", "\x1b[8ma\x1b[5mb\x1b[7mc", "abc", "abc", "abc"},
		{"background", "\x1b[41;1ma\x1b[48;5;1;2mb", "\x1b[1ma\x1b[m\x1b[1;2mb\x1b[m", "\x1b[1ma\x1b[m\x1b[1;2mb\x1b[m", "ab"},
		{"a reset for nothing", "a\x1b[0mb", "ab", "ab", "ab"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := Line(tt.in); got != tt.line {
				t.Errorf("Line: %q, want %q", got, tt.line)
			}
			if got := Block(tt.in); got != tt.block {
				t.Errorf("Block: %q, want %q", got, tt.block)
			}
			if got := Plain(tt.in); got != tt.plain {
				t.Errorf("Plain: %q, want %q", got, tt.plain)
			}
		})
	}
}

func FuzzClean(f *testing.F) {
	f.Add("a\x1b[2Jb\u009b\x9b\x1b]0;x")
	f.Add("a\x1b[38mb\x1b[1;38;5;300mc\x1b[48;2;1mb")
	f.Fuzz(func(t *testing.T, s string) {
		for _, r := range Plain(s) {
			if r != '\n' && unsafe(r) {
				t.Fatalf("%q kept %q", s, r)
			}
		}
		safe := Block(s)
		for _, profile := range []colorprofile.Profile{
			colorprofile.NoTTY, colorprofile.ASCII, colorprofile.ANSI, colorprofile.ANSI256, colorprofile.TrueColor,
		} {
			theme := NewTheme(profile, AccentHue)
			theme.Fit(s) // Must not panic, even on what was never cleaned.
			for _, got := range []string{theme.Fit(safe), theme.Dim(safe), Wrap(safe, 10)} {
				if left := styleCode.ReplaceAllString(got, ""); strings.Contains(left, "\x1b") {
					t.Fatalf("%v: %q kept a code in %q", profile, s, got)
				}
			}
			for _, got := range []string{theme.Fit(s), theme.Fit(safe), theme.Dim(s), theme.ErrorStrong(safe)} {
				for line := range strings.SplitSeq(got, "\n") {
					codes := styleCode.FindAllString(line, -1)
					if len(codes) > 0 && codes[len(codes)-1] != reset {
						t.Fatalf("%v: a style is still on after %q", profile, line)
					}
				}
			}
			if left := ansi.Strip(theme.Fit(safe)); left != Plain(s) {
				t.Fatalf("%v: %q lost text: %q", profile, s, left)
			}
		}
	})
}
