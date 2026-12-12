package ui

import (
	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/BrandtNick/docker-cli-dashy/internal/theme"
)

type App struct {
	theme  theme.Theme
	keys   keyMap
	help   help.Model
	width  int
	height int
}

func NewApp(th theme.Theme) App {
	h := help.New()
	h.Styles = th.Styles.Help
	return App{theme: th, keys: defaultKeyMap(), help: h}
}

func (a App) Init() tea.Cmd {
	return nil
}

func (a App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		a.width, a.height = msg.Width, msg.Height
		a.help.SetWidth(msg.Width)
	case tea.KeyPressMsg:
		switch {
		case key.Matches(msg, a.keys.Quit):
			return a, tea.Quit
		case key.Matches(msg, a.keys.Help):
			a.help.ShowAll = !a.help.ShowAll
		}
	}
	return a, nil
}

func (a App) View() tea.View {
	st := a.theme.Styles
	header := st.Logo.Render("dashy")
	footer := lipgloss.NewStyle().Padding(0, 1).Render(a.help.View(a.keys))

	body := st.Muted.Render("press ? for help")
	if a.width > 0 && a.height > 0 {
		frameW, frameH := st.Frame.GetFrameSize()
		innerW := max(a.width-frameW, 0)
		innerH := max(a.height-lipgloss.Height(header)-lipgloss.Height(footer)-frameH, 0)
		body = st.Frame.Render(lipgloss.Place(innerW, innerH, lipgloss.Center, lipgloss.Center, body))
	}

	v := tea.NewView(lipgloss.JoinVertical(lipgloss.Left, header, body, footer))
	v.AltScreen = true
	return v
}
