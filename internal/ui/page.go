package ui

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/BrandtNick/docker-cli-dashy/internal/theme"
)

// page is one tab's content. View renders into exactly width x height cells.
type page interface {
	Title() string
	Update(tea.Msg) (page, tea.Cmd)
	View(width, height int) string
}

type placeholderPage struct {
	title  string
	styles theme.Styles
}

func (p placeholderPage) Title() string { return p.title }

func (p placeholderPage) Update(tea.Msg) (page, tea.Cmd) { return p, nil }

func (p placeholderPage) View(width, height int) string {
	return lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center,
		p.styles.Muted.Render(p.title+" coming soon"))
}
