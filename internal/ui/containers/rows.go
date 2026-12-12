package containers

import (
	"fmt"
	"slices"
	"strings"

	"github.com/BrandtNick/docker-cli-dashy/internal/docker"
	"github.com/BrandtNick/docker-cli-dashy/internal/metrics"
	"github.com/BrandtNick/docker-cli-dashy/internal/ui/components"
)

// listRow is one table row: a Compose project header or a container.
type listRow struct {
	header  bool
	project string           // the header's project, or the container's
	c       docker.Container // unset for headers
	last    bool             // last container shown under its header
}

func (r listRow) key() string {
	if r.header {
		return "project:" + r.project
	}
	return "container:" + r.c.ID
}

// buildRows lays out containers flat, or grouped under a header per Compose
// project (sorted by name) followed by standalone containers. Collapsed
// projects show only their header.
func buildRows(items []docker.Container, grouped bool, collapsed map[string]bool) []listRow {
	if !grouped {
		rows := make([]listRow, len(items))
		for i, c := range items {
			rows[i] = listRow{c: c, project: c.Compose.Project}
		}
		return rows
	}
	byProject := map[string][]docker.Container{}
	var projects []string
	var rows []listRow
	for _, c := range items {
		p := c.Compose.Project
		if p == "" {
			continue
		}
		if _, ok := byProject[p]; !ok {
			projects = append(projects, p)
		}
		byProject[p] = append(byProject[p], c)
	}
	slices.Sort(projects)
	for _, p := range projects {
		rows = append(rows, listRow{header: true, project: p})
		if collapsed[p] {
			continue
		}
		members := byProject[p]
		for i, c := range members {
			rows = append(rows, listRow{c: c, project: p, last: i == len(members)-1})
		}
	}
	for _, c := range items {
		if c.Compose.Project == "" {
			rows = append(rows, listRow{c: c})
		}
	}
	return rows
}

// members returns the listed containers of a project.
func (m Model) members(project string) []docker.Container {
	var out []docker.Container
	for _, c := range m.items {
		if c.Compose.Project == project {
			out = append(out, c)
		}
	}
	return out
}

func (m Model) rowCells(r listRow) []components.Cell {
	if r.header {
		return m.headerCells(r.project)
	}
	cells := m.row(r.c)
	if m.grouped && r.project != "" {
		branch := "├─ "
		if r.last {
			branch = "└─ "
		}
		cells[0].Text = branch + cells[0].Text
	}
	return cells
}

// headerCells summarize a project: running count and summed CPU and memory
// of the members that have stats.
func (m Model) headerCells(project string) []components.Cell {
	members := m.members(project)
	running := 0
	var cpu float64
	var mem uint64
	haveStats := false
	for _, c := range members {
		if c.State == "running" {
			running++
		}
		if st, ok := m.streams[c.ID]; ok && st.cpu.Len() > 0 {
			last, _ := st.cpu.Last()
			cpu += last
			mem += st.last.MemUsage
			haveStats = true
		}
	}
	arrow := "▾ "
	if m.collapsed[project] {
		arrow = "▸ "
	}
	state := "running"
	switch {
	case running == 0:
		state = "exited"
	case running < len(members):
		state = "paused" // partial; shares the warning color
	}
	cpuCell := components.Cell{Text: "-", Style: m.styles.Muted}
	memCell := cpuCell
	if haveStats {
		pad := strings.Repeat(" ", sparkWidth)
		cpuCell = components.Cell{Text: fmt.Sprintf("%s %5s", pad, metrics.Percent(cpu)), Style: m.cpuStyle(cpu)}
		memCell = components.Cell{Text: fmt.Sprintf("%s %5s", pad, metrics.Bytes(mem)), Style: m.styles.Text}
	}
	return []components.Cell{
		{Text: arrow + project, Style: m.styles.Text.Bold(true)},
		{Text: fmt.Sprintf("%d %s", len(members), plural(len(members), "service")), Style: m.styles.Muted},
		{Text: fmt.Sprintf("● %d/%d up", running, len(members)), Style: m.styles.State(state)},
		cpuCell,
		memCell,
		{},
		{},
	}
}

// selectedRow returns the row under the cursor.
func (m Model) selectedRow() (listRow, bool) {
	i := m.table.Cursor()
	if i < 0 || i >= len(m.rows) {
		return listRow{}, false
	}
	return m.rows[i], true
}

// SelectedProject returns the project whose header is under the cursor.
func (m Model) SelectedProject() (string, bool) {
	r, ok := m.selectedRow()
	if !ok || !r.header {
		return "", false
	}
	return r.project, true
}
