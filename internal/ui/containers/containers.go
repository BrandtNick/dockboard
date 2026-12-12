// Package containers is the Containers tab: a live list of all containers.
package containers

import (
	"context"
	"time"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/BrandtNick/docker-cli-dashy/internal/docker"
	"github.com/BrandtNick/docker-cli-dashy/internal/theme"
	"github.com/BrandtNick/docker-cli-dashy/internal/ui/components"
	"github.com/BrandtNick/docker-cli-dashy/internal/ui/logs"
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
	palette       theme.Palette
	theme         theme.Theme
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
	pendingBulk   *bulkOp // set while the dialog asks about a bulk action
	pendingDown   string  // project, while the dialog asks about compose down

	all       []docker.Container // everything from the daemon; items is the filtered view
	filter    textinput.Model
	filtering bool

	// streams is shared between copies of the model; only Update changes it.
	streams  map[string]*statStream
	statsGen int

	showPanel bool

	// rows is what the table shows: containers, grouped under Compose
	// project headers when grouped is on.
	rows      []listRow
	grouped   bool
	collapsed map[string]bool

	sortIdx  int  // index into containerSorts
	sortFlip bool // reverse that sort's usual direction

	logsView logs.Model
	logsOpen bool
}

func New(client docker.Client, th theme.Theme) Model {
	table := components.NewTable([]components.Column{
		{Title: "NAME", Width: 12, Flex: 3},
		{Title: "IMAGE", Width: 12, Flex: 3, DropOrder: 1},
		{Title: "STATE", Width: 12},
		{Title: "CPU", Width: sparkWidth + 6},
		{Title: "MEM", Width: sparkWidth + 6},
		{Title: "STATUS", Width: 14, Flex: 1, DropOrder: 3},
		{Title: "PORTS", Width: 8, Flex: 2, DropOrder: 2},
	}, components.TableStylesFor(th))
	m := Model{
		client:    client,
		theme:     th,
		styles:    th.Styles,
		palette:   th.Palette,
		keys:      defaultKeyMap(),
		table:     table,
		confirm:   components.NewConfirm(th),
		filter:    components.NewFilterInput(th, "filter by name or image"),
		streams:   map[string]*statStream{},
		showPanel: true,
		grouped:   true,
		collapsed: map[string]bool{},
	}
	m.table.SetSort(containerSorts[0].col, containerSorts[0].desc)
	return m
}

func (m Model) Title() string { return "Containers" }

func (m Model) SetTheme(th theme.Theme) (page.Page, tea.Cmd) {
	m.theme, m.styles, m.palette = th, th.Styles, th.Palette
	m.table.SetStyles(components.TableStylesFor(th))
	m.confirm.SetTheme(th)
	components.StyleFilterInput(&m.filter, th)
	if m.logsOpen {
		m.logsView.SetTheme(th)
	}
	m.refreshRows()
	return m, nil
}

func (m Model) CapturingInput() bool {
	return m.confirm.IsOpen() || m.filtering || (m.logsOpen && m.logsView.CapturingInput())
}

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

// updateList handles everything except the log viewer.
func (m Model) updateList(msg tea.Msg) (Model, tea.Cmd) {
	if next, cmd, ok := m.updateLive(msg); ok {
		return next, cmd
	}
	if next, cmd, ok := m.updateStats(msg); ok {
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
	case bulkDoneMsg:
		return m, m.handleBulkDone(msg)
	case clearStatusMsg:
		if msg.id == m.status.id {
			m.status.text = ""
		}
	case tea.KeyPressMsg:
		if m.confirm.IsOpen() {
			return m, m.handleConfirm(msg)
		}
		if m.filtering {
			return m, tea.Batch(m.updateFilter(msg), m.syncStats())
		}
		if cmd, ok := m.updateStackKey(msg); ok {
			return m, cmd
		}
		switch {
		case key.Matches(msg, m.keys.Filter):
			return m, m.startFilter()
		case key.Matches(msg, m.keys.Group):
			m.toggleGrouping()
		case key.Matches(msg, m.keys.Sort):
			m.nextSort()
		case key.Matches(msg, m.keys.SortFlip):
			m.flipSort()
		case key.Matches(msg, m.keys.Fold):
			m.toggleCollapse()
		case key.Matches(msg, m.keys.ComposeUp):
			return m, m.composeUp()
		case key.Matches(msg, m.keys.ClearFilter) && m.filterQuery() != "":
			m.clearFilter()
		case key.Matches(msg, m.keys.Panel):
			m.showPanel = !m.showPanel
			m.layout()
		case key.Matches(msg, m.keys.StopAll):
			m.askBulk(m.bulkStop(), "running")
		case key.Matches(msg, m.keys.RestartAll):
			m.askBulk(m.bulkRestart(), "running")
		case key.Matches(msg, m.keys.RemoveStopped):
			m.askBulk(m.bulkRemoveStopped(), "stopped")
		case key.Matches(msg, m.keys.Delete):
			m.askDelete()
		case key.Matches(msg, m.keys.Shell):
			return m, m.openShell()
		case key.Matches(msg, m.keys.Logs):
			return m, m.openLogs()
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
	// The list, filter or scroll position may have changed.
	return m, m.syncStats()
}

// updateStackKey sends s, x, r and d on a project header to the whole stack.
func (m *Model) updateStackKey(msg tea.KeyPressMsg) (tea.Cmd, bool) {
	for _, k := range []struct {
		binding key.Binding
		action  string
	}{
		{m.keys.Start, "start"}, {m.keys.Stop, "stop"}, {m.keys.Restart, "restart"}, {m.keys.Delete, "delete"},
	} {
		if key.Matches(msg, k.binding) {
			return m.stackKey(k.action)
		}
	}
	return nil, false
}

// setItems replaces the list from the daemon and reapplies the filter.
func (m *Model) setItems(items []docker.Container) {
	m.all = items
	m.applyFilter()
}

// showItems puts items in the table and keeps the same row selected if it
// is still shown.
func (m *Model) showItems(items []docker.Container) {
	m.items = items
	m.relayout()
}

// relayout rebuilds the rows (after a new list, a filter, grouping or
// collapsing) and keeps the cursor on the same container or header.
func (m *Model) relayout() {
	selected := ""
	if r, ok := m.selectedRow(); ok {
		selected = r.key()
	}
	m.rows = buildRows(m.sorted(m.items), m.grouped, m.collapsed)
	cursor := m.table.Cursor()
	for i, r := range m.rows {
		if r.key() == selected {
			cursor = i
		}
	}
	m.refreshRows()
	m.table.SetCursor(cursor)
}

// refreshRows redraws every row, for example after new stats.
func (m *Model) refreshRows() {
	cells := make([][]components.Cell, len(m.rows))
	for i, r := range m.rows {
		cells[i] = m.rowCells(r)
	}
	m.table.SetRows(cells)
}

func (m Model) row(c docker.Container) []components.Cell {
	return []components.Cell{
		{Text: c.Name, Style: m.styles.Text},
		{Text: c.Image, Style: m.styles.Muted},
		{Text: "● " + c.State, Style: m.styles.State(c.State)},
		m.cpuCell(c.ID),
		m.memCell(c.ID),
		{Text: c.Status, Style: m.styles.Muted},
		{Text: c.Ports, Style: m.styles.Text},
	}
}

// Selected returns the container under the cursor; false on a project
// header.
func (m Model) Selected() (docker.Container, bool) {
	r, ok := m.selectedRow()
	if !ok || r.header {
		return docker.Container{}, false
	}
	return r.c, true
}

func (m Model) SetSize(width, height int) page.Page {
	m.width, m.height = width, height
	m.layout()
	m.logsView.SetSize(width, height)
	m.filter.SetWidth(max(width-lipgloss.Width(m.filter.Prompt)-1, 1))
	return m
}

func (m Model) View() string {
	if m.logsOpen {
		return m.logsView.View()
	}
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
	case len(m.all) == 0:
		return m.centered(m.styles.Muted.Render("No containers yet. Start one with docker run."))
	}
	parts := []string{m.table.View()}
	if len(m.items) == 0 {
		parts[0] = lipgloss.Place(m.width, lipgloss.Height(parts[0]), lipgloss.Center, lipgloss.Center,
			m.styles.Muted.Render("No containers match \""+m.filter.Value()+"\""))
	}
	if m.panelVisible() {
		parts = append(parts, m.panelView())
	}
	view := lipgloss.JoinVertical(lipgloss.Left, append(parts, m.bottomLine())...)
	if m.confirm.IsOpen() {
		return components.Overlay(view, m.confirm.View(), m.width, m.height)
	}
	return view
}

func (m Model) centered(s string) string {
	wrapped := lipgloss.NewStyle().MaxWidth(m.width).Render(s)
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, wrapped)
}
