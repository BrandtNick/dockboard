package containers

import (
	"context"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/BrandtNick/docker-cli-dashy/internal/docker"
)

// composeTimeout allows for image pulls during compose up.
const composeTimeout = 5 * time.Minute

// stackKey handles a container action key pressed on a project header. It
// reports false when the cursor is not on a header.
func (m *Model) stackKey(action string) (tea.Cmd, bool) {
	project, ok := m.SelectedProject()
	if !ok {
		return nil, false
	}
	members := m.members(project)
	running := func(c docker.Container) bool { return c.State == "running" }
	switch action {
	case "start":
		op := m.bulkStart()
		op.targets = filterContainers(members, func(c docker.Container) bool { return !running(c) })
		m.askBulkIn(op, "stopped", project)
	case "stop":
		op := m.bulkStop()
		op.targets = filterContainers(members, running)
		m.askBulkIn(op, "running", project)
	case "restart":
		op := m.bulkRestart()
		op.targets = filterContainers(members, running)
		m.askBulkIn(op, "running", project)
	case "delete":
		m.pendingBulk = nil
		m.pendingDown = project
		m.confirm.Open("Compose down "+project,
			"Stops and removes the containers and networks of "+project+
				", like docker compose down. Volumes are kept; compose up brings it back.", "down")
	}
	return nil, true
}

// composeUp brings up the project of the selected header or container.
func (m *Model) composeUp() tea.Cmd {
	var info docker.Compose
	if project, ok := m.SelectedProject(); ok {
		if members := m.members(project); len(members) > 0 {
			info = members[0].Compose
		}
	} else if c, ok := m.Selected(); ok {
		info = c.Compose
	}
	if info.Project == "" {
		id := m.setStatus(m.styles.Muted, "Not part of a Compose project")
		return clearStatusAfter(id)
	}
	client := m.client
	return m.actNamed(info.Project, "bring up", "Bringing up", "Brought up", composeTimeout,
		func(ctx context.Context) error { return client.ComposeUp(ctx, info) })
}

func (m *Model) composeDown(project string) tea.Cmd {
	client := m.client
	return m.actNamed(project, "bring down", "Bringing down", "Brought down", composeTimeout,
		func(ctx context.Context) error { return client.ComposeDown(ctx, project) })
}

func filterContainers(cs []docker.Container, keep func(docker.Container) bool) []docker.Container {
	var out []docker.Container
	for _, c := range cs {
		if keep(c) {
			out = append(out, c)
		}
	}
	return out
}

// toggleCollapse folds or unfolds the project under the cursor.
func (m *Model) toggleCollapse() {
	if project, ok := m.SelectedProject(); ok {
		m.collapsed[project] = !m.collapsed[project]
		m.relayout()
	}
}

func (m *Model) toggleGrouping() {
	m.grouped = !m.grouped
	m.relayout()
}
