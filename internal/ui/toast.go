package ui

import (
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/BrandtNick/docker-cli-dashy/internal/ui/components"
)

const toastTTL = 3 * time.Second

type toast struct {
	text  string
	isErr bool
	id    int
}

type clearToastMsg struct{ id int }

// showToast pops a short message over the top-right of the screen and
// returns the command that hides it again.
func (a *App) showToast(text string, isErr bool) tea.Cmd {
	a.toast = toast{text: text, isErr: isErr, id: a.toast.id + 1}
	id := a.toast.id
	return tea.Tick(toastTTL, func(time.Time) tea.Msg { return clearToastMsg{id: id} })
}

func (a App) withToast(view string) string {
	if a.toast.text == "" || a.width == 0 {
		return view
	}
	p := a.theme.Palette
	color := p.Primary
	if a.toast.isErr {
		color = p.Error
	}
	box := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(color).
		Foreground(p.Text).
		Padding(0, 1).
		MaxWidth(max(a.width-4, 10)).
		Render(a.toast.text)
	x := max(a.width-lipgloss.Width(box)-2, 0)
	return components.OverlayAt(view, box, x, 1, a.width, a.height)
}
