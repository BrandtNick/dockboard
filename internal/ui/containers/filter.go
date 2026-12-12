package containers

import (
	"strings"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"

	"github.com/BrandtNick/docker-cli-dashy/internal/docker"
)

var (
	filterAccept = key.NewBinding(key.WithKeys("enter"))
	filterCancel = key.NewBinding(key.WithKeys("esc"))
)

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
		if strings.Contains(strings.ToLower(c.Name), q) || strings.Contains(strings.ToLower(c.Image), q) ||
			strings.Contains(strings.ToLower(c.Compose.Project), q) {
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
