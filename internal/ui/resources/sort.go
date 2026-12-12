package resources

import (
	"cmp"
	"slices"
	"strings"
)

// Sort is one way to order a page. Col is the table column it marks; Desc
// is its usual direction, before the user flips it.
type Sort struct {
	Col  int
	Desc bool
	Cmp  func(a, b Item) int
}

// byName sorts by label, A to Z, with unnamed items (untagged images,
// anonymous volumes) after the named ones.
func byName(col int) Sort {
	return Sort{Col: col, Cmp: func(a, b Item) int {
		if a.Unnamed != b.Unnamed {
			if a.Unnamed {
				return 1
			}
			return -1
		}
		return strings.Compare(a.Label, b.Label)
	}}
}

func bySize(col int) Sort {
	return Sort{Col: col, Desc: true, Cmp: func(a, b Item) int { return cmp.Compare(a.Size, b.Size) }}
}

func byCreated(col int) Sort {
	return Sort{Col: col, Desc: true, Cmp: func(a, b Item) int { return a.Created.Compare(b.Created) }}
}

func byUses(col int) Sort {
	return Sort{Col: col, Desc: true, Cmp: func(a, b Item) int { return cmp.Compare(a.Uses, b.Uses) }}
}

func (m Model) sortDesc() bool { return m.spec.Sorts[m.sortIdx].Desc != m.sortFlip }

// sortItems orders items in place by the current sort, falling back to
// label so equal rows keep a steady order.
func (m Model) sortItems(items []Item) {
	if len(m.spec.Sorts) == 0 {
		return
	}
	s, desc := m.spec.Sorts[m.sortIdx], m.sortDesc()
	slices.SortStableFunc(items, func(a, b Item) int {
		c := s.Cmp(a, b)
		if desc {
			c = -c
		}
		if c == 0 {
			c = strings.Compare(a.Label, b.Label)
		}
		return c
	})
}

func (m *Model) nextSort() {
	if len(m.spec.Sorts) == 0 {
		return
	}
	m.sortIdx = (m.sortIdx + 1) % len(m.spec.Sorts)
	m.sortFlip = false
	m.applySort()
}

func (m *Model) flipSort() {
	if len(m.spec.Sorts) == 0 {
		return
	}
	m.sortFlip = !m.sortFlip
	m.applySort()
}

func (m *Model) applySort() {
	m.table.SetSort(m.spec.Sorts[m.sortIdx].Col, m.sortDesc())
	m.applyFilter()
}
