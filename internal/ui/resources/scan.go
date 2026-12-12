package resources

import (
	"context"
	"fmt"
	"strings"
	"time"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/BrandtNick/docker-cli-dashy/internal/scan"
	"github.com/BrandtNick/docker-cli-dashy/internal/theme"
	"github.com/BrandtNick/docker-cli-dashy/internal/ui/components"
)

// scanTimeout allows for the scanner downloading its database on first use.
const scanTimeout = 10 * time.Minute

var closeFindings = key.NewBinding(key.WithKeys("esc", "enter", "q"))

type scanDoneMsg struct {
	owner  string
	id     string
	label  string
	report scan.Report
	err    error
}

// detectScanner is swapped in tests.
var detectScanner = scan.Detect

// findings is the open list of one image's vulnerabilities.
type findings struct {
	label  string
	report scan.Report
	table  components.Table
}

func (m *Model) startScan() tea.Cmd {
	it, ok := m.Selected()
	if !ok {
		return nil
	}
	if m.scanning[it.ID] {
		return nil
	}
	scanner, err := detectScanner()
	if err != nil {
		m.setStatus(m.th.Styles.Error, "✗ "+err.Error())
		return nil
	}
	m.scanning[it.ID] = true
	m.applyFilter()
	m.setStatus(m.th.Styles.Muted, "Scanning "+it.Label+" with "+scanner.Name()+"… (the first scan downloads its database)")
	owner := m.spec.Title
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), scanTimeout)
		defer cancel()
		r, err := scanner.Scan(ctx, it.Key)
		return scanDoneMsg{owner: owner, id: it.ID, label: it.Label, report: r, err: err}
	}
}

func (m *Model) handleScanDone(msg scanDoneMsg) tea.Cmd {
	delete(m.scanning, msg.id)
	var id int
	if msg.err != nil {
		id = m.setStatus(m.th.Styles.Error, "✗ Scan of "+msg.label+" failed: "+msg.err.Error())
	} else {
		m.reports[msg.id] = msg.report
		id = m.setStatus(m.th.Styles.Success, fmt.Sprintf("✓ Scanned %s: %s · enter for details",
			msg.label, countsText(msg.report, "no known vulnerabilities")))
	}
	m.applyFilter()
	return m.after(statusTTL, clearStatusMsg{owner: m.spec.Title, id: id})
}

// openFindings shows the selected image's report, if it has one.
func (m *Model) openFindings() {
	it, ok := m.Selected()
	if !ok {
		return
	}
	r, ok := m.reports[it.ID]
	if !ok {
		m.setStatus(m.th.Styles.Muted, "Press v to scan "+it.Label)
		return
	}
	t := components.NewTable([]components.Column{
		{Title: "SEVERITY", Width: 9},
		{Title: "ID", Width: 16},
		{Title: "PACKAGE", Width: 14, Flex: 2},
		{Title: "INSTALLED", Width: 10, DropOrder: 2},
		{Title: "FIXED IN", Width: 10},
		{Title: "TITLE", Width: 10, Flex: 3, DropOrder: 1},
	}, components.TableStylesFor(m.th))
	rows := make([][]components.Cell, len(r.Findings))
	st := m.th.Styles
	for i, f := range r.Findings {
		fixed := components.Cell{Text: f.Fixed, Style: st.Success}
		if f.Fixed == "" {
			fixed = components.Cell{Text: "no fix", Style: st.Muted}
		}
		rows[i] = []components.Cell{
			{Text: f.Severity.String(), Style: severityStyle(f.Severity, m.th)},
			{Text: f.ID, Style: st.Text},
			{Text: f.Package, Style: st.Text},
			{Text: f.Installed, Style: st.Muted},
			fixed,
			{Text: f.Title, Style: st.Muted},
		}
	}
	t.SetRows(rows)
	m.findings = &findings{label: it.Label, report: r, table: t}
	m.sizeFindings()
}

func (m *Model) sizeFindings() {
	if m.findings == nil {
		return
	}
	w, h := m.findingsBox()
	m.findings.table.SetSize(w, h-2) // title and blank line
}

// findingsBox is the inner size of the findings overlay.
func (m Model) findingsBox() (w, h int) {
	return max(m.width-6, 20), max(m.height-4, 4)
}

func (m *Model) updateFindings(msg tea.KeyPressMsg) {
	t := &m.findings.table
	switch {
	case key.Matches(msg, closeFindings):
		m.findings = nil
	case key.Matches(msg, m.keys.Up):
		t.MoveUp(1)
	case key.Matches(msg, m.keys.Down):
		t.MoveDown(1)
	case key.Matches(msg, m.keys.PageUp):
		t.MoveUp(t.PageSize())
	case key.Matches(msg, m.keys.PageDown):
		t.MoveDown(t.PageSize())
	case key.Matches(msg, m.keys.Top):
		t.GotoTop()
	case key.Matches(msg, m.keys.Bottom):
		t.GotoBottom()
	}
}

func (m Model) findingsView() string {
	f := m.findings
	w, h := m.findingsBox()
	title := m.th.Styles.Text.Bold(true).Render("Vulnerabilities in "+f.label) +
		m.th.Styles.Muted.Render(fmt.Sprintf("  %s · %s · esc to close", f.report.Scanner, countsText(f.report, "none found")))
	body := m.th.Styles.Muted.Render("No known vulnerabilities.")
	if f.report.Total() > 0 {
		body = f.table.View()
	}
	content := lipgloss.NewStyle().Width(w).Height(h).MaxHeight(h).Render(
		lipgloss.JoinVertical(lipgloss.Left, lipgloss.NewStyle().MaxWidth(w).Render(title), "", body))
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(m.th.Palette.Primary).
		Padding(0, 1).
		Render(content)
}

// vulnCell is the VULNS column for an item.
func (m Model) vulnCell(it Item) components.Cell {
	st := m.th.Styles
	if m.scanning[it.ID] {
		return components.Cell{Text: "scanning…", Style: st.Muted}
	}
	r, ok := m.reports[it.ID]
	if !ok {
		return components.Cell{Text: "-", Style: st.Muted}
	}
	if r.Total() == 0 {
		return components.Cell{Text: "✓ clean", Style: st.Success}
	}
	worst := scan.Unknown
	for s := scan.Critical; s <= scan.Unknown; s++ {
		if r.Counts[s] > 0 {
			worst = s
			break
		}
	}
	return components.Cell{Text: countsText(r, ""), Style: severityStyle(worst, m.th)}
}

// countsText reads like "C1 H2 M5 L3", or empty when there are none.
func countsText(r scan.Report, empty string) string {
	var parts []string
	for s, letter := range []string{"C", "H", "M", "L", "?"} {
		if n := r.Counts[s]; n > 0 {
			parts = append(parts, fmt.Sprintf("%s%d", letter, n))
		}
	}
	if len(parts) == 0 {
		return empty
	}
	return strings.Join(parts, " ")
}

func severityStyle(s scan.Severity, th theme.Theme) lipgloss.Style {
	p := th.Palette
	switch s {
	case scan.Critical, scan.High:
		return lipgloss.NewStyle().Foreground(p.Error).Bold(s == scan.Critical)
	case scan.Medium:
		return lipgloss.NewStyle().Foreground(p.Warning)
	}
	return lipgloss.NewStyle().Foreground(p.Muted)
}
