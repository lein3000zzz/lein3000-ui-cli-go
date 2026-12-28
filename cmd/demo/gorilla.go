package main

import (
	"fmt"
	"math"
	"strings"

	"github.com/charmbracelet/colorprofile"
)

// The gorilla, one letter per pixel. See pixels for what they mean.
const gorilla = `
.................dddd.................
...............ddffffdd...............
...............dffffffd...............
.............ddffffffffdd.............
............dffffffffffffd............
............dddddddddddddd............
...........dfdddddddddddddd...........
.........kkfffkwekkkkwekfffkk.........
.........kkfffkwekkkkwekfffkk.........
.........kkkffkkmmmmmmkkffdkk.........
............dfmmmmmmmmmmfd............
............dfmmmemmemmmfd............
.............dmmmmmmmmmmd.............
..............kmeeeeeemk..............
............ssssssssssssss............
....dddddddssssssssssssssssddddddd....
...dffffffffssssssssssssssffffffffd...
..dffffffffffffffssssfssssfffffffffd..
..dffffffffffffffffffffsssfffffffffd..
..dffffffffffffffffffffsssfffffffffd..
..dffffffdfffffffffffffsssffdffffffd..
..dffffffdfffffffffffffwwwwfdffffffd..
..dffffffdfffffffffffffssssfdffffffd..
..dfffffd.dfffllllddlllssssd.dfffffd..
..kkkkkfd.dfffllllllllllfffd.dfkkkkk..
.kkkkkkkd.dffllllllllllllffd.dkkkkkkk.
.kkkkkkk...dffllllllllllffd...kkkkkkk.
.kkkkkkkk..kkkkkllllllkkkkk...kkkkkkk.
.kkkkkkk..kkmmmkkllllkkmmmkk..kkkkkkk.
..ekekek..kmmmmmkffffkmmmmmk..kekeke..
...kekk...kkmmmkkddddkkmmmkk...kkek...
...........kkkkk......kkkkk...........
`

const (
	gorillaColumns = 38
	gorillaRows    = 16 // Two pixels to a row.
)

type rgb struct{ r, g, b float64 }

// pixels has a colour for each letter, the one to use of 256, and a shade for
// terminals without any.
var pixels = map[byte]struct {
	colour rgb
	of256  int
	shade  rune
}{
	'f': {rgb{150, 206, 246}, 117, '▓'}, // Fur.
	'l': {rgb{196, 228, 250}, 195, '█'}, // Belly.
	'd': {rgb{72, 134, 190}, 74, '░'},   // Outlines and brow.
	'k': {rgb{48, 78, 110}, 24, '░'},    // Face, fists and feet.
	'm': {rgb{84, 120, 156}, 67, '▒'},   // Muzzle and soles.
	'e': {rgb{14, 30, 50}, 234, ' '},    // Pupils, nostrils and mouth.
	'w': {rgb{250, 252, 255}, 231, '█'}, // Eyes and the stripe on the scarf.
	's': {rgb{5, 120, 206}, 32, '▒'},    // Scarf, in the accent.
}

// drawGorilla draws it like a cardboard cutout on a string, turned by an angle.
// Codes 38 and 48 set the colour of the text and of the background.
func drawGorilla(angle float64, profile colorprofile.Profile) string {
	art := strings.Split(strings.Trim(gorilla, "\n"), "\n")
	turn := math.Cos(angle)
	light := 0.6 + 0.4*math.Abs(turn) // It gets darker as it turns away.

	code := func(letter byte, what int) string {
		p := pixels[letter]
		if profile < colorprofile.TrueColor {
			// Darker shades of these would land on other hues.
			return fmt.Sprintf("\x1b[%d;5;%dm", what, p.of256)
		}
		return fmt.Sprintf("\x1b[%d;2;%.0f;%.0f;%.0fm", what, p.colour.r*light, p.colour.g*light, p.colour.b*light)
	}
	pixel := func(x, y int) byte {
		// From the middle of the pixel to the middle of the picture.
		from := float64(x) + 0.5 - gorillaColumns/2
		if math.Abs(turn) < 0.08 {
			// Side on, only the edge of the cardboard is left.
			if math.Abs(from) < 1 && strings.Trim(art[y], ".") != "" {
				return 'd'
			}
			return '.'
		}
		at := int(math.Floor(from/turn + gorillaColumns/2))
		if at < 0 || at >= gorillaColumns {
			return '.'
		}
		return art[y][at]
	}

	var b strings.Builder
	for row := range gorillaRows {
		if row > 0 {
			b.WriteByte('\n')
		}
		for x := range gorillaColumns {
			top, bottom := pixel(x, 2*row), pixel(x, 2*row+1)
			if profile <= colorprofile.ASCII {
				if top == '.' {
					top = bottom
				}
				if top == '.' {
					b.WriteByte(' ')
				} else {
					b.WriteRune(pixels[top].shade)
				}
				continue
			}
			switch {
			case top == '.' && bottom == '.':
				b.WriteByte(' ')
			case bottom == '.':
				b.WriteString(code(top, 38) + "▀\x1b[m")
			case top == '.':
				b.WriteString(code(bottom, 38) + "▄\x1b[m")
			default:
				b.WriteString(code(top, 38) + code(bottom, 48) + "▀\x1b[m")
			}
		}
	}
	return b.String()
}
