package look

import (
	"bytes"
	"fmt"
	"math"
	"testing"

	"github.com/charmbracelet/colorprofile"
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
		{"both", []string{"TERM=xterm-256color", "CLICOLOR_FORCE=1", "NO_COLOR=yes"}, colorprofile.NoTTY},
		{"empty NO_COLOR", []string{"TERM=xterm-256color", "CLICOLOR_FORCE=1", "NO_COLOR="}, colorprofile.ANSI256},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, terminal := Detect(&bytes.Buffer{}, tt.env)
			if got != tt.want || terminal {
				t.Errorf("got %v, terminal %v, want %v and no terminal", got, terminal, tt.want)
			}
		})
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
	f.Fuzz(func(t *testing.T, s string) {
		for _, r := range Plain(s) {
			if r != '\n' && unsafe(r) {
				t.Fatalf("%q kept %q", s, r)
			}
		}
	})
}
