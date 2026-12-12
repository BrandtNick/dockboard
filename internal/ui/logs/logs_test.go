package logs

import (
	"fmt"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/BrandtNick/docker-cli-dashy/internal/docker"
	"github.com/BrandtNick/docker-cli-dashy/internal/docker/dockertest"
	"github.com/BrandtNick/docker-cli-dashy/internal/theme"
)

var api = docker.Container{ID: "a1", Name: "api", State: "running"}

type harness struct {
	t        *testing.T
	m        Model
	feed     chan docker.LogLine
	wait     tea.Cmd
	sent     int
	received int
}

// open starts a viewer at 60x10 (8 log rows) on a fake feed.
func open(t *testing.T) *harness {
	t.Helper()
	th, err := theme.Get(theme.Default)
	if err != nil {
		t.Fatal(err)
	}
	fake := dockertest.New(api)
	feed := make(chan docker.LogLine, maxBatch*2)
	fake.LogFeeds["a1"] = feed
	m, cmd := New(fake, th, api)
	m.SetSize(60, 10)
	t.Cleanup(m.Close)
	h := &harness{t: t, m: m, feed: feed}
	h.m, h.wait = h.m.Update(cmd())
	return h
}

// send pushes lines through the feed and delivers them.
func (h *harness) send(texts ...string) {
	h.t.Helper()
	lines := make([]docker.LogLine, len(texts))
	for i, s := range texts {
		lines[i] = docker.LogLine{Time: time.Date(2026, 12, 12, 21, 0, i, 0, time.UTC), Text: s}
	}
	h.sendLines(lines...)
}

// sendLines runs the viewer's wait command until every line sent so far has
// arrived. The fake relays one line at a time, so this can take several
// batches.
func (h *harness) sendLines(lines ...docker.LogLine) {
	h.t.Helper()
	for _, l := range lines {
		h.feed <- l
	}
	h.sent += len(lines)
	for h.received < h.sent {
		msg := h.wait()
		lm, ok := msg.(linesMsg)
		if !ok {
			h.t.Fatalf("expected lines, got %T", msg)
		}
		h.received += len(lm.lines)
		h.m, h.wait = h.m.Update(msg)
	}
}

func (h *harness) keys(ks ...tea.KeyPressMsg) {
	for _, k := range ks {
		h.m, _ = h.m.Update(k)
	}
}

func (h *harness) typeText(s string) {
	for _, r := range s {
		h.keys(tea.KeyPressMsg{Code: r, Text: string(r)})
	}
}

func (h *harness) screen() string { return ansi.Strip(h.m.View()) }

var (
	enter = tea.KeyPressMsg{Code: tea.KeyEnter}
	esc   = tea.KeyPressMsg{Code: tea.KeyEscape}
	up    = tea.KeyPressMsg{Code: tea.KeyUp}
)

func numbered(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = fmt.Sprintf("line %03d", i)
	}
	return out
}

func TestShowsLinesAndFollows(t *testing.T) {
	h := open(t)
	h.send(numbered(30)...)
	out := h.screen()
	if !strings.Contains(out, "line 029") || strings.Contains(out, "line 000") {
		t.Fatalf("following should show the newest lines:\n%s", out)
	}
	if !strings.Contains(out, "● following") || !strings.Contains(out, "30 lines") {
		t.Fatalf("title/status missing:\n%s", out)
	}
}

func TestScrollUpPausesFollow(t *testing.T) {
	h := open(t)
	h.send(numbered(30)...)
	h.keys(up)
	if h.m.follow {
		t.Fatal("scrolling up should pause follow")
	}
	h.send("new line")
	if strings.Contains(h.screen(), "new line") {
		t.Fatal("paused view should not jump to new lines")
	}
	h.keys(tea.KeyPressMsg{Code: 'G', Text: "G"})
	if !h.m.follow || !strings.Contains(h.screen(), "new line") {
		t.Fatalf("G should resume follow:\n%s", h.screen())
	}
}

func TestFollowKeyToggles(t *testing.T) {
	h := open(t)
	h.send(numbered(30)...)
	h.keys(tea.KeyPressMsg{Code: 'f', Text: "f"})
	if h.m.follow || !strings.Contains(h.screen(), "○ paused") {
		t.Fatalf("f should pause:\n%s", h.screen())
	}
	h.keys(tea.KeyPressMsg{Code: 'f', Text: "f"})
	if !h.m.follow {
		t.Fatal("second f should resume")
	}
}

func TestTimestampsToggle(t *testing.T) {
	h := open(t)
	h.send("hello")
	stamp := time.Date(2026, 12, 12, 21, 0, 0, 0, time.UTC).Local().Format(timeLayout)
	if !strings.Contains(h.screen(), stamp+" hello") {
		t.Fatalf("expected timestamp %q:\n%s", stamp, h.screen())
	}
	h.keys(tea.KeyPressMsg{Code: 't', Text: "t"})
	if strings.Contains(h.screen(), stamp) {
		t.Fatalf("t should hide timestamps:\n%s", h.screen())
	}
}

func TestStderrMarkedAndColorsStripped(t *testing.T) {
	h := open(t)
	h.sendLines(docker.LogLine{Stderr: true, Text: "\x1b[31mboom\x1b[0m\tdone"})
	out := h.screen()
	if !strings.Contains(out, "▌") || !strings.Contains(out, "boom    done") {
		t.Fatalf("expected stderr marker, stripped colors and expanded tab:\n%s", out)
	}
}

func TestKeepsAtMostMaxLines(t *testing.T) {
	h := open(t)
	for range 6 {
		h.send(numbered(maxBatch)...)
	}
	if len(h.m.lines) != maxLines || len(h.m.rendered) != maxLines {
		t.Fatalf("kept %d lines / %d rendered, want %d", len(h.m.lines), len(h.m.rendered), maxLines)
	}
}

func TestStreamEndShown(t *testing.T) {
	h := open(t)
	h.send("bye")
	close(h.feed)
	h.m, _ = h.m.Update(h.wait())
	if !h.m.ended || !strings.Contains(h.screen(), "● stream ended") {
		t.Fatalf("expected ended state:\n%s", h.screen())
	}
}

func TestOldSessionIgnored(t *testing.T) {
	h := open(t)
	h.m, _ = h.m.Update(linesMsg{session: h.m.session - 1, lines: []docker.LogLine{{Text: "stale"}}})
	if len(h.m.lines) != 0 {
		t.Fatal("lines from an older viewer were shown")
	}
}

func TestViewExactSize(t *testing.T) {
	h := open(t)
	h.send(numbered(3)...)
	h.send(strings.Repeat("x", 200))
	for _, state := range []string{"plain", "wrap", "searching"} {
		switch state {
		case "wrap":
			h.keys(tea.KeyPressMsg{Code: 'w', Text: "w"})
		case "searching":
			h.keys(tea.KeyPressMsg{Code: '/', Text: "/"})
		}
		v := h.m.View()
		if w, ht := lipgloss.Width(v), lipgloss.Height(v); w > 60 || ht != 10 {
			t.Errorf("%s: view is %dx%d, want at most 60 wide and 10 tall", state, w, ht)
		}
	}
}
