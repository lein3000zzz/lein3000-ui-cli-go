package look

import (
	"image/color"
	"math"
)

const (
	// AccentHue is the accent's hue unless a tool picks another.
	AccentHue = 250

	accentChroma = 0.19
	errorHue     = 25
	errorChroma  = 0.2

	// The luminance whose contrast with black equals its contrast with white.
	middle = 0.1791
)

// Accent returns the accent for an OKLCH hue in degrees, at the lightness that
// reads equally well on black and on white.
func Accent(hue float64) color.RGBA { return balanced(accentChroma, hue) }

// Error returns the colour of errors.
func Error() color.RGBA { return balanced(errorChroma, errorHue) }

func balanced(chroma, hue float64) color.RGBA {
	for ; ; chroma -= 0.002 {
		r, g, b := linear(lightness(chroma, hue), chroma, hue)
		// Without chroma it is a grey, which every screen can show.
		if chroma <= 0 || inGamut(r) && inGamut(g) && inGamut(b) {
			return color.RGBA{R: encode(r), G: encode(g), B: encode(b), A: 255}
		}
	}
}

func lightness(chroma, hue float64) float64 {
	low, high := 0.0, 1.0
	for range 50 {
		l := (low + high) / 2
		r, g, b := linear(l, chroma, hue)
		if 0.2126*r+0.7152*g+0.0722*b < middle {
			low = l
		} else {
			high = l
		}
	}
	return low
}

// linear converts OKLCH to linear sRGB.
func linear(lightness, chroma, hue float64) (r, g, b float64) {
	sin, cos := math.Sincos(hue * math.Pi / 180)
	x, y := chroma*cos, chroma*sin
	l := cube(lightness + 0.3963377774*x + 0.2158037573*y)
	m := cube(lightness - 0.1055613458*x - 0.0638541728*y)
	s := cube(lightness - 0.0894841775*x - 1.2914855480*y)
	return 4.0767416621*l - 3.3077115913*m + 0.2309699292*s,
		-1.2684380046*l + 2.6097574011*m - 0.3413193965*s,
		-0.0041960863*l - 0.7034186147*m + 1.7076147010*s
}

func cube(v float64) float64 { return v * v * v }

func inGamut(v float64) bool { return v >= -0.0001 && v <= 1.0001 }

func encode(v float64) uint8 {
	v = min(1, max(0, v))
	if v <= 0.0031308 {
		v *= 12.92
	} else {
		v = 1.055*math.Pow(v, 1/2.4) - 0.055
	}
	return uint8(math.Round(255 * v))
}
