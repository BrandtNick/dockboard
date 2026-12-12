package ui

import (
	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/BrandtNick/docker-cli-dashy/internal/theme"
	"github.com/BrandtNick/docker-cli-dashy/internal/ui/page"
)

type App struct {
	theme  theme.Theme
	keys   keyMap
	help   help.Model
	pages  []page.Page
	active int
	width  int
	height int
}

func NewApp(th theme.Theme) App {
	h := help.New()
	h.Styles = th.Styles.Help
	var pages []page.Page
	for _, title := range []string{"Containers", "Images", "Volumes", "Networks"} {
		pages = append(pages, placeholderPage{title: title, styles: th.Styles})
	}
	return App{theme: th, keys: defaultKeyMap(), help: h, pages: pages}
}

func (a App) Init() tea.Cmd {
	cmds := make([]tea.Cmd, 0, len(a.pages))
	for _, p := range a.pages {
		cmds = append(cmds, p.Init())
	}
	return tea.Batch(cmds...)
}

func (a App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		a.width, a.height = msg.Width, msg.Height
		a.help.SetWidth(msg.Width)
		return a, nil
	case tea.KeyPressMsg:
		switch {
		case key.Matches(msg, a.keys.Quit):
			return a, tea.Quit
		case key.Matches(msg, a.keys.Help):
			a.help.ShowAll = !a.help.ShowAll
			return a, nil
		case key.Matches(msg, a.keys.NextTab):
			a.active = (a.active + 1) % len(a.pages)
			return a, nil
		case key.Matches(msg, a.keys.PrevTab):
			a.active = (a.active + len(a.pages) - 1) % len(a.pages)
			return a, nil
		case key.Matches(msg, a.keys.JumpTab):
			if i := int(msg.String()[0] - '1'); i < len(a.pages) {
				a.active = i
			}
			return a, nil
		}
		var cmd tea.Cmd
		a.pages[a.active], cmd = a.pages[a.active].Update(msg)
		return a, cmd
	}

	cmds := make([]tea.Cmd, 0, len(a.pages))
	for i, p := range a.pages {
		var cmd tea.Cmd
		a.pages[i], cmd = p.Update(msg)
		cmds = append(cmds, cmd)
	}
	return a, tea.Batch(cmds...)
}

func (a App) View() tea.View {
	st := a.theme.Styles
	header := a.headerView()
	footer := lipgloss.NewStyle().Padding(0, 1).Render(a.help.View(a.keys))

	var body string
	if a.width > 0 && a.height > 0 {
		frameW, frameH := st.Frame.GetFrameSize()
		innerW := max(a.width-frameW, 0)
		innerH := max(a.height-lipgloss.Height(header)-lipgloss.Height(footer)-frameH, 0)
		body = st.Frame.Render(a.pages[a.active].View(innerW, innerH))
	}

	v := tea.NewView(lipgloss.JoinVertical(lipgloss.Left, header, body, footer))
	v.AltScreen = true
	return v
}

func (a App) headerView() string {
	st := a.theme.Styles
	parts := []string{st.Logo.Render("dashy")}
	for i, p := range a.pages {
		style := st.TabInactive
		if i == a.active {
			style = st.TabActive
		}
		parts = append(parts, style.Render(p.Title()))
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, parts...)
}
