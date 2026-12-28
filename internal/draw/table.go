package draw

import (
	"regexp"
	"slices"
	"strings"

	"github.com/lein3000zzz/lein3000-ui-cli-go/internal/look"
)

// Table lays out rows under a header and a line, cut to fit columns if that
// isn't 0. Everything is empty if there are no columns to show.
func Table(header []string, rows [][]string, columns int) (head, line string, body []string) {
	count := len(header)
	for _, row := range rows {
		count = max(count, len(row))
	}
	if count == 0 {
		return "", "", nil
	}
	cells := make([][]string, 0, len(rows)+1)
	for _, row := range slices.Insert(slices.Clone(rows), 0, header) {
		safe := make([]string, count)
		for i, cell := range row {
			safe[i] = look.Line(cell)
		}
		cells = append(cells, safe)
	}

	widths, numbers := make([]int, count), make([]bool, count)
	for i := range count {
		for _, row := range cells {
			widths[i] = max(widths[i], look.Width(row[i]))
		}
		numbers[i] = allNumbers(cells[1:], i)
	}
	if columns > 0 {
		shrink(widths, numbers, columns)
	}
	for _, row := range cells[1:] {
		body = append(body, tableRow(row, widths, numbers))
	}
	return tableRow(cells[0], widths, numbers), strings.Repeat("─", width(widths)), body
}

func tableRow(cells []string, widths []int, numbers []bool) string {
	var b strings.Builder
	space := 0
	for i, cell := range cells {
		cell = look.Cut(cell, widths[i])
		pad := widths[i] - look.Width(cell)
		if numbers[i] {
			space += pad
			pad = 0
		}
		// Spaces wait for something to come after them, so no line ends in one.
		if cell != "" {
			b.WriteString(strings.Repeat(" ", space) + cell)
			space = 0
		} else {
			pad = widths[i]
			if numbers[i] {
				pad = 0
			}
		}
		space += pad + len(Gap)
	}
	return b.String()
}

func width(widths []int) int {
	sum := len(Gap) * (len(widths) - 1)
	for _, w := range widths {
		sum += w
	}
	return sum
}

// shrink narrows the widest text column until the table fits, or until none can
// give up more.
func shrink(widths []int, numbers []bool, columns int) {
	const least = 4
	for width(widths) > columns {
		widest := -1
		for i, w := range widths {
			if !numbers[i] && w > least && (widest < 0 || w > widths[widest]) {
				widest = i
			}
		}
		if widest < 0 {
			return
		}
		widths[widest]--
	}
}

var number = regexp.MustCompile(`^[+\-−]?(\d+|\d{1,3}([, ]\d{3})+)(\.\d+)?%?$`)

// allNumbers reports whether column i has numbers and nothing else. Empty cells
// and dashes don't count either way.
func allNumbers(rows [][]string, i int) bool {
	found := false
	for _, row := range rows {
		switch cell := strings.TrimSpace(look.PlainLine(row[i])); {
		case cell == "" || cell == "-":
		case number.MatchString(cell):
			found = true
		default:
			return false
		}
	}
	return found
}
