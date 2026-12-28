// Package examples reads the exact examples in docs/terminal.md, so tests can
// compare real output with them.
package examples

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const fence = "```"

// Get returns one example, and fails the test if there is none by that name.
func Get(t testing.TB, name string) string {
	t.Helper()
	all, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	text, ok := all[name]
	if !ok {
		t.Fatalf("docs/terminal.md has no example called %q", name)
	}
	return text
}

// Load returns the examples in docs/terminal.md by name.
func Load() (map[string]string, error) {
	// Tests run in the folder of their package, somewhere below the page.
	dir, err := os.Getwd()
	if err != nil {
		return nil, fmt.Errorf("find docs/terminal.md: %w", err)
	}
	for {
		doc, err := os.ReadFile(filepath.Join(dir, "docs", "terminal.md"))
		if err == nil {
			return Parse(string(doc))
		}
		parent := filepath.Dir(dir)
		if !os.IsNotExist(err) || parent == dir {
			return nil, fmt.Errorf("find docs/terminal.md: %w", err)
		}
		dir = parent
	}
}

// Parse returns every block fenced as "text NAME", by name and without a
// newline at the end. Other blocks are skipped.
func Parse(doc string) (map[string]string, error) {
	found := map[string]string{}
	var name string
	var body []string
	open := false

	for i, line := range strings.Split(strings.ReplaceAll(doc, "\r\n", "\n"), "\n") {
		info, isFence := strings.CutPrefix(line, fence)
		info = strings.TrimSpace(info)
		switch {
		case !isFence:
			if open {
				body = append(body, line)
			}
		case open:
			if info != "" {
				return nil, fmt.Errorf("line %d: a block starts inside another", i+1)
			}
			if name != "" {
				found[name] = strings.Join(body, "\n")
			}
			open = false
		default:
			open, name, body = true, "", nil
			kind, rest, _ := strings.Cut(info, " ")
			if kind != "text" {
				continue
			}
			name = strings.TrimSpace(rest)
			if name == "" {
				return nil, fmt.Errorf("line %d: an example has no name", i+1)
			}
			if _, taken := found[name]; taken {
				return nil, fmt.Errorf("line %d: a second example is called %q", i+1, name)
			}
		}
	}
	if open {
		return nil, fmt.Errorf("the last block is never closed")
	}
	return found, nil
}
