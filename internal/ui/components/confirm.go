package components

import (
	"strings"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/BrandtNick/docker-cli-dashy/internal/theme"
)

type ConfirmResult int

const (
	ConfirmPending ConfirmResult = iota
	ConfirmYes
	ConfirmNo
)

var (
	confirmYes = key.NewBinding(key.WithKeys("y", "enter"))
	confirmNo  = key.NewBinding(key.WithKeys("n", "esc", "q"))
)

// Confirm is a yes/no dialog. The caller keeps whatever the question is
// about and acts on the result Update returns.
type Confirm struct {
	title, body, yesLabel string
	open                  bool
	th                    theme.Theme
}

func NewConfirm(th theme.Theme) Confirm {
	return Confirm{th: th}
}

func (c *Confirm) Open(title, body, yesLabel string) {
	c.title, c.body, c.yesLabel, c.open = title, body, yesLabel, true
}

func (c Confirm) IsOpen() bool { return c.open }

func (c *Confirm) SetTheme(th theme.Theme) { c.th = th }

func (c Confirm) Update(msg tea.Msg) (Confirm, ConfirmResult) {
	k, ok := msg.(tea.KeyPressMsg)
	if !c.open || !ok {
		return c, ConfirmPending
	}
	switch {
	case key.Matches(k, confirmYes):
		c.open = false
		return c, ConfirmYes
	case key.Matches(k, confirmNo):
		c.open = false
		return c, ConfirmNo
	}
	return c, ConfirmPending
}

func (c Confirm) View() string {
	p := c.th.Palette
	button := lipgloss.NewStyle().Padding(0, 1)
	buttons := lipgloss.JoinHorizontal(lipgloss.Top,
		button.Background(p.Error).Foreground(theme.ContrastText(p.Error)).Bold(true).Render("y "+c.yesLabel),
		"  ",
		button.Background(p.Border).Foreground(p.Text).Render("n cancel"),
	)
	content := lipgloss.JoinVertical(lipgloss.Left,
		lipgloss.NewStyle().Bold(true).Foreground(p.Error).Render(c.title),
		"",
		lipgloss.NewStyle().Foreground(p.Text).Width(44).Render(c.body),
		"",
		buttons,
	)
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(p.Error).
		Padding(1, 2).
		Render(content)
}

// Overlay draws fg centered on top of bg, which must be width x height.
func Overlay(bg, fg string, width, height int) string {
	x := max((width-lipgloss.Width(fg))/2, 0)
	y := max((height-lipgloss.Height(fg))/2, 0)
	return OverlayAt(bg, fg, x, y, width, height)
}

// OverlayAt draws fg with its top-left corner at (x, y) on top of bg, which
// must be width x height.
func OverlayAt(bg, fg string, x, y, width, height int) string {
	canvas := lipgloss.NewCanvas(width, height)
	canvas.Compose(lipgloss.NewCompositor(
		lipgloss.NewLayer(bg),
		lipgloss.NewLayer(fg).X(x).Y(y).Z(1),
	))
	// Render trims trailing spaces; pad back to the full size.
	lines := strings.Split(canvas.Render(), "\n")
	for len(lines) < height {
		lines = append(lines, "")
	}
	for i, l := range lines {
		if pad := width - lipgloss.Width(l); pad > 0 {
			lines[i] = l + strings.Repeat(" ", pad)
		}
	}
	return strings.Join(lines, "\n")
}
