# lein3000-ui-cli-go

The look my projects share, for Go command-line tools. The web version is [lein3000-ui](https://github.com/lein3000zzz/lein3000-ui).

| Package | What it is | |
| --- | --- | --- |
| `lein` | Printed output: tables, bars, steps, errors | Ready |
| `lein/ask` | Questions: yes or no, pick from a list, text, passwords | Not yet |
| `lein/tui` | Styled parts for full-screen Bubble Tea apps | Not yet |

[docs/terminal.md](docs/terminal.md) shows what each printed piece and question looks like, character by character. It isn't tied to Go, so a tool in another language can follow it too.

## Printing

```go
import "github.com/lein3000zzz/lein3000-ui-cli-go/lein"
```

| Piece | Call |
| --- | --- |
| Names and values | `lein.Facts("Model", "bge-m3", "Chunks", "48210")` |
| Table | `lein.Table([]string{"mode", "MRR"}, rows)` |
| Files as a tree | `lein.Tree("my-service", "cmd/api/main.go", "go.mod")` |
| The one thing not to miss | `lein.Box("Your key is " + key)` |
| Commands to copy | `lein.Code("cd my-service", "go test ./...")` |
| Something happened | `lein.Notice("Index copied", "The old one is kept.")` |
| Something failed | `lein.Error(err, "Start it with make up.")` |
| Inside a sentence | `lein.Strong`, `lein.Dim`, `lein.Accent`, `lein.Chip`, `lein.ChipStrong`, `lein.ChipLive` |

Three pieces stay on screen while work goes on:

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

While one of them is on screen, print with `lein.Println` instead of `fmt.Println`, so the text goes above it.

Results go to stdout and everything else to stderr. In a file or a pipe there is no colour and nothing moves. `NO_COLOR` is respected.

`lein.Err()` returns the first error from writing a result, such as a full disk. Check it before the tool exits if the output matters.

For another accent, first thing in `main`:

```go
lein.SetDefault(lein.New(lein.WithAccentHue(150)))
```

## Working on it

Go 1.26 or newer, and [golangci-lint](https://golangci-lint.run) 2.14.

```sh
go test ./...
golangci-lint run
```

Branch from `dev` and open the pull request against `dev`. Commits follow [Conventional Commits](https://www.conventionalcommits.org). `main` only gets releases.
