package containers

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/BrandtNick/docker-cli-dashy/internal/docker"
	"github.com/BrandtNick/docker-cli-dashy/internal/docker/dockertest"
)

// openStreams runs a syncStats batch: each open command returns at once
// with the fake, and its wait command is returned for the caller to run.
func openStreams(t *testing.T, m Model, cmd tea.Cmd) (Model, map[string]tea.Cmd) {
	t.Helper()
	waits := map[string]tea.Cmd{}
	if cmd == nil {
		return m, waits
	}
	msgs := []tea.Msg{cmd()}
	if batch, ok := msgs[0].(tea.BatchMsg); ok {
		msgs = msgs[:0]
		for _, c := range batch {
			if c != nil {
				msgs = append(msgs, c())
			}
		}
	}
	for _, msg := range msgs {
		opened, ok := msg.(statsOpenedMsg)
		if !ok {
			t.Fatalf("expected statsOpenedMsg, got %T", msg)
		}
		next, wait := m.Update(opened)
		m = next.(Model)
		waits[opened.id] = wait
	}
	return m, waits
}

func loaded(t *testing.T, fake *dockertest.Fake) (Model, tea.Cmd) {
	t.Helper()
	m := newModel(t, fake)
	next, cmd := m.Update(m.load()())
	return next.(Model), cmd
}

func TestStatsOnlyForRunningContainers(t *testing.T) {
	fake := dockertest.New(api, db, cache)
	m, cmd := loaded(t, fake)
	if cmd == nil {
		t.Fatal("expected stats to open after load")
	}
	_, waits := openStreams(t, m, cmd)
	opened := fake.StatsOpened()
	slices.Sort(opened)
	if !slices.Equal(opened, []string{"a1", "b2"}) {
		t.Fatalf("stats opened for %v, want running a1 and b2 only", opened)
	}
	if len(waits) != 2 {
		t.Fatalf("got %d waits, want 2", len(waits))
	}
}

func TestSampleUpdatesCells(t *testing.T) {
	fake := dockertest.New(api)
	feed := make(chan docker.Stats, 1)
	fake.StatsFeeds["a1"] = feed
	m, cmd := loaded(t, fake)
	m, waits := openStreams(t, m, cmd)

	if !strings.Contains(screen(m), "-") {
		t.Fatalf("expected placeholders before the first sample:\n%s", screen(m))
	}
	feed <- docker.Stats{CPUPercent: 42, MemUsage: 210 << 20}
	next, _ := m.Update(waits["a1"]())
	out := screen(next.(Model))
	if !strings.Contains(out, "42%") || !strings.Contains(out, "210M") {
		t.Fatalf("cells missing 42%% and 210M:\n%s", out)
	}
}

func TestStaleStreamMessagesIgnored(t *testing.T) {
	fake := dockertest.New(api)
	m, cmd := loaded(t, fake)
	m, _ = openStreams(t, m, cmd)
	gen := m.streams["a1"].gen

	next, _ := m.Update(statsSampleMsg{id: "a1", gen: gen - 1, stats: docker.Stats{CPUPercent: 99}})
	if m.streams["a1"].cpu.Len() != 0 {
		t.Fatal("sample from an old stream was recorded")
	}
	next, _ = next.(Model).Update(statsEndedMsg{id: "a1", gen: gen - 1})
	if _, ok := next.(Model).streams["a1"]; !ok {
		t.Fatal("end of an old stream removed the current one")
	}
}

func TestStreamStopsWhenContainerGoes(t *testing.T) {
	fake := dockertest.New(api, db)
	m, cmd := loaded(t, fake)
	m, _ = openStreams(t, m, cmd)

	stopped := db
	stopped.State = "exited"
	fake.Items = []docker.Container{api, stopped}
	next, _ := m.Update(m.load()())
	m = next.(Model)
	if _, ok := m.streams["b2"]; ok {
		t.Fatal("stream for a stopped container should be cancelled")
	}
	if _, ok := m.streams["a1"]; !ok {
		t.Fatal("stream for a running container should stay open")
	}
}

func TestStreamEndAllowsReopen(t *testing.T) {
	fake := dockertest.New(api)
	m, cmd := loaded(t, fake)
	m, waits := openStreams(t, m, cmd) // no feed for a1: the stream ends at once

	next, _ := m.Update(waits["a1"]())
	m = next.(Model)
	if _, ok := m.streams["a1"]; ok {
		t.Fatal("ended stream should be removed")
	}
	if _, cmd = m.Update(m.load()()); cmd == nil {
		t.Fatal("next reload should reopen the stream")
	}
}

func TestStreamsCapped(t *testing.T) {
	var items []docker.Container
	for i := range 30 {
		items = append(items, docker.Container{ID: fmt.Sprintf("id%02d", i), Name: fmt.Sprintf("c%02d", i), State: "running"})
	}
	fake := dockertest.New(items...)
	m := newModel(t, fake).SetSize(120, 40).(Model)
	next, cmd := m.Update(m.load()())
	_, _ = openStreams(t, next.(Model), cmd)
	if n := len(fake.StatsOpened()); n != maxStreams {
		t.Fatalf("opened %d streams, want cap of %d", n, maxStreams)
	}
}

func TestFilterStopsHiddenStreams(t *testing.T) {
	fake := dockertest.New(api, db)
	m, cmd := loaded(t, fake)
	m, _ = openStreams(t, m, cmd)

	m = press(m, "/db")
	if _, ok := m.streams["a1"]; ok {
		t.Fatal("filtering api out should stop its stream")
	}
}
