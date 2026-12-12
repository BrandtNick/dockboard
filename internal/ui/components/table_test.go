package components

import (
	"fmt"
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

func testTable(rows, width, height int) Table {
	t := NewTable([]Column{
		{Title: "NAME", Width: 6, Flex: 1},
		{Title: "STATE", Width: 8},
		{Title: "PORTS", Width: 4, Flex: 2},
	}, TableStyles{SelectedBg: lipgloss.Color("#333333")})
	var rs [][]Cell
	for i := range rows {
		rs = append(rs, []Cell{{Text: fmt.Sprintf("c%d", i)}, {Text: "running"}, {Text: "80"}})
	}
	t.SetRows(rs)
	t.SetSize(width, height)
	return t
}

func TestColumnWidthsFillTotal(t *testing.T) {
	cols := []Column{{Width: 6, Flex: 1}, {Width: 8}, {Width: 4, Flex: 2}}
	w := columnWidths(cols, 50)
	sum := columnGap * 2
	for _, x := range w {
		sum += x
	}
	if sum != 50 {
		t.Fatalf("widths %v sum to %d with gaps, want 50", w, sum)
	}
	if w[1] != 8 {
		t.Fatalf("fixed column grew to %d", w[1])
	}
	if w[2] <= w[0] {
		t.Fatalf("flex 2 column (%d) should be wider than flex 1 (%d)", w[2], w[0])
	}
}

func TestColumnWidthsTooNarrow(t *testing.T) {
	w := columnWidths([]Column{{Width: 6, Flex: 1}, {Width: 8}}, 5)
	if w[0] != 6 || w[1] != 8 {
		t.Fatalf("narrow table should keep minimum widths, got %v", w)
	}
}

func TestColumnsDropInOrderWhenNarrow(t *testing.T) {
	cols := []Column{
		{Title: "NAME", Width: 10},
		{Title: "STATUS", Width: 10, DropOrder: 2},
		{Title: "PORTS", Width: 10, DropOrder: 1},
	}
	for _, tc := range []struct {
		total int
		want  []int
	}{
		{34, []int{10, 10, 10}},
		{33, []int{10, 0, 10}}, // STATUS goes first
		{22, []int{10, 0, 10}},
		{21, []int{10, 0, 0}}, // then PORTS
		{5, []int{10, 0, 0}},  // NAME never drops
	} {
		got := columnWidths(cols, tc.total)
		for i := range got {
			if got[i] != tc.want[i] {
				t.Errorf("total %d: widths %v, want %v", tc.total, got, tc.want)
				break
			}
		}
	}
}

func TestDroppedColumnIsNotRendered(t *testing.T) {
	tb := NewTable([]Column{
		{Title: "NAME", Width: 6},
		{Title: "STATUS", Width: 10, DropOrder: 1},
	}, TableStyles{})
	tb.SetRows([][]Cell{{{Text: "api"}, {Text: "Up 3 hours"}}})
	tb.SetSize(12, 2)
	out := ansi.Strip(tb.View())
	if strings.Contains(out, "STATUS") || strings.Contains(out, "Up 3") {
		t.Fatalf("dropped column still rendered:\n%s", out)
	}
	for i, line := range strings.Split(out, "\n") {
		if w := lipgloss.Width(line); w != 12 {
			t.Errorf("line %d width %d, want 12", i, w)
		}
	}
}

func TestSortArrowInHeader(t *testing.T) {
	tb := testTable(2, 60, 4)
	tb.SetSort(1, true)
	header := strings.Split(ansi.Strip(tb.View()), "\n")[0]
	if !strings.Contains(header, "STATE ▼") || strings.Contains(header, "NAME ▲") {
		t.Fatalf("header %q should mark only STATE, descending", header)
	}
	tb.SetSort(0, false)
	if header = strings.Split(ansi.Strip(tb.View()), "\n")[0]; !strings.Contains(header, "NAME ▲") {
		t.Fatalf("header %q should mark NAME ascending", header)
	}
	tb.SetSort(-1, false)
	if header = strings.Split(ansi.Strip(tb.View()), "\n")[0]; strings.ContainsAny(header, "▲▼") {
		t.Fatalf("header %q should have no arrow", header)
	}
}

func TestVisibleRange(t *testing.T) {
	tb := testTable(20, 40, 6) // 5 visible rows
	if s, e := tb.VisibleRange(); s != 0 || e != 5 {
		t.Fatalf("range %d-%d, want 0-5", s, e)
	}
	tb.MoveDown(9)
	if s, e := tb.VisibleRange(); s != 5 || e != 10 {
		t.Fatalf("range %d-%d, want 5-10", s, e)
	}
	short := testTable(2, 40, 6)
	if s, e := short.VisibleRange(); s != 0 || e != 2 {
		t.Fatalf("short range %d-%d, want 0-2", s, e)
	}
}

func TestViewExactSize(t *testing.T) {
	for _, tc := range []struct{ rows, w, h int }{{0, 40, 5}, {3, 40, 10}, {50, 60, 8}, {3, 10, 4}} {
		tb := testTable(tc.rows, tc.w, tc.h)
		out := tb.View()
		if got := lipgloss.Height(out); got != tc.h {
			t.Errorf("%+v: height %d, want %d", tc, got, tc.h)
		}
		for i, line := range strings.Split(out, "\n") {
			if got := lipgloss.Width(line); got != tc.w {
				t.Errorf("%+v: line %d width %d, want %d", tc, i, got, tc.w)
			}
		}
	}
}

func TestCursorClampsAndScrolls(t *testing.T) {
	tb := testTable(20, 40, 6) // 5 visible rows
	tb.MoveUp(3)
	if tb.Cursor() != 0 {
		t.Fatalf("cursor = %d, want 0", tb.Cursor())
	}
	tb.MoveDown(7)
	if tb.Cursor() != 7 || tb.offset != 3 {
		t.Fatalf("cursor/offset = %d/%d, want 7/3", tb.Cursor(), tb.offset)
	}
	tb.GotoBottom()
	if tb.Cursor() != 19 || tb.offset != 15 {
		t.Fatalf("cursor/offset = %d/%d, want 19/15", tb.Cursor(), tb.offset)
	}
	tb.GotoTop()
	if tb.Cursor() != 0 || tb.offset != 0 {
		t.Fatalf("cursor/offset = %d/%d, want 0/0", tb.Cursor(), tb.offset)
	}
}

func TestShrinkingRowsClampsCursor(t *testing.T) {
	tb := testTable(10, 40, 6)
	tb.GotoBottom()
	tb.SetRows(tb.rows[:3])
	if tb.Cursor() != 2 || tb.offset != 0 {
		t.Fatalf("cursor/offset = %d/%d, want 2/0", tb.Cursor(), tb.offset)
	}
}

func TestSelectedRowHasMarker(t *testing.T) {
	tb := testTable(3, 40, 5)
	tb.MoveDown(1)
	lines := strings.Split(ansi.Strip(tb.View()), "\n")
	if !strings.HasPrefix(lines[2], "▶ c1") {
		t.Fatalf("selected row = %q, want marker before c1", lines[2])
	}
	if strings.HasPrefix(lines[1], "▶") {
		t.Fatalf("unselected row has marker: %q", lines[1])
	}
}
