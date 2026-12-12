package containers

import (
	"context"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/BrandtNick/docker-cli-dashy/internal/docker"
)

const (
	// debounce groups the burst of events a single action produces
	// (create, attach, start, ...) into one reload.
	debounce       = 200 * time.Millisecond
	fallbackPeriod = 5 * time.Second
	reconnectDelay = 2 * time.Second
)

type (
	streamStartedMsg struct {
		events <-chan docker.Event
		errc   <-chan error
	}
	eventMsg        struct{}
	streamEndedMsg  struct{ err error }
	reconnectMsg    struct{}
	refreshMsg      struct{}
	fallbackTickMsg struct{}
)

// startStream subscribes to container events. The stream lives for the rest
// of the program, so it is not tied to a cancellable context.
func (m Model) startStream() tea.Cmd {
	return func() tea.Msg {
		events, errc := m.client.Events(context.Background(), "container")
		return streamStartedMsg{events: events, errc: errc}
	}
}

func waitForEvent(events <-chan docker.Event, errc <-chan error) tea.Cmd {
	return func() tea.Msg {
		select {
		case _, ok := <-events:
			if !ok {
				return streamEndedMsg{}
			}
			return eventMsg{}
		case err := <-errc:
			return streamEndedMsg{err: err}
		}
	}
}

func fallbackTick() tea.Cmd {
	return tea.Tick(fallbackPeriod, func(time.Time) tea.Msg { return fallbackTickMsg{} })
}

// updateLive handles the messages that keep the list current. The second
// result is false when msg is not one of them.
func (m Model) updateLive(msg tea.Msg) (Model, tea.Cmd, bool) {
	switch msg := msg.(type) {
	case streamStartedMsg:
		m.events, m.errc = msg.events, msg.errc
		return m, waitForEvent(m.events, m.errc), true
	case eventMsg:
		wait := waitForEvent(m.events, m.errc)
		if m.refreshPending {
			return m, wait, true
		}
		m.refreshPending = true
		return m, tea.Batch(wait, tea.Tick(debounce, func(time.Time) tea.Msg { return refreshMsg{} })), true
	case refreshMsg:
		m.refreshPending = false
		return m, m.load(), true
	case streamEndedMsg:
		return m, tea.Tick(reconnectDelay, func(time.Time) tea.Msg { return reconnectMsg{} }), true
	case reconnectMsg:
		return m, tea.Batch(m.startStream(), m.load()), true
	case fallbackTickMsg:
		return m, tea.Batch(m.load(), fallbackTick()), true
	}
	return m, nil, false
}
