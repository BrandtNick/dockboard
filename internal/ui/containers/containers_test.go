package containers

import (
	"errors"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/BrandtNick/docker-cli-dashy/internal/docker"
	"github.com/BrandtNick/docker-cli-dashy/internal/docker/dockertest"
	"github.com/BrandtNick/docker-cli-dashy/internal/theme"
)

var (
	api   = docker.Container{ID: "a1", Name: "api", Image: "app:1.4", State: "running", Status: "Up 3 hours", Ports: "8080→80"}
	db    = docker.Container{ID: "b2", Name: "db", Image: "postgres:17", State: "running", Status: "Up 3 hours", Ports: "5432"}
	cache = docker.Container{ID: "c3", Name: "cache", Image: "redis:7", State: "exited", Status: "Exited (0) 2 hours ago"}
)

func newModel(t *testing.T, fake *dockertest.Fake) Model {
	t.Helper()
	th, err := theme.Get(theme.Default)
	if err != nil {
		t.Fatal(err)
	}
	m := New(fake, th).SetSize(100, 10).(Model)
	return m
}

// run executes cmd and feeds its message back into the model.
func run(t *testing.T, m Model, cmd tea.Cmd) Model {
	t.Helper()
	if cmd == nil {
		t.Fatal("expected a command")
	}
	next, _ := m.Update(cmd())
	return next.(Model)
}

func press(m Model, keys string) Model {
	for _, r := range keys {
		next, _ := m.Update(tea.KeyPressMsg{Code: r, Text: string(r)})
		m = next.(Model)
	}
	return m
}

func screen(m Model) string { return ansi.Strip(m.View()) }

func TestLoadsAndRendersContainers(t *testing.T) {
	m := newModel(t, dockertest.New(api, db, cache))
	if !strings.Contains(screen(m), "Loading") {
		t.Fatalf("expected loading state, got:\n%s", screen(m))
	}
	m = run(t, m, m.load())
	out := screen(m)
	for _, want := range []string{"NAME", "api", "postgres:17", "● exited", "8080→80"} {
		if !strings.Contains(out, want) {
			t.Errorf("screen missing %q:\n%s", want, out)
		}
	}
}

func TestNavigation(t *testing.T) {
	m := newModel(t, dockertest.New(api, db, cache))
	m = run(t, m, m.load())
	// Sorted by name: api, cache, db.
	m = press(m, "jj")
	if c, _ := m.Selected(); c.ID != db.ID {
		t.Fatalf("after jj selected %q, want db", c.Name)
	}
	m = press(m, "k")
	if c, _ := m.Selected(); c.ID != cache.ID {
		t.Fatalf("after k selected %q, want cache", c.Name)
	}
	m = press(m, "g")
	if c, _ := m.Selected(); c.ID != api.ID {
		t.Fatalf("after g selected %q, want api", c.Name)
	}
}

func TestReloadKeepsSelectionByID(t *testing.T) {
	fake := dockertest.New(api, db, cache)
	m := newModel(t, fake)
	m = run(t, m, m.load())
	m = press(m, "jj") // db, third by name

	// A new container sorts in front of db and moves it down a row.
	aaa := docker.Container{ID: "z9", Name: "aaa", State: "running"}
	fake.Items = []docker.Container{api, db, cache, aaa}
	m = run(t, m, m.load())
	if c, _ := m.Selected(); c.ID != db.ID {
		t.Fatalf("selected %q after the list changed, want db", c.Name)
	}
}

func TestErrorState(t *testing.T) {
	fake := dockertest.New()
	fake.SetErr(errors.New("permission denied"))
	m := newModel(t, fake)
	m = run(t, m, m.load())
	out := screen(m)
	if !strings.Contains(out, "Cannot reach the Docker daemon") || !strings.Contains(out, "permission denied") {
		t.Fatalf("expected error screen, got:\n%s", out)
	}
}

func TestEmptyState(t *testing.T) {
	m := newModel(t, dockertest.New())
	m = run(t, m, m.load())
	if !strings.Contains(screen(m), "No containers yet") {
		t.Fatalf("expected empty state, got:\n%s", screen(m))
	}
}
