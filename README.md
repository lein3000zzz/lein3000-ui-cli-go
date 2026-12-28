# lein3000-ui-cli-go

The look my projects share, for Go command-line tools. The web version is [lein3000-ui](https://github.com/lein3000zzz/lein3000-ui).

![The demo: a menu beside a spinning pixel gorilla, then printed pieces, questions and a full-screen app](assets/demo.gif)

```sh
go run ./cmd/demo
```

| Package | What it is | |
| --- | --- | --- |
| `lein` | Printed output: tables, bars, steps, errors | Ready |
| `lein/ask` | Questions: yes or no, pick from a list, text, passwords | Ready |
| `lein/tui` | Styled pieces for full-screen Bubble Tea apps | Ready, but likely to change |

[docs/terminal.md](docs/terminal.md) shows what everything looks like, character by character. It isn't tied to Go, so a tool in another language can follow it too.

## Start

Go 1.26 or newer.

```sh
go get github.com/lein3000zzz/lein3000-ui-cli-go
```

A whole tool:

```go
package main

import (
	"flag"
	"os"

	"github.com/lein3000zzz/lein3000-ui-cli-go/lein"
	"github.com/lein3000zzz/lein3000-ui-cli-go/lein/ask"
)

func main() { os.Exit(lein.Report(run())) }

func run() error {
	name := flag.String("name", "", "project name")
	flag.Parse()
	if *name == "" {
		answer, err := ask.Text("Project name?", ask.WithFlag("--name"))
		if err != nil {
			return err
		}
		*name = answer
	}

	steps := lein.Steps("Create the folder", "Write the files")
	defer steps.Stop()
	if err := os.Mkdir(*name, 0o755); err != nil {
		steps.Fail("not created")
		return err
	}
	steps.Done()
	// ...
	steps.Done("14 files")

	lein.Println()
	lein.Println("Next:")
	lein.Code("cd "+*name, "go test ./...")
	return nil
}
```

`lein.Report` prints the error, if there is one, and returns the exit code: 0, 1, 130 when the person cancelled, or 143 after SIGTERM. Keep the work in `run`, as here. `os.Exit` skips deferred calls, so a bar or steps would stay on screen half done.

## Printing

```go
import "github.com/lein3000zzz/lein3000-ui-cli-go/lein"
```

These are results and go to stdout:

| Piece | Call |
| --- | --- |
| Names and values | `lein.Facts("Model", "bge-m3", "Chunks", "48210")` |
| Table | `lein.Table([]string{"mode", "MRR"}, rows)` |
| Files as a tree | `lein.Tree("my-service", "cmd/api/main.go", "go.mod")` |
| The one thing not to miss | `lein.Box("Your key is " + key)` |
| Commands to copy | `lein.Code("cd my-service", "go test ./...")` |
| Your own lines | `lein.Println`, `lein.Printf` |

These say how it's going and go to stderr, so `tool > file` only holds the results:

| Piece | Call |
| --- | --- |
| Something happened | `lein.Notice("Index copied", "The old one is kept.")` |
| Something failed | `lein.Error(err, "Start it with make up.")` |
| Your own lines | `lein.Log("wrote", path)` |
| Work of a known size | `lein.Bar("Copying pages", len(pages))` |
| Work of unknown size | `lein.Loading("Loading the model")` |
| A list of things to do | `lein.Steps("Create the folders", "Write the files")` |

`lein.Strong`, `lein.Dim`, `lein.Accent`, `lein.Chip`, `lein.ChipStrong` and `lein.ChipLive` return text to put inside any of them. No piece adds empty lines around itself. Put a `lein.Println()` where one helps.

Bars, loading and steps stay on screen while work goes on:

```go
bar := lein.Bar("Copying pages", len(pages))
defer bar.Done()
bar.Add(1)

loading := lein.Loading("Loading the model")
defer loading.Done()

steps := lein.Steps("Create the folders", "Write the files")
defer steps.Stop()
steps.Done()
steps.Done("14 files") // or Skip(reason), or Fail(reason)
```

- **Print with `lein` meanwhile,** not with `fmt`. Then the text goes above them.
- **After `Fail`, still return the error.** Give `Fail` a few words, and leave the whole story to `lein.Report`.
- **Ctrl+C ends the tool on the spot,** without deferred calls. A tool that has to clean up first catches it itself:

```go
ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
defer stop()
// ... work that ends early once ctx is done, and then:
if ctx.Err() != nil {
	// Joined, so that a failed cleanup is shown too.
	return errors.Join(lein.ErrCancelled, os.RemoveAll(folder))
}
```

In a file or a pipe there is no colour and nothing moves. `NO_COLOR` is respected.

For another accent, first thing in `main`:

```go
lein.SetDefault(lein.New(lein.WithAccentHue(150)))
```

## Asking

```go
import "github.com/lein3000zzz/lein3000-ui-cli-go/lein/ask"
```

| Question | Call |
| --- | --- |
| Yes or no | `yes, err := ask.Confirm("Delete the old index?")` |
| Pick one | `i, err := ask.PickOne("Which architecture?", names)` |
| Pick several | `chosen, err := ask.PickSeveral("Which languages?", names)` |
| Text | `name, err := ask.Text("Project name?", ask.WithDefault("my-service"))` |
| Password | `password, err := ask.Password("Password?")` |

The lists return positions in `names`. Options go at the end:

| Option | For | What it does |
| --- | --- | --- |
| `WithFlag("--arch")` | All | Names the flag to use when there is no terminal |
| `WithYes()` | Confirm | Enter means yes |
| `WithChosen(0, 2)` | Lists | What is chosen at the start |
| `WithAtLeast(1)` | Pick several | Asks for that many |
| `WithDefault("x")` | Text | What Enter answers in an empty field |
| `WithOptional()` | Text, password | Allows an empty answer, if there is no default |
| `WithCheck(func(answer string) error { ... })` | Text, password | Refuses an answer and shows why |

Return the errors and let `lein.Report` deal with them. A cancelled question ends the tool quietly. Without a terminal, for example in CI, a question fails at once:

```text
error: can't ask "Which architecture?" without a terminal
Use --arch instead.
```

With several answers missing, `ask.CanAsk()` lets a tool name all their flags in one go:

```go
if len(missing) > 0 && !ask.CanAsk() {
	return fmt.Errorf("without a terminal, %s must be set", strings.Join(missing, ", "))
}
```

## Full-screen apps

```go
import "github.com/lein3000zzz/lein3000-ui-cli-go/lein/tui"
```

An app is a normal [Bubble Tea](https://github.com/charmbracelet/bubbletea) v2 program. Its model keeps the pieces, hands them messages, and puts what they draw into a frame.

| Piece | Make it with |
| --- | --- |
| Title, status and key hints around a page | `tui.Frame{Title: "Projects", Keys: tui.Keys("q", "quit")}` |
| List | `tui.NewList("my-service", "search")` |
| Table with a current row | `tui.NewTable(header, rows...)` |
| Tabs | `tui.NewTabs("Overview", "Logs")` |
| Dialog | `tui.NewDialog("Delete it?", "This can't be undone.", "Keep it", "Delete")` |
| Text field | `tui.NewField("Name", "my-service")`, `tui.NewHiddenField("Password")` |
| Long text | `tui.NewScroll(text)`, and `Append` for a log |
| Bar | `tui.Bar("Copying", done, total, columns)` |
| Loading | `tui.NewLoading("Loading the model")` |

Start it with `_, err := tui.Run(model)` and hand the error to `lein.Report`. That takes care of colours, signals and a missing terminal. On Ctrl+C the model returns `tea.Interrupt`, and `tea.Quit` for any other way out. [example_test.go](lein/tui/example_test.go) is a whole app.

## Working on it

You need [golangci-lint](https://golangci-lint.run) 2.14.

```sh
go test ./...
golangci-lint run
```

The top of [cmd/demo/demo.tape](cmd/demo/demo.tape) says how to record the animation above again.

Branch from `dev` and open the pull request against `dev`. Commits follow [Conventional Commits](https://www.conventionalcommits.org). `main` only gets releases.

## Licence

[MIT](LICENSE)
