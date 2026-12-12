// Package components holds reusable widgets shared by pages.
package components

import (
	"image/color"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

const (
	columnGap = 2
	gutter    = 2 // room for the selection marker
)

type Column struct {
	Title string
	// Width is the minimum width. Flex columns share leftover space by weight.
	Width int
	Flex  int
}

type Cell struct {
	Text  string
	Style lipgloss.Style
}

type TableStyles struct {
	Header     lipgloss.Style
	Marker     lipgloss.Style
	SelectedBg color.Color
}

// Table is a scrolling, single-selection table whose cells carry their own
// styles. The selected row keeps each cell's foreground and adds a background.
type Table struct {
	columns []Column
	rows    [][]Cell
	styles  TableStyles
	cursor  int
	offset  int
	width   int
	height  int
}

func NewTable(columns []Column, styles TableStyles) Table {
	return Table{columns: columns, styles: styles}
}

func (t *Table) SetRows(rows [][]Cell) {
	t.rows = rows
	t.SetCursor(t.cursor)
}

func (t *Table) SetSize(width, height int) {
	t.width, t.height = width, height
	t.SetCursor(t.cursor)
}

func (t Table) Cursor() int { return t.cursor }

func (t Table) Len() int { return len(t.rows) }

func (t *Table) SetCursor(i int) {
	t.cursor = max(min(i, len(t.rows)-1), 0)
	visible := t.visibleRows()
	if t.cursor < t.offset {
		t.offset = t.cursor
	}
	if visible > 0 && t.cursor >= t.offset+visible {
		t.offset = t.cursor - visible + 1
	}
	t.offset = max(min(t.offset, len(t.rows)-visible), 0)
}

func (t *Table) MoveUp(n int)   { t.SetCursor(t.cursor - n) }
func (t *Table) MoveDown(n int) { t.SetCursor(t.cursor + n) }
func (t *Table) GotoTop()       { t.SetCursor(0) }
func (t *Table) GotoBottom()    { t.SetCursor(len(t.rows) - 1) }

// PageSize is how many rows fit on screen, for page-up/page-down.
func (t Table) PageSize() int { return max(t.visibleRows(), 1) }

func (t Table) visibleRows() int { return max(t.height-1, 0) }

func (t Table) View() string {
	widths := columnWidths(t.columns, t.width-gutter)
	lines := make([]string, 0, t.height)

	header := make([]Cell, len(t.columns))
	for i, c := range t.columns {
		header[i] = Cell{Text: c.Title, Style: t.styles.Header}
	}
	lines = append(lines, t.renderRow(header, widths, false))

	end := min(t.offset+t.visibleRows(), len(t.rows))
	for i := t.offset; i < end; i++ {
		lines = append(lines, t.renderRow(t.rows[i], widths, i == t.cursor))
	}
	for len(lines) < t.height {
		lines = append(lines, strings.Repeat(" ", t.width))
	}
	return strings.Join(lines[:min(len(lines), t.height)], "\n")
}

func (t Table) renderRow(cells []Cell, widths []int, selected bool) string {
	bg := func(s lipgloss.Style) lipgloss.Style {
		if selected {
			return s.Background(t.styles.SelectedBg)
		}
		return s
	}
	plain := bg(lipgloss.NewStyle())

	var b strings.Builder
	if selected {
		b.WriteString(bg(t.styles.Marker).Render("▶ "))
	} else {
		b.WriteString(strings.Repeat(" ", gutter))
	}
	for i, w := range widths {
		if i > 0 {
			b.WriteString(plain.Render(strings.Repeat(" ", columnGap)))
		}
		var c Cell
		if i < len(cells) {
			c = cells[i]
		}
		b.WriteString(bg(c.Style).Width(w).Render(ansi.Truncate(c.Text, w, "…")))
	}
	row := ansi.Truncate(b.String(), t.width, "")
	if pad := t.width - lipgloss.Width(row); pad > 0 {
		row += plain.Render(strings.Repeat(" ", pad))
	}
	return row
}

// columnWidths gives each column its minimum width, then shares any leftover
// space among flex columns by weight. The last flex column takes the rounding
// remainder so the row fills total exactly.
func columnWidths(cols []Column, total int) []int {
	widths := make([]int, len(cols))
	used := columnGap * max(len(cols)-1, 0)
	flexSum, lastFlex := 0, -1
	for i, c := range cols {
		widths[i] = c.Width
		used += c.Width
		if c.Flex > 0 {
			flexSum += c.Flex
			lastFlex = i
		}
	}
	extra := total - used
	if extra <= 0 || flexSum == 0 {
		return widths
	}
	given := 0
	for i, c := range cols {
		if c.Flex > 0 && i != lastFlex {
			share := extra * c.Flex / flexSum
			widths[i] += share
			given += share
		}
	}
	widths[lastFlex] += extra - given
	return widths
}
