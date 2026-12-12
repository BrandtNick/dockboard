package logs

import (
	"errors"
	"fmt"
	"io"
	"math"
	"strings"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/BrandtNick/docker-cli-dashy/internal/theme"
)

var (
	searchAccept = key.NewBinding(key.WithKeys("enter"))
	searchCancel = key.NewBinding(key.WithKeys("esc"))
)

func newSearchInput(th theme.Theme) textinput.Model {
	ti := textinput.New()
	ti.Prompt = "/ "
	ti.Placeholder = "search logs"
	st := textinput.DefaultStyles(true)
	st.Focused.Prompt = lipgloss.NewStyle().Foreground(th.Palette.Primary)
	st.Focused.Text = lipgloss.NewStyle().Foreground(th.Palette.Text)
	st.Focused.Placeholder = lipgloss.NewStyle().Foreground(th.Palette.Muted)
	ti.SetStyles(st)
	return ti
}

// updateSearch handles keys while the search box is open. Enter searches and
// jumps to the nearest match at or above the bottom of the screen; esc
// closes the box and clears the search.
func (m Model) updateSearch(msg tea.KeyPressMsg) (Model, tea.Cmd) {
	switch {
	case key.Matches(msg, searchAccept):
		m.searching = false
		m.search.Blur()
		m.setQuery(m.search.Value())
		m.jump(-1)
		return m, nil
	case key.Matches(msg, searchCancel):
		m.searching = false
		m.search.Blur()
		m.setQuery("")
		return m, nil
	}
	var cmd tea.Cmd
	m.search, cmd = m.search.Update(msg)
	return m, cmd
}

// ClearSearch removes the active search.
func (m *Model) ClearSearch() {
	m.searching = false
	m.search.Blur()
	m.setQuery("")
}

func (m *Model) setQuery(q string) {
	m.query = q
	m.current = -1
	m.matches = m.matches[:0]
	for i := range m.lines {
		if m.lineMatches(i) {
			m.matches = append(m.matches, i)
		}
	}
	m.rerender()
}

func (m Model) lineMatches(i int) bool {
	return m.query != "" && strings.Contains(strings.ToLower(cleanText(m.lines[i].Text)), strings.ToLower(m.query))
}

// findNewMatches checks the last n lines for the active query.
func (m *Model) findNewMatches(n int) {
	if m.query == "" {
		return
	}
	for i := max(len(m.lines)-n, 0); i < len(m.lines); i++ {
		if m.lineMatches(i) {
			m.matches = append(m.matches, i)
		}
	}
}

// dropMatches shifts match indexes after the oldest n lines were dropped.
func (m *Model) dropMatches(n int) {
	kept := m.matches[:0]
	removed := 0
	for _, i := range m.matches {
		if i >= n {
			kept = append(kept, i-n)
		} else {
			removed++
		}
	}
	m.matches = kept
	if m.current >= 0 {
		m.current = max(m.current-removed, -1)
	}
}

// jump moves to the next (dir 1) or previous (dir -1) match. From no current
// match, it picks the first match below the top of the screen, or the last
// one above the bottom.
func (m *Model) jump(dir int) {
	if len(m.matches) == 0 {
		return
	}
	prev := m.currentLine()
	switch {
	case m.current >= 0:
		m.current = (m.current + dir + len(m.matches)) % len(m.matches)
	case dir > 0:
		m.current = 0
		top := m.lineAtRow(m.vp.YOffset())
		for i, line := range m.matches {
			if line >= top {
				m.current = i
				break
			}
		}
	default:
		m.current = len(m.matches) - 1
		bottom := m.lineAtRow(m.vp.YOffset() + m.vp.Height() - 1)
		for i := len(m.matches) - 1; i >= 0; i-- {
			if m.matches[i] <= bottom {
				m.current = i
				break
			}
		}
	}
	m.follow = false
	for _, i := range []int{prev, m.currentLine()} {
		if i >= 0 {
			m.rendered[i] = m.render(i)
		}
	}
	m.vp.SetContentLines(m.rendered)
	// Center the match on screen.
	m.vp.SetYOffset(m.rowOf(m.currentLine()) - m.vp.Height()/2)
}

func (m Model) currentLine() int {
	if m.current < 0 || m.current >= len(m.matches) {
		return -1
	}
	return m.matches[m.current]
}

func (m Model) isCurrentMatch(i int) bool { return i >= 0 && i == m.currentLine() }

// rowOf is the screen row line i starts on, counting wrapped lines.
func (m Model) rowOf(line int) int {
	if !m.vp.SoftWrap {
		return line
	}
	row := 0
	for i := 0; i < line && i < len(m.rendered); i++ {
		row += m.rowsFor(i)
	}
	return row
}

// lineAtRow is the inverse of rowOf.
func (m Model) lineAtRow(row int) int {
	if !m.vp.SoftWrap {
		return row
	}
	for i := range m.rendered {
		row -= m.rowsFor(i)
		if row < 0 {
			return i
		}
	}
	return len(m.rendered)
}

func (m Model) rowsFor(i int) int {
	w := max(m.vp.Width(), 1)
	return max(1, int(math.Ceil(float64(ansi.StringWidth(m.rendered[i]))/float64(w))))
}

// highlight marks every case-insensitive occurrence of the query in s.
func (m Model) highlight(s string, current bool) string {
	text := lipgloss.NewStyle().Foreground(m.th.Palette.Text)
	if m.query == "" {
		return text.Render(s)
	}
	hit := lipgloss.NewStyle().Foreground(m.th.Palette.Text).Background(m.th.Palette.Selection).Bold(true)
	if current {
		hit = lipgloss.NewStyle().Foreground(lipgloss.Color("#000000")).Background(m.th.Palette.Warning).Bold(true)
	}
	lower, q := strings.ToLower(s), strings.ToLower(m.query)
	if len(lower) != len(s) || len(q) != len(m.query) {
		// Lowercasing changed byte lengths (rare Unicode), so positions in
		// lower would not line up with s. Match case-sensitively instead.
		lower, q = s, m.query
	}
	var b strings.Builder
	for {
		i := strings.Index(lower, q)
		if i < 0 {
			b.WriteString(text.Render(s))
			return b.String()
		}
		b.WriteString(text.Render(s[:i]))
		b.WriteString(hit.Render(s[i : i+len(q)]))
		s, lower = s[i+len(q):], lower[i+len(q):]
	}
}

func (m Model) matchSummary() string {
	if len(m.matches) == 0 {
		return fmt.Sprintf("/%s no matches", m.query)
	}
	if m.current < 0 {
		return fmt.Sprintf("/%s %d matches", m.query, len(m.matches))
	}
	return fmt.Sprintf("/%s %d of %d", m.query, m.current+1, len(m.matches))
}

func isEOF(err error) bool { return errors.Is(err, io.EOF) }
