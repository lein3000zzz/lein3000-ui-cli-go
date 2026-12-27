package lein

import (
	"slices"
	"strings"

	"github.com/lein3000zzz/lein3000-ui-cli-go/internal/draw"
	"github.com/lein3000zzz/lein3000-ui-cli-go/internal/look"
)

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
			line += strings.Repeat(" ", widest-look.Width(name)) + draw.Gap + look.Line(pair[1])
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
	columns := 0
	if p.out.terminal {
		columns, _ = p.out.size()
	}
	head, line, body := draw.Table(header, rows, columns)
	if head == "" && line == "" && len(body) == 0 {
		return
	}
	t := p.out.theme
	p.print(p.out, joinLines(append([]string{t.Dim(head), t.Dim(line)}, body...)))
}

// Table prints rows under a header. See Printer.Table.
func Table(header []string, rows [][]string) { Default().Table(header, rows) }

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
