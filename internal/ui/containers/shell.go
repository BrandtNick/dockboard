package containers

import (
	"errors"
	"os/exec"

	tea "charm.land/bubbletea/v2"
)

// Exit codes from `docker exec` when the command cannot run.
const (
	exitCannotExecute = 126
	exitNotFound      = 127
)

type shellDoneMsg struct {
	name string
	err  error
}

// shellCommand prefers bash and falls back to sh.
func shellCommand(id string) *exec.Cmd {
	return exec.Command("docker", "exec", "-it", id,
		"sh", "-c", "if command -v bash >/dev/null 2>&1; then exec bash; else exec sh; fi")
}

func (m *Model) openShell() tea.Cmd {
	c, ok := m.Selected()
	if !ok {
		return nil
	}
	if c.State != "running" {
		id := m.setStatus(m.styles.Error, "✗ "+c.Name+" is not running")
		return clearStatusAfter(id)
	}
	if _, err := exec.LookPath("docker"); err != nil {
		id := m.setStatus(m.styles.Error, "✗ The docker CLI is needed for shells but is not on PATH")
		return clearStatusAfter(id)
	}
	return tea.ExecProcess(shellCommand(c.ID), func(err error) tea.Msg {
		return shellDoneMsg{name: c.Name, err: err}
	})
}

// handleShellDone reports only failures to start a shell. A shell that the
// user leaves with a non-zero status is not an error.
func (m *Model) handleShellDone(msg shellDoneMsg) tea.Cmd {
	if msg.err == nil {
		return m.load()
	}
	var text string
	var exitErr *exec.ExitError
	switch {
	case errors.As(msg.err, &exitErr) && (exitErr.ExitCode() == exitNotFound || exitErr.ExitCode() == exitCannotExecute):
		text = "✗ No shell found in " + msg.name
	case errors.As(msg.err, &exitErr):
		return m.load()
	default:
		text = "✗ Could not open a shell in " + msg.name + ": " + msg.err.Error()
	}
	id := m.setStatus(m.styles.Error, text)
	return tea.Batch(m.load(), clearStatusAfter(id))
}
