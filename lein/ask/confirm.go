package ask

import (
	tea "charm.land/bubbletea/v2"

	"github.com/lein3000zzz/lein3000-ui-cli-go/internal/look"
)

type confirm struct{ yes bool }

func (c *confirm) problem() error { return nil }

func (c *confirm) update(msg tea.Msg) (bool, tea.Cmd) {
	key, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return false, nil
	}
	switch key.String() {
	case "y", "Y":
		c.yes = true
	case "n", "N":
		c.yes = false
	case "enter":
	default:
		return false, nil
	}
	return true, nil
}

func (c *confirm) view(t look.Theme, question string, _, _ int) (string, *tea.Cursor) {
	choices := "[y/N]"
	if c.yes {
		choices = "[Y/n]"
	}
	return t.Strong(question) + " " + t.Dim(choices), tea.NewCursor(look.Width(question+" "+choices+" "), 0)
}

func (c *confirm) answer() string {
	if c.yes {
		return "yes"
	}
	return "no"
}
