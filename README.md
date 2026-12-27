# lein3000-ui-cli-go

The look my projects share, for Go command-line tools. The web version is [lein3000-ui](https://github.com/lein3000zzz/lein3000-ui).

Nothing to use yet. The pieces arrive in three packages:

| Package | What it is |
| --- | --- |
| `lein` | Printed output: tables, bars, steps, errors |
| `lein/ask` | Questions: yes or no, pick from a list, text, passwords |
| `lein/tui` | Styled parts for full-screen Bubble Tea apps |

[docs/terminal.md](docs/terminal.md) shows what each printed piece and question looks like, character by character. It isn't tied to Go, so a tool in another language can follow it too.

## Working on it

Go 1.26 or newer, and [golangci-lint](https://golangci-lint.run) 2.14.

```sh
go test ./...
golangci-lint run
```

Branch from `dev` and open the pull request against `dev`. Commits follow [Conventional Commits](https://www.conventionalcommits.org). `main` only gets releases.
