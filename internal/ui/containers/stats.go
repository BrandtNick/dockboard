package containers

import (
	"context"
	"fmt"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/BrandtNick/docker-cli-dashy/internal/docker"
	"github.com/BrandtNick/docker-cli-dashy/internal/metrics"
	"github.com/BrandtNick/docker-cli-dashy/internal/ui/components"
)

const (
	historySize = 60 // samples, about one a second
	maxStreams  = 20
	sparkWidth  = 6

	cpuFloor = 10.0     // percent; idle containers stay low on the scale
	memFloor = 64 << 20 // bytes
	// memHeadroom keeps steady memory below the top of the sparkline so
	// growth is still visible.
	memHeadroom = 1.5
)

// statStream is one container's live stats subscription and its history.
// gen tells apart messages from a stream that was cancelled and reopened.
type statStream struct {
	gen    int
	cancel context.CancelFunc
	ch     <-chan docker.Stats
	errc   <-chan error
	cpu    *metrics.Ring
	mem    *metrics.Ring
	last   docker.Stats
}

type (
	statsOpenedMsg struct {
		id   string
		gen  int
		ch   <-chan docker.Stats
		errc <-chan error
	}
	statsSampleMsg struct {
		id    string
		gen   int
		stats docker.Stats
	}
	statsEndedMsg struct {
		id  string
		gen int
		err error
	}
)

// syncStats streams stats for the running containers on screen, up to
// maxStreams, and stops streams for the rest.
func (m *Model) syncStats() tea.Cmd {
	want := map[string]bool{}
	start, end := m.table.VisibleRange()
	if m.logsOpen {
		end = start // the list is hidden behind the log viewer
	}
	add := func(c docker.Container) {
		if c.State == "running" && len(want) < maxStreams {
			want[c.ID] = true
		}
	}
	for i := start; i < end && i < len(m.rows); i++ {
		if r := m.rows[i]; r.header {
			// A visible header sums its members, even collapsed ones.
			for _, c := range m.members(r.project) {
				add(c)
			}
		} else {
			add(r.c)
		}
	}

	for id, st := range m.streams {
		if !want[id] {
			st.cancel()
			delete(m.streams, id)
		}
	}

	var cmds []tea.Cmd
	for id := range want {
		if _, ok := m.streams[id]; ok {
			continue
		}
		m.statsGen++
		ctx, cancel := context.WithCancel(context.Background())
		m.streams[id] = &statStream{
			gen:    m.statsGen,
			cancel: cancel,
			cpu:    metrics.NewRing(historySize),
			mem:    metrics.NewRing(historySize),
		}
		cmds = append(cmds, m.openStats(ctx, id, m.statsGen))
	}
	return tea.Batch(cmds...)
}

func (m Model) openStats(ctx context.Context, id string, gen int) tea.Cmd {
	client := m.client
	return func() tea.Msg {
		ch, errc := client.Stats(ctx, id)
		return statsOpenedMsg{id: id, gen: gen, ch: ch, errc: errc}
	}
}

func waitForStats(id string, gen int, ch <-chan docker.Stats, errc <-chan error) tea.Cmd {
	return func() tea.Msg {
		select {
		case s, ok := <-ch:
			if !ok {
				return statsEndedMsg{id: id, gen: gen}
			}
			return statsSampleMsg{id: id, gen: gen, stats: s}
		case err := <-errc:
			return statsEndedMsg{id: id, gen: gen, err: err}
		}
	}
}

// stream returns the live stream for id if gen is current.
func (m Model) stream(id string, gen int) (*statStream, bool) {
	st, ok := m.streams[id]
	return st, ok && st.gen == gen
}

// updateStats handles stats messages. The second result is false when msg
// is not one of them.
func (m Model) updateStats(msg tea.Msg) (Model, tea.Cmd, bool) {
	switch msg := msg.(type) {
	case statsOpenedMsg:
		st, ok := m.stream(msg.id, msg.gen)
		if !ok {
			return m, nil, true
		}
		st.ch, st.errc = msg.ch, msg.errc
		return m, waitForStats(msg.id, msg.gen, st.ch, st.errc), true
	case statsSampleMsg:
		st, ok := m.stream(msg.id, msg.gen)
		if !ok {
			return m, nil, true
		}
		st.last = msg.stats
		st.cpu.Push(msg.stats.CPUPercent)
		st.mem.Push(float64(msg.stats.MemUsage))
		if m.sortsByStats() {
			m.relayout()
		} else {
			m.refreshRows()
		}
		return m, waitForStats(msg.id, msg.gen, st.ch, st.errc), true
	case statsEndedMsg:
		// The container stopped or the daemon dropped the stream. The next
		// sync reopens it if the container is still running and visible.
		if st, ok := m.stream(msg.id, msg.gen); ok {
			st.cancel()
			delete(m.streams, msg.id)
		}
		return m, nil, true
	}
	return m, nil, false
}

func (m Model) cpuCell(id string) components.Cell {
	st, ok := m.streams[id]
	if !ok || st.cpu.Len() == 0 {
		return components.Cell{Text: "-", Style: m.styles.Muted}
	}
	values := st.cpu.Values()
	last, _ := st.cpu.Last()
	return components.Cell{
		Text:  fmt.Sprintf("%s %5s", components.Sparkline(values, sparkWidth, components.Ceil(values, cpuFloor)), metrics.Percent(last)),
		Style: m.cpuStyle(last),
	}
}

func (m Model) memCell(id string) components.Cell {
	st, ok := m.streams[id]
	if !ok || st.mem.Len() == 0 {
		return components.Cell{Text: "-", Style: m.styles.Muted}
	}
	values := st.mem.Values()
	return components.Cell{
		Text:  fmt.Sprintf("%s %5s", components.Sparkline(values, sparkWidth, components.Ceil(values, memFloor)*memHeadroom), metrics.Bytes(st.last.MemUsage)),
		Style: lipgloss.NewStyle().Foreground(m.palette.Accent),
	}
}

// cpuStyle colors by load on a single core's scale.
func (m Model) cpuStyle(pct float64) lipgloss.Style {
	switch {
	case pct >= 90:
		return lipgloss.NewStyle().Foreground(m.palette.Error)
	case pct >= 50:
		return lipgloss.NewStyle().Foreground(m.palette.Warning)
	}
	return lipgloss.NewStyle().Foreground(m.palette.Success)
}
