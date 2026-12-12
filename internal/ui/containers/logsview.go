package containers

import (
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"

	"github.com/BrandtNick/docker-cli-dashy/internal/ui/logs"
	"github.com/BrandtNick/docker-cli-dashy/internal/ui/page"
)

var logsBack = key.NewBinding(key.WithKeys("esc"))

// Update routes keys to the log viewer while it is open and keeps the list
// running underneath for every other message.
func (m Model) Update(msg tea.Msg) (page.Page, tea.Cmd) {
	if !m.logsOpen {
		return m.updateList(msg)
	}
	if k, ok := msg.(tea.KeyPressMsg); ok {
		return m.updateLogsKey(k)
	}
	var logsCmd, listCmd tea.Cmd
	m.logsView, logsCmd = m.logsView.Update(msg)
	m, listCmd = m.updateList(msg)
	return m, tea.Batch(logsCmd, listCmd)
}

// updateLogsKey: esc clears an active search first, then closes the viewer.
func (m Model) updateLogsKey(k tea.KeyPressMsg) (page.Page, tea.Cmd) {
	if key.Matches(k, logsBack) && !m.logsView.CapturingInput() {
		if m.logsView.WantsEsc() {
			m.logsView.ClearSearch()
			return m, nil
		}
		m.logsView.Close()
		m.logsOpen = false
		return m, m.syncStats()
	}
	var cmd tea.Cmd
	m.logsView, cmd = m.logsView.Update(k)
	return m, cmd
}

func (m *Model) openLogs() tea.Cmd {
	c, ok := m.Selected()
	if !ok {
		return nil
	}
	var open tea.Cmd
	m.logsView, open = logs.New(m.client, m.theme, c)
	m.logsView.SetSize(m.width, m.height)
	m.logsOpen = true
	return tea.Batch(open, m.syncStats())
}
