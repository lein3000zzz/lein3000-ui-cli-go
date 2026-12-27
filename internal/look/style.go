package look

import (
	"fmt"
	"image/color"
	"regexp"
	"strconv"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"
)

const reset = ansi.ResetStyle

// Theme styles text for one output.
type Theme struct {
	Profile colorprofile.Profile

	// The codes that start each style, already reduced to the profile.
	strong, dim, accent, failure, failureStrong string
}

// NewTheme returns the styles for an output that supports profile.
func NewTheme(profile colorprofile.Profile, hue float64) Theme {
	accent, failure := color.Color(Accent(hue)), color.Color(Error())
	if profile == colorprofile.ANSI {
		failure = lipgloss.BrightRed
		if hue == AccentHue {
			accent = lipgloss.BrightBlue
		}
	}
	start := func(style lipgloss.Style) string {
		codes, _, _ := strings.Cut(style.Render("x"), "x")
		return fit(codes, profile)
	}
	plain := lipgloss.NewStyle()
	return Theme{
		Profile:       profile,
		strong:        start(plain.Bold(true)),
		dim:           start(plain.Faint(true)),
		accent:        start(plain.Foreground(accent)),
		failure:       start(plain.Foreground(failure)),
		failureStrong: start(plain.Foreground(failure).Bold(true)),
	}
}

// Strong makes text bold.
func (t Theme) Strong(s string) string { return t.render(t.strong, s) }

// Dim makes text faint.
func (t Theme) Dim(s string) string { return t.render(t.dim, s) }

// Accent puts text in the accent.
func (t Theme) Accent(s string) string { return t.render(t.accent, s) }

// Error puts text in the colour of errors.
func (t Theme) Error(s string) string { return t.render(t.failure, s) }

// ErrorStrong is Error in bold.
func (t Theme) ErrorStrong(s string) string { return t.render(t.failureStrong, s) }

func (t Theme) render(start, s string) string {
	s = t.Fit(s)
	if start == "" || s == "" {
		return s
	}
	lines := strings.Split(s, "\n")
	for i, line := range lines {
		if line == "" {
			continue
		}
		// A style inside this one ends with a reset, which ends this one too.
		line = start + strings.ReplaceAll(line, reset, reset+start) + reset
		lines[i] = strings.ReplaceAll(line, start+reset, "")
	}
	return strings.Join(lines, "\n")
}

// Fit reduces the styling in s to what the output can show.
func (t Theme) Fit(s string) string { return fit(s, t.Profile) }

var styleCode = regexp.MustCompile(`\x1b\[([0-9;:]*)m`)

func fit(s string, profile colorprofile.Profile) string {
	if !strings.Contains(s, "\x1b") {
		return s
	}
	styled := false
	return styleCode.ReplaceAllStringFunc(s, func(seq string) string {
		ends, starts := reduce(seq, profile)
		out := ""
		// With its colour gone, a style may leave a reset that ends nothing, or
		// worse, the style around it.
		if ends && styled {
			out, styled = reset, false
		}
		if starts != "" {
			out, styled = out+"\x1b["+starts+"m", true
		}
		return out
	})
}

// reduce reads one style code and keeps bold, faint and the colour of the text,
// as far as profile can show them. It reports whether the code resets first,
// and what it sets then. A broken code sets nothing from where it breaks.
func reduce(seq string, profile colorprofile.Profile) (ends bool, starts string) {
	if profile <= colorprofile.NoTTY {
		return false, ""
	}
	var numbers []int
	for part := range strings.SplitSeq(seq[2:len(seq)-1], ";") {
		n := 0
		if part != "" {
			var err error
			if n, err = strconv.Atoi(part); err != nil {
				break
			}
		}
		numbers = append(numbers, n)
	}
	var keep []string
	add := func(c color.Color) {
		if code := foreground(c, profile); code != "" {
			keep = append(keep, code)
		}
	}
	for i := 0; i < len(numbers); i++ {
		switch n := numbers[i]; {
		case n == 0:
			ends, keep = true, nil
		case n == 1, n == 2, n == 22:
			keep = append(keep, strconv.Itoa(n))
		case n == 39:
			if profile >= colorprofile.ANSI {
				keep = append(keep, "39")
			}
		case n >= 30 && n <= 37:
			add(ansi.BasicColor(n - 30))
		case n >= 90 && n <= 97:
			add(ansi.BasicColor(n - 90 + 8))
		case n == 38, n == 48, n == 58: // Text, background and underline.
			c, used := extended(numbers[i+1:])
			if c == nil {
				return ends, strings.Join(keep, ";")
			}
			if n == 38 {
				add(c)
			}
			i += used
		}
	}
	return ends, strings.Join(keep, ";")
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
