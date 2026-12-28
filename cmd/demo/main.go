// Command demo shows every piece of this library:
//
//	go run ./cmd/demo          a menu, with a gorilla
//	go run ./cmd/demo print    everything lein prints
//	go run ./cmd/demo ask      the questions
//	go run ./cmd/demo full     the full-screen pieces
//
// Without a terminal it prints, so it also shows what ends up in a file or a CI
// log.
package main

import (
	"os"

	"github.com/lein3000zzz/lein3000-ui-cli-go/internal/look"
	"github.com/lein3000zzz/lein3000-ui-cli-go/lein"
	"github.com/lein3000zzz/lein3000-ui-cli-go/lein/ask"
	"github.com/lein3000zzz/lein3000-ui-cli-go/lein/tui"
)

func main() { os.Exit(lein.Report(run(os.Args[1:]))) }

func run(args []string) error {
	switch {
	case len(args) > 1:
		return usage{}
	case len(args) == 1:
		return show(args[0])
	case !ask.CanAsk() || !look.IsTerminal(os.Stdout, os.Environ()):
		return show("print")
	}
	for {
		h := newHome()
		if _, err := tui.Run(h); err != nil || h.chosen == "" {
			return err
		}
		if err := show(h.chosen); err != nil {
			return err
		}
		if h.chosen == "full" {
			continue
		}
		lein.Log()
		if again, err := ask.Confirm("Back to the menu?", ask.WithYes()); err != nil || !again {
			return err
		}
	}
}

func show(what string) error {
	switch what {
	case "print":
		showPrinting()
		return nil
	case "ask":
		return showQuestions()
	case "full":
		_, err := tui.Run(newPages())
		return err
	}
	return usage{}
}

type usage struct{}

func (usage) Error() string { return "there is no such demo" }
func (usage) Hint() string  { return "Use print, ask or full, or nothing for the menu." }
