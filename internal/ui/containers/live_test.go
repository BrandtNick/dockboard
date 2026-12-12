package containers

import (
	"testing"

	"github.com/BrandtNick/docker-cli-dashy/internal/docker"
	"github.com/BrandtNick/docker-cli-dashy/internal/docker/dockertest"
)

func TestEventTriggersDebouncedReload(t *testing.T) {
	fake := dockertest.New(api)
	m := newModel(t, fake)
	m = run(t, m, m.load())
	m = run(t, m, m.startStream())

	fake.Items = []docker.Container{api, db}
	fake.EventFeeds["container"] <- docker.Event{Action: "start", ID: db.ID}
	fake.EventFeeds["container"] <- docker.Event{Action: "attach", ID: db.ID}

	// First event schedules one refresh; the second is absorbed.
	m = run(t, m, waitForEvent(m.events, m.errc))
	if !m.refreshPending {
		t.Fatal("expected a pending refresh after the first event")
	}
	next, cmd := m.Update(eventMsg{})
	m = next.(Model)
	if cmd == nil {
		t.Fatal("expected the stream wait to continue")
	}
	if _, ok := cmd().(eventMsg); !ok {
		t.Fatal("second event should only re-arm the wait, not schedule another refresh")
	}

	next, cmd = m.Update(refreshMsg{})
	m = run(t, next.(Model), cmd)
	if m.refreshPending {
		t.Fatal("refresh should clear the pending flag")
	}
	if m.table.Len() != 2 {
		t.Fatalf("table has %d rows after refresh, want 2", m.table.Len())
	}
}

func TestStreamEndSchedulesReconnect(t *testing.T) {
	fake := dockertest.New(api)
	m := newModel(t, fake)
	m = run(t, m, m.startStream())

	close(fake.EventFeeds["container"])
	msg := waitForEvent(m.events, m.errc)()
	if _, ok := msg.(streamEndedMsg); !ok {
		t.Fatalf("got %T, want streamEndedMsg", msg)
	}
	_, cmd := m.Update(msg)
	if cmd == nil {
		t.Fatal("expected a reconnect timer")
	}
}
