// Package components holds reusable widgets shared by pages.
package components

import (
	"image/color"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/BrandtNick/docker-cli-dashy/internal/theme"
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
	// DropOrder lets the column hide when the table is too narrow. Higher
	// values hide first; 0 never hides.
	DropOrder int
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
	// sortCol is the column marked as sorted, or -1.
	sortCol  int
	sortDesc bool
}

// TableStylesFor is the standard table look for a theme.
func TableStylesFor(th theme.Theme) TableStyles {
	return TableStyles{
		Header:     th.Styles.TableHeader,
		Marker:     lipgloss.NewStyle().Foreground(th.Palette.Primary),
		SelectedBg: th.Palette.Selection,
	}
}

func NewTable(columns []Column, styles TableStyles) Table {
	return Table{columns: columns, styles: styles, sortCol: -1}
}

// SetSort marks column col as sorted, descending or not, with an arrow in
// its header. A col of -1 removes the mark.
func (t *Table) SetSort(col int, desc bool) { t.sortCol, t.sortDesc = col, desc }

func (t *Table) SetStyles(s TableStyles) { t.styles = s }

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

// VisibleRange returns the indexes [start, end) of the rows on screen.
func (t Table) VisibleRange() (start, end int) {
	return t.offset, min(t.offset+t.visibleRows(), len(t.rows))
}

// PageSize is how many rows fit on screen, for page-up/page-down.
func (t Table) PageSize() int { return max(t.visibleRows(), 1) }

func (t Table) visibleRows() int { return max(t.height-1, 0) }

func (t Table) View() string {
	widths := columnWidths(t.columns, t.width-gutter)
	lines := make([]string, 0, t.height)

	header := make([]Cell, len(t.columns))
	for i, c := range t.columns {
		title := c.Title
		if i == t.sortCol {
			title += map[bool]string{false: " ▲", true: " ▼"}[t.sortDesc]
		}
		header[i] = Cell{Text: title, Style: t.styles.Header}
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
	first := true
	for i, w := range widths {
		if w == 0 {
			continue // dropped for lack of room
		}
		if !first {
			b.WriteString(plain.Render(strings.Repeat(" ", columnGap)))
		}
		first = false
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

// columnWidths gives each column its minimum width, hiding droppable columns
// (width 0) until the rest fit. Leftover space is shared among flex columns
// by weight; the last flex column takes the rounding remainder so the row
// fills total exactly.
func columnWidths(cols []Column, total int) []int {
	shown := make([]bool, len(cols))
	for i := range cols {
		shown[i] = true
	}
	for minWidth(cols, shown) > total {
		drop := -1
		for i, c := range cols {
			if shown[i] && c.DropOrder > 0 && (drop < 0 || c.DropOrder >= cols[drop].DropOrder) {
				drop = i
			}
		}
		if drop < 0 {
			break
		}
		shown[drop] = false
	}

	widths := make([]int, len(cols))
	used := minWidth(cols, shown)
	flexSum, lastFlex := 0, -1
	for i, c := range cols {
		if !shown[i] {
			continue
		}
		widths[i] = c.Width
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
		if shown[i] && c.Flex > 0 && i != lastFlex {
			share := extra * c.Flex / flexSum
			widths[i] += share
			given += share
		}
	}
	widths[lastFlex] += extra - given
	return widths
}

// minWidth is the room the shown columns need at their minimum widths.
func minWidth(cols []Column, shown []bool) int {
	sum, n := 0, 0
	for i, c := range cols {
		if shown[i] {
			sum += c.Width
			n++
		}
	}
	return sum + columnGap*max(n-1, 0)
}
