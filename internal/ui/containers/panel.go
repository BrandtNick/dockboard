package containers

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/BrandtNick/docker-cli-dashy/internal/metrics"
	"github.com/BrandtNick/docker-cli-dashy/internal/ui/components"
)

const (
	// panelHeight is the separator, title, chart labels, chart and time axis.
	panelHeight = 1 + 1 + 1 + chartHeight + 1
	chartHeight = 6
	chartGap    = 3
	// minTableRows keeps the list usable before the panel is shown.
	minTableRows = 5
)

// panelVisible is true when the user wants the panel and it fits.
func (m Model) panelVisible() bool {
	return m.showPanel && m.height >= panelHeight+1+minTableRows+1 // + header + status line
}

// layout sizes the table to the space left by the status line and panel.
func (m *Model) layout() {
	h := m.height - 1 // status line
	if m.panelVisible() {
		h -= panelHeight
	}
	m.table.SetSize(m.width, max(h, 0))
}

func (m Model) panelView() string {
	sep := lipgloss.NewStyle().Foreground(m.palette.Border).Render(strings.Repeat("─", m.width))
	body := m.panelBody()
	return lipgloss.JoinVertical(lipgloss.Left, sep,
		lipgloss.NewStyle().Width(m.width).Height(panelHeight-1).MaxHeight(panelHeight-1).Render(body))
}

func (m Model) panelBody() string {
	if project, ok := m.SelectedProject(); ok {
		return m.projectPanel(project)
	}
	c, ok := m.Selected()
	if !ok {
		return ""
	}
	title := lipgloss.JoinHorizontal(lipgloss.Top,
		m.styles.Text.Bold(true).Render(c.Name),
		m.styles.Muted.Render("  "+c.Image+"  "),
		m.styles.State(c.State).Render("● "+c.State),
	)

	st, ok := m.streams[c.ID]
	if !ok || st.cpu.Len() == 0 {
		msg := "Waiting for stats…"
		if c.State != "running" {
			msg = "No live stats while the container is " + c.State + "."
		}
		return lipgloss.JoinVertical(lipgloss.Left, title, "", m.styles.Muted.Render(msg))
	}

	chartW := max((m.width-chartGap)/2, 1)
	cpuVals, memVals := st.cpu.Values(), st.mem.Values()
	cpuLast, _ := st.cpu.Last()
	cpuPeak := components.Ceil(cpuVals, 0)
	memPeak := components.Ceil(memVals, 0)

	memLabel := fmt.Sprintf("MEM %s  peak %s", metrics.Bytes(st.last.MemUsage), metrics.Bytes(uint64(memPeak)))
	if st.last.MemLimit > 0 {
		memLabel += fmt.Sprintf("  of %s (%s)", metrics.Bytes(st.last.MemLimit),
			metrics.Percent(float64(st.last.MemUsage)/float64(st.last.MemLimit)*100))
	}

	cpu := m.chart(
		fmt.Sprintf("CPU %s  peak %s", metrics.Percent(cpuLast), metrics.Percent(cpuPeak)),
		components.AreaChart(cpuVals, chartW, chartHeight, components.Ceil(cpuVals, cpuFloor)),
		m.cpuStyle(cpuLast), chartW)
	mem := m.chart(memLabel,
		components.AreaChart(memVals, chartW, chartHeight, components.Ceil(memVals, memFloor)*memHeadroom),
		lipgloss.NewStyle().Foreground(m.palette.Accent), chartW)

	charts := lipgloss.JoinHorizontal(lipgloss.Top, cpu, strings.Repeat(" ", chartGap), mem)
	return lipgloss.JoinVertical(lipgloss.Left, title, charts)
}

// chart stacks a label, the plot and a time axis, all width wide. The axis
// starts where the oldest sample that fits would be drawn.
func (m Model) chart(label, plot string, style lipgloss.Style, width int) string {
	span := min(width, historySize) // one column per ~1s sample
	start := fmt.Sprintf("%ds ago", span)
	lead := width - span
	gap := max(span-len(start)-len("now"), 1)
	axis := strings.Repeat(" ", lead) + start + strings.Repeat(" ", gap) + "now"
	return lipgloss.JoinVertical(lipgloss.Left,
		style.Bold(true).MaxWidth(width).Render(label),
		style.Render(plot),
		m.styles.Muted.MaxWidth(width).Render(axis),
	)
}

// projectPanel summarizes a Compose project when its header is selected.
func (m Model) projectPanel(project string) string {
	members := m.members(project)
	var services []string
	dir := ""
	for _, c := range members {
		services = append(services, c.Compose.Service)
		if dir == "" {
			dir = c.Compose.WorkingDir
		}
	}
	lines := []string{
		m.styles.Text.Bold(true).Render(project) + m.styles.Muted.Render("  Compose project"),
		"",
		m.styles.Muted.Render("services  ") + m.styles.Text.Render(strings.Join(services, ", ")),
	}
	if dir != "" {
		lines = append(lines, m.styles.Muted.Render("directory ")+m.styles.Text.Render(dir))
	}
	lines = append(lines, "", m.styles.Muted.Render("s/x/r act on the whole stack · u compose up · d compose down · enter fold"))
	return lipgloss.JoinVertical(lipgloss.Left, lines...)
}
