package containers

import (
	"cmp"
	"slices"
	"strings"

	"github.com/BrandtNick/docker-cli-dashy/internal/docker"
)

// containerSort is one way to order the list. col is the table column it
// marks; desc is the direction before the user flips it.
type containerSort struct {
	col  int
	desc bool
	cmp  func(m Model, a, b docker.Container) int
}

// stateRank orders states with the healthiest first.
var stateRank = map[string]int{"running": 0, "restarting": 1, "paused": 2, "created": 3, "exited": 4, "dead": 5}

var containerSorts = []containerSort{
	{col: 0, cmp: func(_ Model, a, b docker.Container) int { return strings.Compare(a.Name, b.Name) }},
	{col: 1, cmp: func(_ Model, a, b docker.Container) int { return strings.Compare(a.Image, b.Image) }},
	{col: 2, cmp: func(_ Model, a, b docker.Container) int {
		return cmp.Compare(rank(a.State), rank(b.State))
	}},
	{col: 3, desc: true, cmp: func(m Model, a, b docker.Container) int { return cmp.Compare(m.lastCPU(a.ID), m.lastCPU(b.ID)) }},
	{col: 4, desc: true, cmp: func(m Model, a, b docker.Container) int { return cmp.Compare(m.lastMem(a.ID), m.lastMem(b.ID)) }},
}

func rank(state string) int {
	if r, ok := stateRank[state]; ok {
		return r
	}
	return len(stateRank)
}

func (m Model) sortDesc() bool { return containerSorts[m.sortIdx].desc != m.sortFlip }

// sorted returns items in the current order. Ties fall back to name so the
// order is stable between refreshes.
func (m Model) sorted(items []docker.Container) []docker.Container {
	s, desc := containerSorts[m.sortIdx], m.sortDesc()
	out := slices.Clone(items)
	slices.SortStableFunc(out, func(a, b docker.Container) int {
		c := s.cmp(m, a, b)
		if desc {
			c = -c
		}
		if c == 0 {
			c = strings.Compare(a.Name, b.Name)
		}
		return c
	})
	return out
}

// nextSort moves to the next column (o); flipSort reverses the order (O).
func (m *Model) nextSort() {
	m.sortIdx = (m.sortIdx + 1) % len(containerSorts)
	m.sortFlip = false
	m.applySort()
}

func (m *Model) flipSort() {
	m.sortFlip = !m.sortFlip
	m.applySort()
}

func (m *Model) applySort() {
	m.table.SetSort(containerSorts[m.sortIdx].col, m.sortDesc())
	m.relayout()
}

// sortsByStats reports whether new samples can change the order.
func (m Model) sortsByStats() bool {
	col := containerSorts[m.sortIdx].col
	return col == 3 || col == 4
}

// lastCPU and lastMem are -1 without stats, so such containers sort after
// those with any usage when biggest comes first.
func (m Model) lastCPU(id string) float64 {
	if st, ok := m.streams[id]; ok && st.cpu.Len() > 0 {
		v, _ := st.cpu.Last()
		return v
	}
	return -1
}

func (m Model) lastMem(id string) float64 {
	if st, ok := m.streams[id]; ok && st.mem.Len() > 0 {
		v, _ := st.mem.Last()
		return v
	}
	return -1
}
