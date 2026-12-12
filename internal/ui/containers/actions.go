package containers

import (
	"context"
	"fmt"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

const statusTTL = 4 * time.Second

type actionDoneMsg struct {
	verb string // "start", used in the error text
	done string // "Started", used in the success text
	name string
	err  error
}

type clearStatusMsg struct{ id int }

type status struct {
	text  string
	style lipgloss.Style
	id    int
}

// act runs fn against the selected container and reports the outcome in the
// status line.
func (m *Model) act(verb, progress, done string, fn func(context.Context, string) error) tea.Cmd {
	c, ok := m.Selected()
	if !ok {
		return nil
	}
	m.setStatus(m.styles.Muted, progress+" "+c.Name+"…")
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), callTimeout)
		defer cancel()
		return actionDoneMsg{verb: verb, done: done, name: c.Name, err: fn(ctx, c.ID)}
	}
}

func (m *Model) handleActionDone(msg actionDoneMsg) tea.Cmd {
	var id int
	if msg.err != nil {
		id = m.setStatus(m.styles.Error, fmt.Sprintf("✗ Could not %s %s: %v", msg.verb, msg.name, msg.err))
	} else {
		id = m.setStatus(m.styles.Success, "✓ "+msg.done+" "+msg.name)
	}
	return tea.Batch(m.load(), clearStatusAfter(id))
}

func (m *Model) setStatus(style lipgloss.Style, text string) int {
	m.status = status{text: text, style: style, id: m.status.id + 1}
	return m.status.id
}

func clearStatusAfter(id int) tea.Cmd {
	return tea.Tick(statusTTL, func(time.Time) tea.Msg { return clearStatusMsg{id: id} })
}

func (m Model) statusView() string {
	return m.status.style.MaxWidth(m.width).Render(m.status.text)
}
