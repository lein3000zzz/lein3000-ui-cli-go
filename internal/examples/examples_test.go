package examples

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestDocument(t *testing.T) {
	all, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(all) == 0 {
		t.Fatal("docs/terminal.md has no examples")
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
