package containers

import (
	"context"
	"fmt"
	"strings"
	"sync"

	tea "charm.land/bubbletea/v2"

	"github.com/BrandtNick/docker-cli-dashy/internal/docker"
)

const (
	bulkParallel = 8
	bulkListMax  = 6 // names shown in the dialog before "and N more"
)

// bulkOp is one action applied to many containers.
type bulkOp struct {
	verb     string // "stop", for errors
	progress string // "Stopping"
	done     string // "Stopped"
	targets  []docker.Container
	run      func(ctx context.Context, c docker.Client, id string) error
}

type bulkDoneMsg struct {
	op       bulkOp
	failures []string // "name: error"
}

func (m *Model) bulkStart() *bulkOp {
	return &bulkOp{verb: "start", progress: "Starting", done: "Started",
		run: func(ctx context.Context, c docker.Client, id string) error { return c.Start(ctx, id) }}
}

func (m *Model) bulkStop() *bulkOp {
	return &bulkOp{verb: "stop", progress: "Stopping", done: "Stopped",
		targets: m.shownWhere(isRunning),
		run:     func(ctx context.Context, c docker.Client, id string) error { return c.Stop(ctx, id) }}
}

func (m *Model) bulkRestart() *bulkOp {
	return &bulkOp{verb: "restart", progress: "Restarting", done: "Restarted",
		targets: m.shownWhere(isRunning),
		run:     func(ctx context.Context, c docker.Client, id string) error { return c.Restart(ctx, id) }}
}

func (m *Model) bulkRemoveStopped() *bulkOp {
	return &bulkOp{verb: "remove", progress: "Removing", done: "Removed",
		targets: m.shownWhere(func(c docker.Container) bool { return !isRunning(c) && c.State != "paused" && c.State != "restarting" }),
		run:     func(ctx context.Context, c docker.Client, id string) error { return c.Remove(ctx, id, false) }}
}

func isRunning(c docker.Container) bool { return c.State == "running" }

// shownWhere returns the listed containers (after the filter) that match.
func (m Model) shownWhere(match func(docker.Container) bool) []docker.Container {
	var out []docker.Container
	for _, c := range m.items {
		if match(c) {
			out = append(out, c)
		}
	}
	return out
}

// askBulk opens the confirm dialog for op, naming its targets.
func (m *Model) askBulk(op *bulkOp, state string) { m.askBulkIn(op, state, "") }

// askBulkIn is askBulk for the containers of one Compose project.
func (m *Model) askBulkIn(op *bulkOp, state, project string) {
	scope := m.filterNote()
	if project != "" {
		scope = " in " + project
	}
	if len(op.targets) == 0 {
		m.setStatus(m.styles.Muted, "No "+state+" containers"+scope)
		return
	}
	names := make([]string, 0, bulkListMax)
	for i, c := range op.targets {
		if i == bulkListMax {
			names = append(names, fmt.Sprintf("and %d more", len(op.targets)-bulkListMax))
			break
		}
		names = append(names, c.Name)
	}
	n := len(op.targets)
	title := fmt.Sprintf("%s %d %s %s", capitalize(op.verb), n, state, plural(n, "container"))
	if project != "" {
		title += " in " + project
	}
	body := strings.Join(names, ", ") + m.filterNote() + "."
	if op.verb == "remove" {
		body += " This cannot be undone."
	}
	m.pendingBulk = op
	m.confirm.Open(title, body, op.verb+" all")
}

// filterNote says the action is limited to the filtered list.
func (m Model) filterNote() string {
	if m.filterQuery() != "" {
		return " (only those matching /" + m.filter.Value() + ")"
	}
	return ""
}

func (m *Model) runBulk(op bulkOp) tea.Cmd {
	n := len(op.targets)
	m.setStatus(m.styles.Muted, fmt.Sprintf("%s %d %s…", op.progress, n, plural(n, "container")))
	client := m.client
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), callTimeout*3)
		defer cancel()
		var (
			mu       sync.Mutex
			failures []string
			wg       sync.WaitGroup
			sem      = make(chan struct{}, bulkParallel)
		)
		for _, c := range op.targets {
			wg.Add(1)
			sem <- struct{}{}
			go func() {
				defer func() { <-sem; wg.Done() }()
				if err := op.run(ctx, client, c.ID); err != nil {
					mu.Lock()
					failures = append(failures, c.Name+": "+err.Error())
					mu.Unlock()
				}
			}()
		}
		wg.Wait()
		return bulkDoneMsg{op: op, failures: failures}
	}
}

func (m *Model) handleBulkDone(msg bulkDoneMsg) tea.Cmd {
	n := len(msg.op.targets)
	var id int
	if len(msg.failures) == 0 {
		id = m.setStatus(m.styles.Success, fmt.Sprintf("✓ %s %d %s", msg.op.done, n, plural(n, "container")))
	} else {
		id = m.setStatus(m.styles.Error, fmt.Sprintf("✗ %s %d of %d; %s",
			msg.op.done, n-len(msg.failures), n, strings.Join(msg.failures, "; ")))
	}
	return tea.Batch(m.load(), clearStatusAfter(id))
}

func plural(n int, noun string) string {
	if n == 1 {
		return noun
	}
	return noun + "s"
}

func capitalize(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}
