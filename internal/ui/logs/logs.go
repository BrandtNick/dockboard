// Package logs is a streaming log viewer for one container.
package logs

import (
	"context"
	"fmt"
	"strings"
	"time"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/textinput"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/BrandtNick/docker-cli-dashy/internal/docker"
	"github.com/BrandtNick/docker-cli-dashy/internal/theme"
	"github.com/BrandtNick/docker-cli-dashy/internal/ui/components"
)

const (
	tailLines = 500
	maxLines  = 5000
	// A batch collects lines for up to batchWindow after the first one, so a
	// noisy container redraws about once a frame rather than once a line.
	// maxBatch caps its size.
	batchWindow = 16 * time.Millisecond
	maxBatch    = 1000
	timeLayout  = "15:04:05.000"
)

// session tells apart messages from an earlier viewer's stream.
var sessions int

type (
	openedMsg struct {
		session int
		ch      <-chan docker.LogLine
		errc    <-chan error
	}
	linesMsg struct {
		session int
		lines   []docker.LogLine
	}
	endedMsg struct {
		session int
		err     error
	}
)

type Model struct {
	th      theme.Theme
	keys    keyMap
	session int
	cancel  context.CancelFunc
	ch      <-chan docker.LogLine
	errc    <-chan error

	container docker.Container
	lines     []docker.LogLine
	rendered  []string // lines[i] drawn with the current options
	vp        viewport.Model

	follow     bool
	timestamps bool
	ended      bool
	endErr     error

	search    textinput.Model
	searching bool
	query     string
	matches   []int // indexes into lines
	current   int   // index into matches, -1 for none

	width, height int
}

// New opens a viewer on c and starts streaming its logs.
func New(client docker.Client, th theme.Theme, c docker.Container) (Model, tea.Cmd) {
	sessions++
	ctx, cancel := context.WithCancel(context.Background())
	vp := viewport.New()
	vp.KeyMap = viewportKeys()
	m := Model{
		th:         th,
		keys:       defaultKeyMap(),
		session:    sessions,
		cancel:     cancel,
		container:  c,
		vp:         vp,
		follow:     true,
		timestamps: true,
		search:     components.NewFilterInput(th, "search logs"),
		current:    -1,
	}
	session := m.session
	open := func() tea.Msg {
		ch, errc := client.Logs(ctx, c.ID, tailLines)
		return openedMsg{session: session, ch: ch, errc: errc}
	}
	return m, open
}

// SetTheme restyles the viewer and redraws its lines.
func (m *Model) SetTheme(th theme.Theme) {
	m.th = th
	components.StyleFilterInput(&m.search, th)
	m.rerender()
}

// Close stops the log stream.
func (m Model) Close() { m.cancel() }

func (m Model) Container() docker.Container { return m.container }

// waitForLines blocks for one line, then gathers more for up to
// batchWindow or maxBatch lines.
func waitForLines(session int, ch <-chan docker.LogLine, errc <-chan error) tea.Cmd {
	return func() tea.Msg {
		var first docker.LogLine
		select {
		case l, ok := <-ch:
			if !ok {
				return endedMsg{session: session, err: <-errc}
			}
			first = l
		case err := <-errc:
			return endedMsg{session: session, err: err}
		}
		batch := []docker.LogLine{first}
		deadline := time.NewTimer(batchWindow)
		defer deadline.Stop()
		for len(batch) < maxBatch {
			select {
			case l, ok := <-ch:
				if !ok {
					return linesMsg{session: session, lines: batch}
				}
				batch = append(batch, l)
			case <-deadline.C:
				return linesMsg{session: session, lines: batch}
			}
		}
		return linesMsg{session: session, lines: batch}
	}
}

func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	switch msg := msg.(type) {
	case openedMsg:
		if msg.session != m.session {
			return m, nil
		}
		m.ch, m.errc = msg.ch, msg.errc
		return m, waitForLines(m.session, m.ch, m.errc)
	case linesMsg:
		if msg.session != m.session {
			return m, nil
		}
		m.append(msg.lines)
		return m, waitForLines(m.session, m.ch, m.errc)
	case endedMsg:
		if msg.session == m.session {
			m.ended, m.endErr = true, msg.err
		}
		return m, nil
	case tea.KeyPressMsg:
		return m.updateKeys(msg)
	}
	return m, nil
}

func (m Model) updateKeys(msg tea.KeyPressMsg) (Model, tea.Cmd) {
	if m.searching {
		return m.updateSearch(msg)
	}
	switch {
	case key.Matches(msg, m.keys.Follow):
		m.follow = !m.follow
		if m.follow {
			m.vp.GotoBottom()
		}
		return m, nil
	case key.Matches(msg, m.keys.Timestamps):
		m.timestamps = !m.timestamps
		m.rerender()
		return m, nil
	case key.Matches(msg, m.keys.Wrap):
		m.vp.SoftWrap = !m.vp.SoftWrap
		m.vp.SetXOffset(0)
		if m.follow {
			m.vp.GotoBottom()
		}
		return m, nil
	case key.Matches(msg, m.keys.Top):
		m.follow = false
		m.vp.GotoTop()
		return m, nil
	case key.Matches(msg, m.keys.Bottom):
		m.follow = true
		m.vp.GotoBottom()
		return m, nil
	case key.Matches(msg, m.keys.Search):
		m.searching = true
		m.search.SetValue(m.query)
		m.search.CursorEnd()
		return m, m.search.Focus()
	case key.Matches(msg, m.keys.NextMatch):
		m.jump(1)
		return m, nil
	case key.Matches(msg, m.keys.PrevMatch):
		m.jump(-1)
		return m, nil
	}
	var cmd tea.Cmd
	m.vp, cmd = m.vp.Update(msg)
	// Scrolling away from the bottom pauses follow; returning resumes it.
	m.follow = m.vp.AtBottom()
	return m, cmd
}

// append adds new lines, dropping the oldest beyond maxLines.
func (m *Model) append(lines []docker.LogLine) {
	for _, l := range lines {
		m.lines = append(m.lines, l)
		m.rendered = append(m.rendered, m.render(len(m.lines)-1))
	}
	if over := len(m.lines) - maxLines; over > 0 {
		m.lines = append([]docker.LogLine(nil), m.lines[over:]...)
		m.rendered = append([]string(nil), m.rendered[over:]...)
		m.dropMatches(over)
	}
	m.findNewMatches(len(lines))
	m.vp.SetContentLines(m.rendered)
	if m.follow {
		m.vp.GotoBottom()
	}
}

// rerender redraws every line after an option or search change.
func (m *Model) rerender() {
	for i := range m.lines {
		m.rendered[i] = m.render(i)
	}
	m.vp.SetContentLines(m.rendered)
	if m.follow {
		m.vp.GotoBottom()
	}
}

func (m Model) render(i int) string {
	l := m.lines[i]
	p := m.th.Palette
	current := m.isCurrentMatch(i)
	var b strings.Builder
	switch {
	case current:
		// Point at the line holding the current match; red still means stderr.
		marker := p.Warning
		if l.Stderr {
			marker = p.Error
		}
		b.WriteString(lipgloss.NewStyle().Foreground(marker).Bold(true).Render("▶"))
	case l.Stderr:
		b.WriteString(lipgloss.NewStyle().Foreground(p.Error).Render("▌"))
	default:
		b.WriteString(" ")
	}
	if m.timestamps {
		ts := strings.Repeat(" ", len(timeLayout))
		if !l.Time.IsZero() {
			ts = l.Time.Local().Format(timeLayout)
		}
		b.WriteString(lipgloss.NewStyle().Foreground(p.Muted).Render(ts) + " ")
	}
	b.WriteString(m.highlight(cleanText(l.Text), current))
	return b.String()
}

// cleanText drops the app's own colors and expands tabs, so widths and
// search positions are predictable.
func cleanText(s string) string {
	return strings.ReplaceAll(ansi.Strip(s), "\t", "    ")
}

func (m *Model) SetSize(width, height int) {
	m.width, m.height = width, height
	m.vp.SetWidth(width)
	m.vp.SetHeight(max(height-2, 0)) // title and status lines
	m.search.SetWidth(max(width-searchCountWidth-4, 1))
	if m.follow {
		m.vp.GotoBottom()
	}
}

func (m Model) View() string {
	return lipgloss.JoinVertical(lipgloss.Left, m.titleView(), m.vp.View(), m.statusView())
}

func (m Model) titleView() string {
	p := m.th.Palette
	title := lipgloss.NewStyle().Bold(true).Foreground(p.Primary).Render("Logs") +
		lipgloss.NewStyle().Foreground(p.Muted).Render(" › ") +
		lipgloss.NewStyle().Bold(true).Foreground(p.Text).Render(m.container.Name)
	var mode string
	switch {
	case m.ended:
		mode = lipgloss.NewStyle().Foreground(p.Warning).Render("● stream ended")
	case m.follow:
		mode = lipgloss.NewStyle().Foreground(p.Success).Render("● following")
	default:
		mode = lipgloss.NewStyle().Foreground(p.Muted).Render("○ paused")
	}
	return lipgloss.NewStyle().MaxWidth(m.width).Render(title + "  " + mode)
}

func (m Model) statusView() string {
	muted := lipgloss.NewStyle().Foreground(m.th.Palette.Muted)
	if m.searching {
		return lipgloss.NewStyle().MaxWidth(m.width).Render(
			m.search.View() + muted.Render("  "+m.liveCount()))
	}
	parts := []string{fmt.Sprintf("%d lines", len(m.lines))}
	if m.vp.SoftWrap {
		parts = append(parts, "wrap")
	}
	if !m.timestamps {
		parts = append(parts, "no timestamps")
	}
	if m.query != "" {
		parts = append(parts, m.matchSummary())
	}
	if m.ended && m.endErr != nil && !isEOF(m.endErr) {
		parts = append(parts, lipgloss.NewStyle().Foreground(m.th.Palette.Error).Render(m.endErr.Error()))
	}
	return muted.MaxWidth(m.width).Render(strings.Join(parts, " · "))
}

// CapturingInput is true while the search box is open.
func (m Model) CapturingInput() bool { return m.searching }

// WantsEsc is true when esc should clear the search rather than close the
// viewer.
func (m Model) WantsEsc() bool { return m.searching || m.query != "" }
