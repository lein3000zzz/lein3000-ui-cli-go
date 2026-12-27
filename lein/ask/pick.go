package ask

import (
	"errors"
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/lein3000zzz/lein3000-ui-cli-go/internal/look"
)

type pick struct {
	choices []string
	chosen  []bool
	at      int
	several bool
}

func newPick(choices []string, chosen []int, several bool) *pick {
	p := &pick{chosen: make([]bool, len(choices)), several: several}
	for _, choice := range choices {
		p.choices = append(p.choices, look.PlainLine(choice))
	}
	first := true
	for _, i := range chosen {
		if i < 0 || i >= len(choices) {
			continue
		}
		p.chosen[i] = true
		if first && !several {
			p.at = i
		}
		first = false
	}
	return p
}

func (p *pick) problem() error {
	if len(p.choices) == 0 {
		return errors.New("there is nothing to choose from")
	}
	return nil
}

func (p *pick) update(msg tea.Msg) (bool, tea.Cmd) {
	key, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return false, nil
	}
	switch key.String() {
	case "up", "k", "ctrl+p":
		p.at = (p.at + len(p.choices) - 1) % len(p.choices)
	case "down", "j", "ctrl+n":
		p.at = (p.at + 1) % len(p.choices)
	case "home":
		p.at = 0
	case "end":
		p.at = len(p.choices) - 1
	case "space":
		if p.several {
			p.chosen[p.at] = !p.chosen[p.at]
		}
	case "enter":
		return true, nil
	}
	return false, nil
}

func (p *pick) view(t look.Theme, question string, columns, rows int) (string, *tea.Cursor) {
	from, to := 0, len(p.choices)
	keys := "↑↓ move  enter choose  esc cancel"
	if p.several {
		keys = "↑↓ move  space select  enter done  esc cancel"
	}
	title := look.WrapHard(question, columns)
	// An empty line and the keys take two rows.
	if fit := max(1, rows-3-strings.Count(title, "\n")); rows > 0 && fit < len(p.choices) {
		from = min(max(0, p.at-fit/2), len(p.choices)-fit)
		to = from + fit
		position := fmt.Sprintf("  %d of %d", p.at+1, len(p.choices))
		keys = look.Cut(keys, columns-look.Width(position)) + position
	}

	lines := []string{t.Strong(title)}
	for i := from; i < to; i++ {
		choice := look.Cut(p.choices[i], columns-2)
		mark := ""
		if p.several {
			choice = look.Cut(p.choices[i], columns-4)
			mark = t.Dim("□") + " "
			if p.chosen[i] {
				mark = t.Accent("■") + " "
			}
		}
		switch {
		case i != p.at:
			lines = append(lines, "  "+mark+choice)
		case p.several:
			lines = append(lines, t.Accent("›")+" "+mark+choice)
		default:
			lines = append(lines, t.Accent("› "+choice))
		}
	}
	lines = append(lines, "", t.Dim(look.Cut(keys, columns)))
	return strings.Join(lines, "\n"), nil
}

func (p *pick) indexes() []int {
	found := []int{}
	for i, chosen := range p.chosen {
		if chosen {
			found = append(found, i)
		}
	}
	return found
}

func (p *pick) answer() string {
	if !p.several {
		return p.choices[p.at]
	}
	var names []string
	for _, i := range p.indexes() {
		names = append(names, p.choices[i])
	}
	if len(names) == 0 {
		return "none"
	}
	return strings.Join(names, ", ")
}
