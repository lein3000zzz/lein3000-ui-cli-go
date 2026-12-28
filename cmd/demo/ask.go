package main

import (
	"errors"
	"strings"

	"github.com/lein3000zzz/lein3000-ui-cli-go/lein"
	"github.com/lein3000zzz/lein3000-ui-cli-go/lein/ask"
)

func showQuestions() error {
	lein.Log()
	name, err := ask.Text("Project name?", ask.WithDefault("my-service"), ask.WithCheck(func(s string) error {
		if strings.Trim(s, "abcdefghijklmnopqrstuvwxyz0123456789-") != "" {
			return errors.New("Use lowercase letters, digits and dashes.") //nolint:revive,staticcheck // Shown as a sentence.
		}
		return nil
	}))
	if err != nil {
		return err
	}
	architectures := []string{"Hexagonal", "Vertical slice", "Modular monolith"}
	architecture, err := ask.PickOne("Which architecture?", architectures)
	if err != nil {
		return err
	}
	languages := []string{"Go", "TypeScript", "Rust"}
	chosen, err := ask.PickSeveral("Which languages?", languages, ask.WithChosen(0), ask.WithAtLeast(1))
	if err != nil {
		return err
	}
	if _, err := ask.Password("A password, which goes nowhere?", ask.WithOptional()); err != nil {
		return err
	}
	sure, err := ask.Confirm("Pretend to create it?", ask.WithYes())
	if err != nil {
		return err
	}
	if !sure {
		lein.Log()
		lein.Notice("Nothing was pretended")
		return nil
	}
	var names []string
	for _, i := range chosen {
		names = append(names, languages[i])
	}
	lein.Println()
	lein.Facts("Project", name, "Architecture", architectures[architecture], "Languages", strings.Join(names, ", "))
	return nil
}
