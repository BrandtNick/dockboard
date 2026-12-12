package containers

import (
	"errors"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/BrandtNick/docker-cli-dashy/internal/docker"
	"github.com/BrandtNick/docker-cli-dashy/internal/docker/dockertest"
)

// pressAndRun presses one key and runs the action command it returns.
func pressAndRun(t *testing.T, m Model, k rune) (Model, tea.Msg) {
	t.Helper()
	next, cmd := m.Update(tea.KeyPressMsg{Code: k, Text: string(k)})
	m = next.(Model)
	if cmd == nil {
		t.Fatalf("key %q returned no command", k)
	}
	return m, cmd()
}

func TestActionsCallDocker(t *testing.T) {
	for _, tc := range []struct {
		key      rune
		call     string
		progress string
		done     string
	}{
		{'s', "start b2", "Starting db…", "✓ Started db"},
		{'x', "stop b2", "Stopping db…", "✓ Stopped db"},
		{'r', "restart b2", "Restarting db…", "✓ Restarted db"},
	} {
		fake := dockertest.New(api, db)
		m := newModel(t, fake)
		m = run(t, m, m.load())
		m = press(m, "j")

		m, msg := pressAndRun(t, m, tc.key)
		if !strings.Contains(screen(m), tc.progress) {
			t.Errorf("%q: status missing %q:\n%s", tc.key, tc.progress, screen(m))
		}
		if !slices.Contains(fake.CallLog(), tc.call) {
			t.Errorf("%q: calls %v, want %q", tc.key, fake.CallLog(), tc.call)
		}
		next, _ := m.Update(msg)
		if !strings.Contains(screen(next.(Model)), tc.done) {
			t.Errorf("%q: status missing %q:\n%s", tc.key, tc.done, screen(next.(Model)))
		}
	}
}

func TestActionErrorShownInStatus(t *testing.T) {
	fake := dockertest.New(api)
	m := newModel(t, fake)
	m = run(t, m, m.load())

	fake.SetErr(errors.New("container is paused"))
	m, msg := pressAndRun(t, m, 'x')
	next, _ := m.Update(msg)
	if want := "✗ Could not stop api: container is paused"; !strings.Contains(screen(next.(Model)), want) {
		t.Fatalf("status missing %q:\n%s", want, screen(next.(Model)))
	}
}

func TestStaleClearKeepsNewerStatus(t *testing.T) {
	m := newModel(t, dockertest.New(api))
	m = run(t, m, m.load())
	old := m.setStatus(m.styles.Success, "first")
	m.setStatus(m.styles.Success, "second")

	next, _ := m.Update(clearStatusMsg{id: old})
	if !strings.Contains(screen(next.(Model)), "second") {
		t.Fatal("clearing an older status removed the newer one")
	}
}

func TestLostConnectionKeepsListAndRecovers(t *testing.T) {
	fake := dockertest.New(api)
	m := newModel(t, fake)
	m = run(t, m, m.load())

	fake.SetErr(errors.New("connection refused"))
	m = run(t, m, m.load())
	out := screen(m)
	if !strings.Contains(out, "api") || !strings.Contains(out, "Lost connection to Docker") {
		t.Fatalf("expected stale list plus error status:\n%s", out)
	}

	fake.SetErr(nil)
	m = run(t, m, m.load())
	if strings.Contains(screen(m), "Lost connection") {
		t.Fatalf("status should clear after reconnecting:\n%s", screen(m))
	}
}

func TestDeleteAsksFirst(t *testing.T) {
	fake := dockertest.New(api, cache)
	m := newModel(t, fake)
	m = run(t, m, m.load())
	m = press(m, "j") // cache, exited

	m = press(m, "d")
	if !m.CapturingInput() || !strings.Contains(screen(m), "Remove cache?") {
		t.Fatalf("expected confirm dialog:\n%s", screen(m))
	}
	m = press(m, "n")
	if m.CapturingInput() || len(fake.CallLog()) != 0 {
		t.Fatalf("cancel should close the dialog without calls, got %v", fake.CallLog())
	}

	m = press(m, "d")
	m, msg := pressAndRun(t, m, 'y')
	if !slices.Equal(fake.CallLog(), []string{"remove c3"}) {
		t.Fatalf("calls %v, want [remove c3]", fake.CallLog())
	}
	next, _ := m.Update(msg)
	if !strings.Contains(screen(next.(Model)), "✓ Removed cache") {
		t.Fatalf("status missing success:\n%s", screen(next.(Model)))
	}
}

func TestDeleteRunningForces(t *testing.T) {
	fake := dockertest.New(api)
	m := newModel(t, fake)
	m = run(t, m, m.load())

	m = press(m, "d")
	if !strings.Contains(screen(m), "api is running") {
		t.Fatalf("dialog should warn the container is running:\n%s", screen(m))
	}
	_, _ = pressAndRun(t, m, 'y')
	if !slices.Equal(fake.CallLog(), []string{"remove --force a1"}) {
		t.Fatalf("calls %v, want [remove --force a1]", fake.CallLog())
	}
}

func TestDeleteTargetsContainerChosenAtPrompt(t *testing.T) {
	fake := dockertest.New(api, cache)
	m := newModel(t, fake)
	m = run(t, m, m.load())
	m = press(m, "jd") // ask about cache

	// A live refresh reorders the list while the dialog is open.
	fake.Items = []docker.Container{cache, api}
	m = run(t, m, m.load())
	m = press(m, "g")

	_, _ = pressAndRun(t, m, 'y')
	if !slices.Equal(fake.CallLog(), []string{"remove c3"}) {
		t.Fatalf("calls %v, want [remove c3]", fake.CallLog())
	}
}

func TestNoActionWithoutSelection(t *testing.T) {
	m := newModel(t, dockertest.New())
	m = run(t, m, m.load())
	if _, cmd := m.Update(tea.KeyPressMsg{Code: 's', Text: "s"}); cmd != nil {
		t.Fatal("start with an empty list should do nothing")
	}
}
