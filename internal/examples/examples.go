// Package examples reads the exact examples in docs/terminal.md, so tests can
// compare real output with them.
package examples

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

const fence = "```"

// Load returns the examples in docs/terminal.md by name.
func Load() (map[string]string, error) {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		return nil, fmt.Errorf("find docs/terminal.md: no caller information")
	}
	doc, err := os.ReadFile(filepath.Join(filepath.Dir(file), "..", "..", "docs", "terminal.md"))
	if err != nil {
		return nil, fmt.Errorf("read the examples: %w", err)
	}
	return Parse(string(doc))
}

// Parse returns every block fenced as "text NAME", by name and without a
// newline at the end. Other blocks are skipped.
func Parse(doc string) (map[string]string, error) {
	found := map[string]string{}
	var name string
	var body []string
	open := false

	for i, line := range strings.Split(doc, "\n") {
		info, isFence := strings.CutPrefix(line, fence)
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
