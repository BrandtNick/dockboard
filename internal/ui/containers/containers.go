// Package containers is the Containers tab: a live list of all containers.
package containers

import (
	"context"
	"time"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/BrandtNick/docker-cli-dashy/internal/docker"
	"github.com/BrandtNick/docker-cli-dashy/internal/theme"
	"github.com/BrandtNick/docker-cli-dashy/internal/ui/components"
	"github.com/BrandtNick/docker-cli-dashy/internal/ui/page"
)

const callTimeout = 10 * time.Second

type loadedMsg struct {
	items []docker.Container
	err   error
}

type Model struct {
	client        docker.Client
	styles        theme.Styles
	keys          keyMap
	table         components.Table
	items         []docker.Container
	loaded        bool
	err           error
	width, height int

	events         <-chan docker.Event
	errc           <-chan error
	refreshPending bool

	status   status
	connLost bool

	confirm       components.Confirm
	pendingDelete docker.Container
	forceDelete   bool
}

func New(client docker.Client, th theme.Theme) Model {
	table := components.NewTable([]components.Column{
		{Title: "NAME", Width: 12, Flex: 3},
		{Title: "IMAGE", Width: 12, Flex: 3},
		{Title: "STATE", Width: 12},
		{Title: "STATUS", Width: 22, Flex: 1},
		{Title: "PORTS", Width: 8, Flex: 2},
	}, components.TableStyles{
		Header:     th.Styles.TableHeader,
		Marker:     lipgloss.NewStyle().Foreground(th.Palette.Primary),
		SelectedBg: th.Palette.Selection,
	})
	return Model{
		client:  client,
		styles:  th.Styles,
		keys:    defaultKeyMap(),
		table:   table,
		confirm: components.NewConfirm(th),
	}
}

func (m Model) Title() string { return "Containers" }

func (m Model) CapturingInput() bool { return m.confirm.IsOpen() }

func (m Model) Init() tea.Cmd {
	return tea.Batch(m.load(), m.startStream(), fallbackTick())
}

func (m Model) load() tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), callTimeout)
		defer cancel()
		items, err := m.client.Containers(ctx)
		return loadedMsg{items: items, err: err}
	}
}

func (m Model) Update(msg tea.Msg) (page.Page, tea.Cmd) {
	if next, cmd, ok := m.updateLive(msg); ok {
		return next, cmd
	}
	switch msg := msg.(type) {
	case loadedMsg:
		m.err = msg.err
		switch {
		case msg.err == nil:
			m.loaded = true
			m.setItems(msg.items)
			if m.connLost {
				m.connLost = false
				m.status = status{id: m.status.id + 1}
			}
		case m.loaded:
			m.connLost = true
			m.setStatus(m.styles.Error, "✗ Lost connection to Docker: "+msg.err.Error())
		}
	case actionDoneMsg:
		return m, m.handleActionDone(msg)
	case shellDoneMsg:
		return m, m.handleShellDone(msg)
	case clearStatusMsg:
		if msg.id == m.status.id {
			m.status.text = ""
		}
	case tea.KeyPressMsg:
		if m.confirm.IsOpen() {
			return m, m.handleConfirm(msg)
		}
		switch {
		case key.Matches(msg, m.keys.Delete):
			m.askDelete()
		case key.Matches(msg, m.keys.Shell):
			return m, m.openShell()
		case key.Matches(msg, m.keys.Start):
			return m, m.actOnSelected("start", "Starting", "Started", m.client.Start)
		case key.Matches(msg, m.keys.Stop):
			return m, m.actOnSelected("stop", "Stopping", "Stopped", m.client.Stop)
		case key.Matches(msg, m.keys.Restart):
			return m, m.actOnSelected("restart", "Restarting", "Restarted", m.client.Restart)
		case key.Matches(msg, m.keys.Up):
			m.table.MoveUp(1)
		case key.Matches(msg, m.keys.Down):
			m.table.MoveDown(1)
		case key.Matches(msg, m.keys.PageUp):
			m.table.MoveUp(m.table.PageSize())
		case key.Matches(msg, m.keys.PageDown):
			m.table.MoveDown(m.table.PageSize())
		case key.Matches(msg, m.keys.Top):
			m.table.GotoTop()
		case key.Matches(msg, m.keys.Bottom):
			m.table.GotoBottom()
		}
	}
	return m, nil
}

// setItems replaces the list and keeps the same container selected if it
// still exists.
func (m *Model) setItems(items []docker.Container) {
	selectedID := ""
	if c, ok := m.Selected(); ok {
		selectedID = c.ID
	}
	m.items = items
	rows := make([][]components.Cell, len(items))
	cursor := m.table.Cursor()
	for i, c := range items {
		rows[i] = m.row(c)
		if c.ID == selectedID {
			cursor = i
		}
	}
	m.table.SetRows(rows)
	m.table.SetCursor(cursor)
}

func (m Model) row(c docker.Container) []components.Cell {
	return []components.Cell{
		{Text: c.Name, Style: m.styles.Text},
		{Text: c.Image, Style: m.styles.Muted},
		{Text: "● " + c.State, Style: m.styles.State(c.State)},
		{Text: c.Status, Style: m.styles.Muted},
		{Text: c.Ports, Style: m.styles.Text},
	}
}

// Selected returns the container under the cursor.
func (m Model) Selected() (docker.Container, bool) {
	i := m.table.Cursor()
	if i < 0 || i >= len(m.items) {
		return docker.Container{}, false
	}
	return m.items[i], true
}

func (m Model) SetSize(width, height int) page.Page {
	m.width, m.height = width, height
	m.table.SetSize(width, max(height-1, 0)) // last line is the status line
	return m
}

func (m Model) View() string {
	switch {
	case m.err != nil && !m.loaded:
		return m.centered(lipgloss.JoinVertical(lipgloss.Center,
			m.styles.Error.Bold(true).Render("Cannot reach the Docker daemon"),
			"",
			m.styles.Muted.Render(m.err.Error()),
			"",
			m.styles.Muted.Render("Check that Docker is running and DOCKER_HOST is correct.\n"+
				"On Linux, your user may need to be in the docker group."),
		))
	case !m.loaded:
		return m.centered(m.styles.Muted.Render("Loading containers…"))
	case len(m.items) == 0:
		return m.centered(m.styles.Muted.Render("No containers yet. Start one with docker run."))
	}
	view := lipgloss.JoinVertical(lipgloss.Left, m.table.View(), m.statusView())
	if m.confirm.IsOpen() {
		return components.Overlay(view, m.confirm.View(), m.width, m.height)
	}
	return view
}

func (m Model) centered(s string) string {
	wrapped := lipgloss.NewStyle().MaxWidth(m.width).Render(s)
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, wrapped)
}
