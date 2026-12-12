package containers

import (
	"context"
	"fmt"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/BrandtNick/docker-cli-dashy/internal/docker"
	"github.com/BrandtNick/docker-cli-dashy/internal/ui/components"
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

func (m *Model) actOnSelected(verb, progress, done string, fn func(context.Context, string) error) tea.Cmd {
	c, ok := m.Selected()
	if !ok {
		return nil
	}
	return m.act(c, verb, progress, done, fn)
}

// act runs fn against c and reports the outcome in the status line.
func (m *Model) act(c docker.Container, verb, progress, done string, fn func(context.Context, string) error) tea.Cmd {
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

func (m *Model) askDelete() {
	c, ok := m.Selected()
	if !ok {
		return
	}
	m.pendingBulk = nil
	m.pendingDelete = c
	m.forceDelete = c.State == "running" || c.State == "restarting" || c.State == "paused"
	body := "Remove " + c.Name + "? This cannot be undone."
	if m.forceDelete {
		body = c.Name + " is " + c.State + ". It will be killed and removed. This cannot be undone."
	}
	m.confirm.Open("Delete container", body, "delete")
}

func (m *Model) handleConfirm(msg tea.KeyPressMsg) tea.Cmd {
	var res components.ConfirmResult
	m.confirm, res = m.confirm.Update(msg)
	if res != components.ConfirmYes {
		return nil
	}
	if op := m.pendingBulk; op != nil {
		m.pendingBulk = nil
		return m.runBulk(*op)
	}
	client, force := m.client, m.forceDelete
	return m.act(m.pendingDelete, "remove", "Removing", "Removed", func(ctx context.Context, id string) error {
		return client.Remove(ctx, id, force)
	})
}
