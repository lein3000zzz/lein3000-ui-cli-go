# The terminal look

How a command-line tool of mine looks and behaves, in any language. Tests compare their output with the examples here, so an example is exact: every space counts.

An example is a fenced block marked `text`, followed by its name. It shows the characters only. The words under it say which parts are coloured.

## Colours

| Role | What it is | Used for |
| --- | --- | --- |
| Text | The terminal's own colour | Almost everything |
| Strong | Text, in bold | The one thing to read first |
| Dim | Text, made faint (SGR 2) | Labels, details, lines |
| Accent | `#0578ce` | What is done, chosen or running |
| Error | `#da373a` | Something failed. Nothing else |

The background is always the terminal's own.

The accent and the red have the same contrast on black and on white, about 4.6 to 1, so a tool doesn't have to know which one it is on. A tool can pick another hue for its accent. The lightness is then set to land on that same contrast.

With 256 colours, use the nearest one. With 16, the accent is bright blue (12) and the error bright red (9).

Colour never carries meaning alone. Every example here can be read without it.

## Symbols

| Symbol | Meaning |
| --- | --- |
| `■` `□` | Lit and unlit: done and not done, chosen and not chosen |
| `◧` `◨` | Half done: running now |
| `×` | Failed |
| `-` | Skipped |
| `›` | You are here |
| `┌` `┘` | The two corners of a box |
| `…` | Cut short |

## Behaviour

- **Results go to stdout.** Bars, loading, steps, notices, errors and questions go to stderr, so `tool > file` holds the result and nothing else.
- **Each output is checked by itself.** stdout can be a file while stderr is still a terminal.
- **Not a terminal, or `TERM=dumb`:** no colour, no bold, no animation, and nothing is cut to fit.
- **`NO_COLOR` set to anything but an empty string:** no colour. Bold, faint and animation stay.
- **`CLICOLOR_FORCE=1`:** colour even when the output isn't a terminal. `NO_COLOR` wins over it.
- **Width:** 80 columns if the terminal won't say. Symbols and letters count by the columns they take, not by bytes.
- **Animation:** redraws in place at most 10 times a second, and hides the cursor meanwhile. The cursor comes back however the tool ends, Ctrl+C included.
- **Text from outside** (file names, server replies) has its control characters removed first, so it can't recolour or clear the terminal.

## Printed pieces

### Notice

What happened, then what it means or what to do next.

```text notice
Index copied
The old one is kept. Delete it once search looks right.
```

First line strong, the rest dim. The second part is optional.

### Error

```text error
error: can't reach the search service
Start it with `make up`, then run this again.
```

`error:` in the error colour and bold, the message as text, the rest dim. The second part is optional.

### Facts

Names and values.

```text facts
Model    bge-m3
Chunks   48210
Updated  2 hours ago
```

Names dim. Values start two spaces after the longest name.

### Table

```text table
mode    nDCG@10  MRR@10
───────────────────────
hybrid    0.812   0.774
dense     0.781   0.741
bm25      0.702   0.688
```

The header and the line are dim. Two spaces between columns. Text goes left and numbers go right, their headers too. If the terminal is too narrow, the widest text column is cut with `…`.

### Bar

Work with a known size. 20 cells.

```text bar
Copying pages  ■■■■■■■■■■■■■■□□□□□□  7 of 10
```

Lit cells are the accent, unlit cells and the count are dim. Cells round down, so the last one lights only when everything is done. The bar stays on screen when it ends, wherever it got to.

Not a terminal: one line at the start, one every 10 seconds, one at the end.

```text bar-plain
Copying pages: 7 of 10
```

### Loading

Work of unknown size. Three cells light up in turn, one frame every 300 ms, starting from none.

```text loading
■■□  Loading the model
```

Lit cells are the accent, unlit cells dim. The line disappears when the work ends.

Not a terminal: the text once, when the work starts.

```text loading-plain
Loading the model
```

### Steps

A known list of things to do, ticked off as they finish.

```text steps
■ Create the folders
■ Write the files  14 files
◧ Install the linters
□ Make the first commit
```

`■` and `◧` are the accent. `□` and the steps still waiting are dim, and so is the detail on the right. The running step swaps `◧` and `◨` every 300 ms.

When a step fails, its reason goes on the right and the rest stay waiting.

```text steps-failed
■ Create the folders
× Write the files  permission denied
- Install the linters  not needed
□ Make the first commit
```

`×` and the reason are the error colour. A skipped step is dim.

Not a terminal: each step is one line, printed when it ends. Steps that never ran aren't printed.

### Tree

```text tree
my-service
├─ cmd
│  └─ api
│     └─ main.go
├─ internal
│  └─ orders
│     ├─ orders.go
│     └─ orders_test.go
└─ go.mod
```

The lines are dim, the first name strong. Names keep the order they were given in.

### Box

For the one thing that must not be missed. At most one in a command's output.

```text box
┌
  Your key is nk_7f3a91c2
  Keep it somewhere safe. It won't be shown again.
                                                    ┘
```

The corners are the accent. The text is indented two spaces, and the closing corner sits two spaces past the longest line.

### Chip

A small label next to something else.

```text chip
[draft]
```

```text chip-live
[● running]
```

Brackets and text dim, the dot in the accent. A strong chip has its text in bold instead.

### Code

Commands or code to copy.

```text code
  cd my-service
  go test ./...
```

Indented two spaces, with no `$` in front and nothing drawn around it, so selecting it copies clean lines. Inside a sentence, code is strong.

## Questions

A question is only asked when both stdin and stderr are terminals. Otherwise the tool stops with an error naming the flag to use instead. It never waits for an answer nobody can give.

Escape and Ctrl+C both cancel.

Once answered, a question shrinks to one line: the question dim, the answer as text.

```text answered
Which architecture?  Hexagonal
```

### Yes or no

```text confirm
Delete the old index? [y/N]
```

The question strong, the choices dim. The capital letter is what Enter picks. Anything that can't be undone starts on no.

### Pick one

```text pick-one
Which architecture?
› Hexagonal
  Vertical slice
  Modular monolith

↑↓ move  enter choose  esc cancel
```

The question strong, `›` and its line in the accent, the key hints dim.

### Pick several

```text pick-several
Which languages?
  ■ Go
› □ TypeScript
  ■ Rust

↑↓ move  space select  enter done  esc cancel
```

`›` and `■` in the accent, `□` dim.

### Text

```text text
Project name? my-service
```

The question strong. An example answer can stand in the empty field, dim. If the answer won't do, the reason goes underneath in the error colour and the question stays open.

```text text-invalid
Project name? My Service
Use lowercase letters, digits and dashes.
```

### Password

```text password
Password? ••••••••
```

One dot for each character. Once answered, the dots are gone too.

```text password-answered
Password?  hidden
```
