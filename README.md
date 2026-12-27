# lein3000-ui-cli-go

The look my projects share, for Go command-line tools. The web version is [lein3000-ui](https://github.com/lein3000zzz/lein3000-ui).

| Package | What it is | |
| --- | --- | --- |
| `lein` | Printed output: tables, bars, steps, errors | Ready |
| `lein/ask` | Questions: yes or no, pick from a list, text, passwords | Ready |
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
| `WithDefault("x")` | Text | What Enter answers in an empty field |
| `WithOptional()` | Text, password | Allows an empty answer, if there is no default |
| `WithCheck(check)` | Text, password | Refuses an answer and shows why |

Two errors matter:

```go
i, err := ask.PickOne("Which architecture?", names, ask.WithFlag("--arch"))
if errors.Is(err, ask.ErrCancelled) {
	os.Exit(130) // Escape or Ctrl+C. After SIGTERM it is ask.ErrTerminated, and 143.
}
if err != nil {
	lein.Error(err) // In CI: can't ask "Which architecture?" without a terminal
	os.Exit(1)      //        Use --arch instead.
}
```

## Working on it

Go 1.26 or newer, and [golangci-lint](https://golangci-lint.run) 2.14.

```sh
go test ./...
golangci-lint run
```

Branch from `dev` and open the pull request against `dev`. Commits follow [Conventional Commits](https://www.conventionalcommits.org). `main` only gets releases.
