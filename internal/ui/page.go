package ui

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/BrandtNick/docker-cli-dashy/internal/theme"
	"github.com/BrandtNick/docker-cli-dashy/internal/ui/page"
)

type placeholderPage struct {
	title  string
	styles theme.Styles
}

func (p placeholderPage) Title() string { return p.title }

func (p placeholderPage) Init() tea.Cmd { return nil }

func (p placeholderPage) Update(tea.Msg) (page.Page, tea.Cmd) { return p, nil }

func (p placeholderPage) View(width, height int) string {
	return lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center,
		p.styles.Muted.Render(p.title+" coming soon"))
}
