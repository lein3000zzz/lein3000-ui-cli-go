# The terminal look

How a command-line tool of mine looks and behaves, in any language. Tests compare their output with the examples here, so an example is exact: every space counts.

An example is a fenced block marked `text`, followed by its name. It shows the characters only. The words under it say which parts are coloured.

## Colours

| Role | What it is | Used for |
| --- | --- | --- |
| Text | The terminal's own colour | Almost everything |
| Strong | Text, in bold | The one thing to read first |
| Dim | Text, made faint (SGR 2) | Labels, details, lines |
| Accent | `#0578ce` | What is done, chosen or running, and the corners of a box |
| Error | `#da373a` | Something failed. Nothing else |

The background is always the terminal's own.

The accent and the red have the same contrast on black and on white, about 4.6 to 1, so a tool doesn't have to know which one it is on.

A tool can pick another hue for its accent. The colour is then worked out in OKLCH: chroma 0.19, and the lightness that gives a relative luminance of 0.1791. If sRGB can't show that, the chroma goes down in steps of 0.002 until it can. The usual accent is hue 250. The red is hue 25 with chroma 0.2.

| Colours in the terminal | Accent | Error |
| --- | --- | --- |
| 16 million | `#0578ce` | `#da373a` |
| 256 | 32 | 167 |
| 16 | 12, bright blue | 9, bright red |

An accent of another hue uses the nearest colour there is.

Colour never carries meaning alone. Every example here can be read without it.

## Symbols

| Symbol | Meaning |
| --- | --- |
| `■` `□` | Lit and unlit: done and not done, chosen and not chosen |
| `◧` `◨` | Half done: running now |
| `×` | Failed |
| `-` | Skipped |
| `›` | You are here |
| `●` | Live |
| `•` | A hidden character |
| `┌` `┘` | The two corners of a box |
| `─` `│` `├` `└` | Lines of a table or a tree |
| `━` | The current tab |
| `↑` `↓` | Arrow keys |
| `…` | Cut short |

Each of these takes one column, even where Unicode calls the width ambiguous.

## Behaviour

**Where it goes.** Results go to stdout and everything else to stderr, so `tool > file` holds the result and nothing else.

| Output | Pieces |
| --- | --- |
| stdout | Facts, table, tree, box, code |
| stderr | Notice, error, bar, loading, steps, questions, and plain lines about what the tool is doing |

A chip goes wherever the text around it goes. Two things that belong together, such as "Next:" and the commands after it, go to the same output.

Pieces add no empty lines around themselves. The tool puts them where they help.

**How it ends.** Exit code 0 when it worked, 1 after an error, 130 when the person cancelled and 143 after SIGTERM. The last two print nothing more.

**Plain output.** An output is plain when it isn't a terminal, or when `TERM` is `dumb`. Pieces that would redraw print whole lines instead, as shown under each of them, and nothing is cut to fit. stdout and stderr are checked separately: one can be a file while the other is still a terminal.

**Colour.** `NO_COLOR` counts when it is set to anything but an empty string.

| | Neither set | `NO_COLOR` | `CLICOLOR_FORCE=1` |
| --- | --- | --- | --- |
| Terminal | Colour, bold, faint, animation | Bold, faint, animation | Colour, bold, faint, animation |
| Plain output | No escape codes at all | No escape codes at all | Colour, bold, faint |

With both set, `NO_COLOR` wins and the other is ignored.

**Width.** 80 columns if the terminal won't say. Lines that redraw are cut to the width with `…`. Printed text is left for the terminal to wrap, except in a box and a table, which have rules of their own below. Width is counted in columns, not in bytes or characters.

**Animation.** Redraws in place, at most 10 times a second, and once more whenever something is printed above it. The cursor stays visible and rests on the line below, so a tool that is killed leaves a clean prompt and nothing to restore.

**Text from outside,** such as file names and server replies, is made safe by the library, not by each tool:

- Whole escape sequences go, and then any other control characters. So do the characters that reverse the direction of text.
- Bold, faint and the colour of the text may stay, because a tool can style part of a text itself. They end with that text, and a style around it goes on after them. Backgrounds, blinking, hidden text and the rest go. Chips, code and the paths in a tree keep no style at all.
- A byte that isn't UTF-8 shows as `�`. Two names that look the same once cleaned are still two names.
- A tab becomes four spaces, except in lines a tool lays out and prints itself.
- A line break stays in notice details, errors, boxes and code. Anywhere else it becomes a space.

**Spaces.** No printed line ends in one. An open question has one space before the cursor.

## Printed pieces

### Notice

What happened, then what it means or what to do next.

```text notice
Index copied
The old one is kept. Delete it once search looks right.
```

First line strong, the rest dim. The rest is optional.

### Error

```text error
error: can't reach the search service
Start it with `make up`, then run this again.
```

`error:` in the error colour and bold, the message as text, the rest dim. The rest is optional. Backticks are ordinary characters here: they are printed, and what is inside them looks like the text around it.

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

The header and the line are dim. Two spaces between columns.

A column goes right, with its header, when every value in it is a number: digits with an optional sign, decimals and `%`, and with commas or spaces between thousands or nothing. Empty cells and `-` don't count either way. Every other column goes left.

When the terminal is too narrow, the widest text column gives up one column at a time, the first of them if several are as wide, but none goes under 4. Number columns are never cut. If that isn't enough, the lines wrap. In 40 columns:

```text table-narrow
page                              chunks
────────────────────────────────────────
docs.example.com/getting-starte…      42
docs.example.com/faq                   7
```

### Bar

Work with a known size. 20 cells.

```text bar
Copying pages  ■■■■■■■■■■■■■■□□□□□□  7 of 10
```

Lit cells are the accent, unlit cells and the count are dim. Cells round down, so the last one lights only when everything is done. If the cells don't fit, only the label and the count stay. With nothing to do, 0 of 0, all are lit. A count over the total is shown as it is, with all cells lit. The bar stays on screen when it ends, wherever it got to.

Plain output: one line at the start, one when the count moves and 10 seconds have passed since the last, and one at the end unless the last already said it.

```text bar-plain
Copying pages: 7 of 10
```

### Loading

Work of unknown size. Three cells light up in turn, one frame every 300 ms: none, one, two, three, and back to none.

```text loading
■■□  Loading the model
```

Lit cells are the accent, unlit cells dim. The line disappears when the work ends.

Plain output: the text once, when the work starts.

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
- Install the linters  not needed
× Write the files  permission denied
□ Make the first commit
```

`×` and the reason are the error colour. A step is only skipped when the tool says so, and is dim.

If the list is taller than the terminal, only the part around the running step shows until the list ends. Other pieces that redraw at the same time keep a line each.

Plain output: one line for each step as it is done, skipped or failed. Steps the tool never got to aren't printed.

```text steps-plain
■ Create the folders
- Install the linters  not needed
× Write the files  permission denied
```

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

The corners are the accent. The text is indented two spaces, and the closing corner sits two spaces past the longest line. If the terminal is too narrow, lines wrap at spaces and the corner stops at its edge. A longer word, such as a key, stays whole.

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

Indented two spaces, with no `$` in front and nothing drawn around it, so what you select can be pasted as it is. Inside a sentence of its own, a tool can make code strong.

## Questions

A question is only asked when stdin is a terminal and stderr isn't plain output. Otherwise the tool stops and names the flag to use instead. It never waits for an answer nobody can give.

```text no-terminal
error: can't ask "Which architecture?" without a terminal
Use --arch instead.
```

Once answered, a question shrinks to one line: the question dim, the answer as text. Several answers have a comma between them, and choosing none says `none`.

```text answered
Which architecture?  Hexagonal
```

Escape and Ctrl+C both cancel, on any keyboard layout. The question shrinks the same way, and the tool stops with exit code 130. After SIGTERM it looks the same, and the exit code is 143.

```text cancelled
Which architecture?  cancelled
```

Lists start on the first choice unless the tool names another. The arrows go round at both ends. Home, End, Page Up and Page Down work too. A list taller than the terminal scrolls, and the key hints end with the position: `7 of 40`. On a narrow terminal the hints are cut, not the position.

A question too long for one line wraps. What goes after it, such as `[y/N]`, always shows.

What other parts of the tool print while a question is open shows after the answer. Keys typed ahead are not kept for the next question, so that none of them can answer it by accident.

### Yes or no

```text confirm
Delete the old index? [y/N]
```

The question strong, the choices dim. `y` and `n` answer at once, and Enter picks the capital one. Only those two Latin letters count, because on another keyboard layout the same key can mean the opposite. Anything that can't be undone starts on no. The answered line says `yes` or `no`.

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

`›` and `■` in the accent, `□` dim, the choices as text. A tool can ask for at least some number of them. With fewer, Enter puts the reason under the key hints in the error colour, until the next key:

```text pick-refused
Which languages?
› □ Go
  □ TypeScript

↑↓ move  space select  enter done  esc cancel
Choose at least 1.
```

### Text

```text text
Project name? my-service
```

The question strong. If there is a default, it stands in the empty field, dim, and Enter takes it. Without one, an empty answer isn't accepted unless the tool allows it, and then the answered line says `none`. If the answer won't do, the reason goes underneath in the error colour until the next key, and the question stays open.

```text text-invalid
Project name? My Service
Use lowercase letters, digits and dashes.
```

### Password

```text password
Password? ••••••••
```

One dot for each character. Pasted text loses the line breaks at its end. If it has any other control character it is refused, because dots would hide a change. Once answered, the dots are gone too.

```text password-answered
Password?  hidden
```

## Full-screen

For an app that takes over the terminal and gives it back unchanged when it ends. Without a terminal it stops at once with an error. The bar and the loading line look as they do when printed.

### Frame

Around every page: a title, a status on the right, and the keys at the bottom.

```text frame
Projects                                          3 projects
────────────────────────────────────────────────────────────
› my-service
  search
  billing


↑↓ move  enter open  q quit
```

The title strong. The status, the line and the keys dim. The page between them fills the rest of the terminal, with one empty line above the keys. On a terminal too narrow for title and status, the status goes. On one too short, the title and then the keys stay longest.

### List

As in the frame above. `›` and its line in the accent, everything else as text. The arrows go round at both ends, and Page Up and Page Down stop there. An empty list says so, dim.

```text list-empty
  Nothing here.
```

### Table with a current row

```text table-current
  mode    nDCG@10  MRR@10
  ───────────────────────
› hybrid    0.812   0.774
  dense     0.781   0.741
  bm25      0.702   0.688
```

The printed table, moved two columns to the right. The current row is in the accent. The header stays while the rows scroll. With fewer than three lines, only rows show.

### Tabs

```text tabs
Overview  Steps  Logs
──────────━━━━━────────────────────────
```

The current name strong and the line under it heavy, in the accent. The rest dim. The line goes on to the edge. Tab and Shift+Tab switch, and go round. If the names don't fit, the row starts with `…` and as late as it takes to show the current one.

### Dialog

In the middle of the page, instead of what was there.

```text dialog
┌
  Delete my-service?
  This can't be undone.

  › Keep it    Delete
                         ┘
```

A box with a strong title. The current choice is in the accent. The first choice is the one that does no harm. If the choices don't fit side by side, they go one under another. If the page is too small, the text is cut with `…` first, and the corners go before its last line does. The current choice always shows.

### Field

```text field
Name  my-service
```

The label strong while the field takes keys, dim while it doesn't. An example can stand in the empty field, dim. If the text won't do, the reason goes underneath in the error colour until the next key.

### Long text

Wrapped to the width, and hard if a word is longer than that. A log that grows stays at its end if it was there, also when it still fitted. When the width changes, the same place stays on top. The position goes in the status of the frame, `1-20 of 240`, and only if not everything fits.
