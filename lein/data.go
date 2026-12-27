package lein

import (
	"regexp"
	"slices"
	"strings"

	"github.com/lein3000zzz/lein3000-ui-cli-go/internal/look"
)

const gap = "  "

// Facts prints names and values, given in turn:
//
//	lein.Facts("Model", "bge-m3", "Chunks", "48210")
func (p *Printer) Facts(namesAndValues ...string) {
	widest := 0
	for i := 0; i < len(namesAndValues); i += 2 {
		widest = max(widest, look.Width(look.Line(namesAndValues[i])))
	}
	var lines []string
	for pair := range slices.Chunk(namesAndValues, 2) {
		name := look.Line(pair[0])
		line := p.out.theme.Dim(name)
		if len(pair) == 2 && pair[1] != "" {
			line += strings.Repeat(" ", widest-look.Width(name)) + gap + look.Line(pair[1])
		}
		lines = append(lines, line)
	}
	p.print(p.out, joinLines(lines))
}

// Facts prints names and values, given in turn. See Printer.Facts.
func Facts(namesAndValues ...string) { Default().Facts(namesAndValues...) }

// Table prints rows under a header. A column where every value is a number goes
// to the right.
func (p *Printer) Table(header []string, rows [][]string) {
	count := len(header)
	for _, row := range rows {
		count = max(count, len(row))
	}
	if count == 0 {
		return
	}
	cells := make([][]string, 0, len(rows)+1)
	for _, row := range slices.Insert(slices.Clone(rows), 0, header) {
		line := make([]string, count)
		for i, cell := range row {
			line[i] = look.Line(cell)
		}
		cells = append(cells, line)
	}

	widths, numbers := make([]int, count), make([]bool, count)
	for i := range count {
		for _, row := range cells {
			widths[i] = max(widths[i], look.Width(row[i]))
		}
		numbers[i] = allNumbers(cells[1:], i)
	}
	if p.out.terminal {
		columns, _ := p.out.size()
		shrink(widths, numbers, columns)
	}

	t := p.out.theme
	lines := []string{t.Dim(tableRow(cells[0], widths, numbers)), t.Dim(strings.Repeat("─", total(widths)))}
	for _, row := range cells[1:] {
		lines = append(lines, tableRow(row, widths, numbers))
	}
	p.print(p.out, joinLines(lines))
}

// Table prints rows under a header. See Printer.Table.
func Table(header []string, rows [][]string) { Default().Table(header, rows) }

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
		space += pad + len(gap)
	}
	return b.String()
}

func total(widths []int) int {
	sum := len(gap) * (len(widths) - 1)
	for _, w := range widths {
		sum += w
	}
	return sum
}

// shrink narrows the widest text column until the table fits, or until none can
// give up more.
func shrink(widths []int, numbers []bool, columns int) {
	const least = 4
	for total(widths) > columns {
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

// Tree prints paths as a tree under name. Folders come from the slashes, and a
// path ending in one is an empty folder. The order stays as given.
//
//	lein.Tree("my-service", "cmd/api/main.go", "go.mod")
func (p *Printer) Tree(name string, paths ...string) {
	root := &node{}
	for _, path := range paths {
		at := root
		for part := range strings.SplitSeq(path, "/") {
			if part != "" && part != "." {
				at = at.child(part)
			}
		}
	}
	t := p.out.theme
	p.print(p.out, joinLines(root.lines(t, "", []string{t.Strong(look.Line(name))})))
}

// Tree prints paths as a tree under name. See Printer.Tree.
func Tree(name string, paths ...string) { Default().Tree(name, paths...) }

type node struct {
	name     string // As given: two names can look the same once made safe.
	children []*node
}

func (n *node) child(name string) *node {
	for _, c := range n.children {
		if c.name == name {
			return c
		}
	}
	c := &node{name: name}
	n.children = append(n.children, c)
	return c
}

func (n *node) lines(t look.Theme, indent string, lines []string) []string {
	for i, c := range n.children {
		branch, next := "├─ ", "│  "
		if i == len(n.children)-1 {
			branch, next = "└─ ", "   "
		}
		lines = append(lines, t.Dim(indent+branch)+look.PlainLine(c.name))
		lines = c.lines(t, indent+next, lines)
	}
	return lines
}
