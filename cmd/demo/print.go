package main

import (
	"errors"
	"time"

	"github.com/lein3000zzz/lein3000-ui-cli-go/lein"
)

// pause is how long each bit of pretend work takes.
var pause = 60 * time.Millisecond

func showPrinting() {
	section("Facts")
	lein.Facts("Model", "bge-m3", "Chunks", "48210", "State", lein.ChipLive("running"), "Version", lein.Chip("draft")+" "+lein.ChipStrong("v2"))

	section("Table")
	lein.Table([]string{"mode", "nDCG@10", "MRR@10"}, [][]string{
		{"hybrid", "0.812", "0.774"}, {"dense", "0.781", "0.741"}, {"bm25", "0.702", "0.688"},
	})

	section("Tree")
	lein.Tree("my-service", "cmd/api/main.go", "internal/orders/orders.go", "internal/orders/orders_test.go", "go.mod")

	progress("Bar, loading and steps")
	bar := lein.Bar("Copying pages", 40)
	for range 40 {
		time.Sleep(pause / 2)
		bar.Add(1)
	}
	bar.Done()
	loading := lein.Loading("Loading the model")
	time.Sleep(25 * pause)
	loading.Done()
	steps := lein.Steps("Create the folders", "Install the linters", "Write the files", "Make the first commit")
	defer steps.Stop()
	time.Sleep(10 * pause)
	steps.Done("3 folders")
	time.Sleep(5 * pause)
	steps.Skip("not needed")
	time.Sleep(10 * pause)
	steps.Done("14 files")
	time.Sleep(10 * pause)
	steps.Done()

	progress("Notice and error")
	lein.Notice("Index copied", "The old one is kept. Delete it once search looks right.")
	lein.Log()
	lein.Error(errors.New("can't reach the search service"), "Start it with `make up`, then run this again.")

	lein.Log()
	lein.Log("A plain line about what is going on, with", lein.Dim("something faint"), "in it.")

	section("Code")
	lein.Code("cd my-service", "go test ./...")

	section("Box")
	lein.Box("Your key is "+lein.Strong("nk_7f3a91c2"), "Keep it somewhere safe. It won't be shown again.")
}

// section is a heading for results, and progress one for the rest. Each goes
// where its pieces go, so they stay together when one of the two is a file.
func section(name string)  { heading(lein.Println, name) }
func progress(name string) { heading(lein.Log, name) }

func heading(line func(...any), name string) {
	line()
	line(lein.Accent("■"), lein.Strong(name))
	line()
}
