package look

import (
	"fmt"
	"image/color"
	"regexp"
	"strconv"
	"strings"

	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"
)

const reset = ansi.ResetStyle

// Theme styles text for one output.
type Theme struct {
	Profile colorprofile.Profile

	accent, failure string // Colour codes, as in style.
}

// NewTheme returns the styles for an output that supports profile.
func NewTheme(profile colorprofile.Profile, hue float64) Theme {
	accent, failure := color.Color(Accent(hue)), color.Color(Error())
	if profile == colorprofile.ANSI {
		failure = ansi.BrightRed
		if hue == AccentHue {
			accent = ansi.BrightBlue
		}
	}
	return Theme{Profile: profile, accent: foreground(accent, profile), failure: foreground(failure, profile)}
}

// Strong makes text bold.
func (t Theme) Strong(s string) string { return paint(s, style{bold: true}, t.Profile) }

// Dim makes text faint.
func (t Theme) Dim(s string) string { return paint(s, style{faint: true}, t.Profile) }

// Accent puts text in the accent.
func (t Theme) Accent(s string) string { return paint(s, style{color: t.accent}, t.Profile) }

// Error puts text in the colour of errors.
func (t Theme) Error(s string) string { return paint(s, style{color: t.failure}, t.Profile) }

// ErrorStrong is Error in bold.
func (t Theme) ErrorStrong(s string) string {
	return paint(s, style{bold: true, color: t.failure}, t.Profile)
}

// Fit reduces the styling in s to what the output can show.
func (t Theme) Fit(s string) string { return paint(s, style{}, t.Profile) }

// style is everything text here can look like.
type style struct {
	bold, faint bool
	color       string // The numbers of the code that sets it, or empty.
}

// start returns the code that turns the style on.
func (s style) start() string {
	var codes []string
	if s.bold {
		codes = append(codes, "1")
	}
	if s.faint {
		codes = append(codes, "2")
	}
	if s.color != "" {
		codes = append(codes, s.color)
	}
	return "\x1b[" + strings.Join(codes, ";") + "m"
}

var styleCode = regexp.MustCompile(`\x1b\[([0-9;:]*)m`)

// paint puts a style around text that may have styles of its own, which add to
// it. Every line starts and ends without any style, so nothing can leak.
func paint(s string, around style, profile colorprofile.Profile) string {
	if around == (style{}) && !strings.Contains(s, "\x1b") {
		return s
	}
	if profile <= colorprofile.NoTTY {
		return styleCode.ReplaceAllString(s, "")
	}
	var b strings.Builder
	var own, on style
	change := func(to style) {
		if on == to {
			return
		}
		if on != (style{}) {
			b.WriteString(reset)
		}
		if to != (style{}) {
			b.WriteString(to.start())
		}
		on = to
	}
	write := func(text string) {
		for i, line := range strings.Split(text, "\n") {
			if i > 0 {
				change(style{})
				b.WriteByte('\n')
			}
			if line == "" {
				continue
			}
			want := style{bold: around.bold || own.bold, faint: around.faint || own.faint, color: own.color}
			if want.color == "" {
				want.color = around.color
			}
			change(want)
			b.WriteString(line)
		}
	}
	for s != "" {
		at := styleCode.FindStringIndex(s)
		if at == nil {
			break
		}
		write(s[:at[0]])
		own = own.apply(s[at[0]+2:at[1]-1], profile)
		s = s[at[1]:]
	}
	write(s)
	change(style{})
	return b.String()
}

// apply reads the numbers of one style code. It knows bold, faint and the colour
// of the text, and skips the rest. A broken code counts up to where it breaks.
func (s style) apply(code string, profile colorprofile.Profile) style {
	var numbers []int
	for part := range strings.SplitSeq(code, ";") {
		n := 0
		if part != "" {
			var err error
			if n, err = strconv.Atoi(part); err != nil {
				break
			}
		}
		numbers = append(numbers, n)
	}
	for i := 0; i < len(numbers); i++ {
		switch n := numbers[i]; {
		case n == 0:
			s = style{}
		case n == 1:
			s.bold = true
		case n == 2:
			s.faint = true
		case n == 22:
			s.bold, s.faint = false, false
		case n == 39:
			s.color = ""
		case n >= 30 && n <= 37:
			s.color = foreground(ansi.BasicColor(n-30), profile)
		case n >= 90 && n <= 97:
			s.color = foreground(ansi.BasicColor(n-90+8), profile)
		case n == 38, n == 48, n == 58: // Text, background and underline.
			c, used := extended(numbers[i+1:])
			if c == nil {
				return s
			}
			if n == 38 {
				s.color = foreground(c, profile)
			}
			i += used
		}
	}
	return s
}

// extended reads the numbers of a colour after 38: 5;N or 2;R;G;B.
func extended(n []int) (c color.Color, used int) {
	size := 0
	switch {
	case len(n) >= 2 && n[0] == 5:
		size = 2
	case len(n) >= 4 && n[0] == 2:
		size = 4
	default:
		return nil, 0
	}
	for _, v := range n[1:size] {
		if v > 255 {
			return nil, 0
		}
	}
	if size == 2 {
		return ansi.IndexedColor(n[1]), size
	}
	return color.RGBA{R: uint8(n[1]), G: uint8(n[2]), B: uint8(n[3]), A: 255}, size
}

// foreground returns the numbers of the code for a text colour, as near as
// profile gets, or nothing if it has no colours.
func foreground(c color.Color, profile colorprofile.Profile) string {
	switch c := profile.Convert(c).(type) {
	case nil:
		return ""
	case ansi.BasicColor:
		if c < 8 {
			return strconv.Itoa(30 + int(c))
		}
		return strconv.Itoa(90 + int(c) - 8)
	case ansi.IndexedColor:
		return "38;5;" + strconv.Itoa(int(c))
	default:
		r, g, b, _ := c.RGBA()
		return fmt.Sprintf("38;2;%d;%d;%d", r>>8, g>>8, b>>8)
	}
}
