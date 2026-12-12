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

func confirm(t *testing.T, m Model) Model {
	t.Helper()
	m, cmd := update(m, tea.KeyPressMsg{Code: 'y', Text: "y"})
	if cmd == nil {
		t.Fatal("confirming should start the bulk action")
	}
	m, _ = update(m, cmd())
	return m
}

func sortedCalls(f *dockertest.Fake) []string {
	c := f.CallLog()
	slices.Sort(c)
	return c
}

func TestStopAllRunning(t *testing.T) {
	f := dockertest.New(api, db, cache)
	m, _ := loaded(t, f)
	m = press(m, "X")
	if out := screen(m); !strings.Contains(out, "Stop 2 running containers") || !strings.Contains(out, "api, db") {
		t.Fatalf("dialog should name the running containers:\n%s", out)
	}
	m = confirm(t, m)
	if got := sortedCalls(f); !slices.Equal(got, []string{"stop a1", "stop b2"}) {
		t.Fatalf("calls %v", got)
	}
	if !strings.Contains(screen(m), "✓ Stopped 2 containers") {
		t.Fatalf("status:\n%s", screen(m))
	}
}

func TestBulkRespectsFilter(t *testing.T) {
	f := dockertest.New(api, db, cache)
	m, _ := loaded(t, f)
	m = press(m, "/db")
	m, _ = update(m, tea.KeyPressMsg{Code: tea.KeyEnter})
	m = press(m, "R")
	if out := screen(m); !strings.Contains(out, "Restart 1 running container") || !strings.Contains(out, "matching /db") {
		t.Fatalf("dialog should be limited to the filter and say so:\n%s", out)
	}
	confirm(t, m)
	if got := f.CallLog(); !slices.Equal(got, []string{"restart b2"}) {
		t.Fatalf("calls %v, want only db", got)
	}
}

func TestRemoveStoppedOnlyStopped(t *testing.T) {
	f := dockertest.New(api, db, cache)
	m, _ := loaded(t, f)
	m = press(m, "D")
	if out := screen(m); !strings.Contains(out, "Remove 1 stopped container") || !strings.Contains(out, "cannot be undone") {
		t.Fatalf("dialog:\n%s", screen(m))
	}
	confirm(t, m)
	if got := f.CallLog(); !slices.Equal(got, []string{"remove c3"}) {
		t.Fatalf("calls %v, want only the exited container", got)
	}
}

func TestBulkReportsFailures(t *testing.T) {
	f := dockertest.New(api, db)
	m, _ := loaded(t, f)
	m = press(m, "X")
	f.SetErr(errors.New("permission denied"))
	m = confirm(t, m)
	if out := screen(m); !strings.Contains(out, "✗ Stopped 0 of 2") || !strings.Contains(out, "permission denied") {
		t.Fatalf("status should report failures:\n%s", out)
	}
}

func TestBulkWithNothingToDo(t *testing.T) {
	m, _ := loaded(t, dockertest.New(cache))
	m = press(m, "X")
	if m.confirm.IsOpen() || !strings.Contains(screen(m), "No running containers") {
		t.Fatalf("expected a notice, not a dialog:\n%s", screen(m))
	}
}

func TestBulkListsAtMostSixNames(t *testing.T) {
	var items []docker.Container
	for _, n := range []string{"a", "b", "c", "d", "e", "f", "g", "h"} {
		items = append(items, docker.Container{ID: n, Name: "svc-" + n, State: "running"})
	}
	m, _ := loaded(t, dockertest.New(items...))
	m = sized(press(m, "X"), 120, 30)
	// svc-g still shows in the list behind the dialog, so check the dialog text.
	if out := screen(m); !strings.Contains(out, "svc-f,") || !strings.Contains(out, "and 2 more.") {
		t.Fatalf("dialog should list six names and summarize the rest:\n%s", out)
	}
}

func TestSingleDeleteAfterCancelledBulk(t *testing.T) {
	f := dockertest.New(api, cache)
	m, _ := loaded(t, f)
	m = press(m, "Xn") // open and cancel a bulk stop
	m = press(m, "jd") // delete cache
	confirm(t, m)
	if got := f.CallLog(); !slices.Equal(got, []string{"remove c3"}) {
		t.Fatalf("calls %v; a cancelled bulk action must not run later", got)
	}
}
