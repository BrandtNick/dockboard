package containers

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/BrandtNick/docker-cli-dashy/internal/docker"
	"github.com/BrandtNick/docker-cli-dashy/internal/docker/dockertest"
	"github.com/BrandtNick/docker-cli-dashy/internal/theme"
)

var escKey = tea.KeyPressMsg{Code: tea.KeyEscape}

func update(m Model, msg tea.Msg) (Model, tea.Cmd) {
	next, cmd := m.Update(msg)
	return next.(Model), cmd
}

func TestLogsOpenAndClose(t *testing.T) {
	fake := dockertest.New(api, db)
	m, _ := loaded(t, fake)
	m = press(m, "j") // db

	m = press(m, "l")
	if !m.logsOpen || !strings.Contains(screen(m), "Logs › db") {
		t.Fatalf("l should open db's logs:\n%s", screen(m))
	}
	if got := m.ShortHelp()[0].Help().Desc; got != "back" {
		t.Fatalf("help should show the viewer's keys, first is %q", got)
	}

	m, _ = update(m, escKey)
	if m.logsOpen || !strings.Contains(screen(m), "NAME") {
		t.Fatalf("esc should return to the list:\n%s", screen(m))
	}
}

func TestLogsShowStreamedLines(t *testing.T) {
	fake := dockertest.New(api)
	feed := make(chan docker.LogLine, 1)
	fake.LogFeeds["a1"] = feed
	m, _ := loaded(t, fake)

	m, cmd := update(m, tea.KeyPressMsg{Code: 'l', Text: "l"})
	// openLogs may batch the log stream opening with a stats sync; tea.Batch
	// collapses to the single command when the sync has nothing to do.
	msgs := []tea.Msg{cmd()}
	if batch, ok := msgs[0].(tea.BatchMsg); ok {
		msgs = msgs[:0]
		for _, c := range batch {
			if c != nil {
				msgs = append(msgs, c())
			}
		}
	}
	var wait tea.Cmd
	for _, msg := range msgs {
		m, wait = update(m, msg)
	}
	if wait == nil {
		t.Fatal("expected the viewer to wait for lines")
	}
	feed <- docker.LogLine{Text: "server started"}
	m, _ = update(m, wait())
	if !strings.Contains(screen(m), "server started") {
		t.Fatalf("log line not shown:\n%s", screen(m))
	}
}

// Regression: the page once opened the viewer with an empty theme, so logs
// had no colors and search matches were not highlighted.
func TestLogSearchHighlightedThroughPage(t *testing.T) {
	fake := dockertest.New(api)
	feed := make(chan docker.LogLine, 1)
	fake.LogFeeds["a1"] = feed
	feed <- docker.LogLine{Text: "GET /health 200"}
	m, _ := loaded(t, fake)

	m, cmd := update(m, tea.KeyPressMsg{Code: 'l', Text: "l"})
	m, wait := update(m, cmd())
	m, _ = update(m, wait())
	m = press(m, "/health")

	th, _ := theme.Get(theme.Default)
	if want := th.Styles.SearchHit.Render("health"); !strings.Contains(m.View(), want) {
		t.Fatalf("match is not highlighted with the theme's search style:\n%q", m.View())
	}
}

func TestLogsSwallowListKeys(t *testing.T) {
	fake := dockertest.New(api)
	m, _ := loaded(t, fake)
	m = press(m, "lsxrd")
	if len(fake.CallLog()) != 0 {
		t.Fatalf("keys in the log viewer ran actions: %v", fake.CallLog())
	}
	if m.confirm.IsOpen() {
		t.Fatal("d in the log viewer opened the delete dialog")
	}
}

func TestEscClearsLogSearchBeforeClosing(t *testing.T) {
	m, _ := loaded(t, dockertest.New(api))
	m = press(m, "l/x")
	if !m.CapturingInput() {
		t.Fatal("log search box should capture input")
	}
	m, _ = update(m, tea.KeyPressMsg{Code: tea.KeyEnter})
	m, _ = update(m, escKey)
	if !m.logsOpen {
		t.Fatal("first esc should only clear the search")
	}
	m, _ = update(m, escKey)
	if m.logsOpen {
		t.Fatal("second esc should close the viewer")
	}
}

func TestStatsPauseWhileLogsOpen(t *testing.T) {
	m, cmd := loaded(t, dockertest.New(api))
	m, _ = openStreams(t, m, cmd)
	m = press(m, "l")
	if len(m.streams) != 0 {
		t.Fatal("stats should stop while the list is hidden")
	}
	if _, cmd = update(m, escKey); cmd == nil {
		t.Fatal("closing the viewer should restart stats")
	}
}

func TestLogsViewFillsPage(t *testing.T) {
	m, _ := loaded(t, dockertest.New(api))
	m = sized(press(m, "l"), 90, 20)
	v := m.View()
	if h := lipgloss.Height(v); h != 20 {
		t.Fatalf("log view is %d tall, want 20", h)
	}
}
