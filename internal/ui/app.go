package ui

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

type App struct {
	width  int
	height int
}

func NewApp() App {
	return App{}
}

func (a App) Init() tea.Cmd {
	return nil
}

func (a App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		a.width, a.height = msg.Width, msg.Height
	case tea.KeyPressMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return a, tea.Quit
		}
	}
	return a, nil
}

var (
	titleStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#7D56F4"))
	hintStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("#626262"))
)

func (a App) View() tea.View {
	body := lipgloss.JoinVertical(lipgloss.Center,
		titleStyle.Render("dashy"),
		hintStyle.Render("press q to quit"),
	)
	if a.width > 0 && a.height > 0 {
		body = lipgloss.Place(a.width, a.height, lipgloss.Center, lipgloss.Center, body)
	}
	v := tea.NewView(body)
	v.AltScreen = true
	return v
}
