package containers

import (
	"strings"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/BrandtNick/docker-cli-dashy/internal/docker"
	"github.com/BrandtNick/docker-cli-dashy/internal/theme"
)

var (
	filterAccept = key.NewBinding(key.WithKeys("enter"))
	filterCancel = key.NewBinding(key.WithKeys("esc"))
)

func newFilterInput(th theme.Theme) textinput.Model {
	ti := textinput.New()
	ti.Prompt = "/ "
	ti.Placeholder = "filter by name or image"
	st := textinput.DefaultStyles(true)
	st.Focused.Prompt = lipgloss.NewStyle().Foreground(th.Palette.Primary)
	st.Focused.Text = lipgloss.NewStyle().Foreground(th.Palette.Text)
	st.Focused.Placeholder = lipgloss.NewStyle().Foreground(th.Palette.Muted)
	ti.SetStyles(st)
	return ti
}

func (m *Model) startFilter() tea.Cmd {
	m.filtering = true
	return m.filter.Focus()
}

// updateFilter handles a key while the filter input is open. Enter keeps
// the filter; esc clears it.
func (m *Model) updateFilter(msg tea.KeyPressMsg) tea.Cmd {
	switch {
	case key.Matches(msg, filterAccept):
		m.filtering = false
		m.filter.Blur()
		return nil
	case key.Matches(msg, filterCancel):
		m.clearFilter()
		return nil
	}
	var cmd tea.Cmd
	m.filter, cmd = m.filter.Update(msg)
	m.applyFilter()
	return cmd
}

func (m *Model) clearFilter() {
	m.filtering = false
	m.filter.Blur()
	m.filter.Reset()
	m.applyFilter()
}

func (m Model) filterQuery() string {
	return strings.ToLower(strings.TrimSpace(m.filter.Value()))
}

func (m *Model) applyFilter() {
	q := m.filterQuery()
	if q == "" {
		m.showItems(m.all)
		return
	}
	var visible []docker.Container
	for _, c := range m.all {
		if strings.Contains(strings.ToLower(c.Name), q) || strings.Contains(strings.ToLower(c.Image), q) {
			visible = append(visible, c)
		}
	}
	m.showItems(visible)
}

// bottomLine is the filter input while typing, else the status message,
// else a reminder that a filter is active.
func (m Model) bottomLine() string {
	switch {
	case m.filtering:
		return m.filter.View()
	case m.status.text != "":
		return m.statusView()
	case m.filterQuery() != "":
		return m.styles.Muted.MaxWidth(m.width).Render("/ " + m.filter.Value() + " · esc to clear")
	}
	return ""
}
