package ui

import (
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/BrandtNick/docker-cli-dashy/internal/theme"
	"github.com/BrandtNick/docker-cli-dashy/internal/ui/page"
)

type placeholderPage struct {
	title         string
	styles        theme.Styles
	width, height int
}

func (p placeholderPage) Title() string { return p.title }

func (p placeholderPage) Init() tea.Cmd { return nil }

func (p placeholderPage) Update(tea.Msg) (page.Page, tea.Cmd) { return p, nil }

func (p placeholderPage) SetSize(width, height int) page.Page {
	p.width, p.height = width, height
	return p
}

func (p placeholderPage) ShortHelp() []key.Binding { return nil }

func (p placeholderPage) FullHelp() [][]key.Binding { return nil }

func (p placeholderPage) CapturingInput() bool { return false }

func (p placeholderPage) SetTheme(th theme.Theme) (page.Page, tea.Cmd) {
	p.styles = th.Styles
	return p, nil
}

func (p placeholderPage) View() string {
	return lipgloss.Place(p.width, p.height, lipgloss.Center, lipgloss.Center,
		p.styles.Muted.Render(p.title+" coming soon"))
}
