package examples

import (
	"maps"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestDocument(t *testing.T) {
	all, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	// Every name is listed, because a block with a typo in its fence is skipped.
	want := []string{
		"answered", "bar", "bar-plain", "box", "cancelled", "chip", "chip-live",
		"code", "confirm", "dialog", "error", "facts", "field", "frame",
		"list-empty", "loading", "loading-plain",
		"no-terminal", "notice", "password", "password-answered", "pick-one",
		"pick-refused", "pick-several", "steps", "steps-failed", "steps-plain", "table",
		"table-current", "table-narrow", "tabs", "text", "text-invalid", "tree",
	}
	if got := slices.Sorted(maps.Keys(all)); !slices.Equal(got, want) {
		t.Errorf("got examples %q, want %q", got, want)
	}
	for name, text := range all {
		t.Run(name, func(t *testing.T) {
			if strings.TrimSpace(text) == "" {
				t.Fatal("the example is empty")
			}
			for i, line := range strings.Split(text, "\n") {
				if strings.TrimRight(line, " \t") != line {
					t.Errorf("line %d ends in a space: %q", i+1, line)
				}
				if strings.ContainsAny(line, "\t\r\x1b") {
					t.Errorf("line %d has a control character: %q", i+1, line)
				}
				// Every symbol in the document takes one column.
				if n := utf8.RuneCountInString(line); n > 80 {
					t.Errorf("line %d is %d columns wide, over 80", i+1, n)
				}
			}
		})
	}
}

func TestParse(t *testing.T) {
	doc := "# Title\n```text one\na\n\n  b\n```\n```sh\nskipped\n```\n```text two\nc\n```\n"
	got, err := Parse(doc)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got["one"] != "a\n\n  b" || got["two"] != "c" {
		t.Errorf("got %q", got)
	}
}

func TestParseWindowsLineEndings(t *testing.T) {
	got, err := Parse("```text one\r\na\r\nb\r\n``` \r\n")
	if err != nil {
		t.Fatal(err)
	}
	if got["one"] != "a\nb" {
		t.Errorf("got %q", got)
	}
}

func TestParseRejects(t *testing.T) {
	for name, doc := range map[string]string{
		"no name":      "```text\na\n```\n",
		"same name":    "```text one\na\n```\n```text one\nb\n```\n",
		"never closed": "```text one\na\n",
		"nested":       "```text one\n```text two\n```\n",
	} {
		t.Run(name, func(t *testing.T) {
			if got, err := Parse(doc); err == nil {
				t.Errorf("no error, got %q", got)
			}
		})
	}
}
