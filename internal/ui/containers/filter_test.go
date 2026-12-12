package containers

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/BrandtNick/docker-cli-dashy/internal/docker"
	"github.com/BrandtNick/docker-cli-dashy/internal/docker/dockertest"
)

func names(m Model) []string {
	var out []string
	for _, c := range m.items {
		out = append(out, c.Name)
	}
	return out
}

func typeKeys(m Model, keys ...tea.KeyPressMsg) Model {
	for _, k := range keys {
		next, _ := m.Update(k)
		m = next.(Model)
	}
	return m
}

var (
	enter = tea.KeyPressMsg{Code: tea.KeyEnter}
	esc   = tea.KeyPressMsg{Code: tea.KeyEscape}
)

func TestFilterByNameOrImage(t *testing.T) {
	m := newModel(t, dockertest.New(api, db, cache))
	m = run(t, m, m.load())

	m = press(m, "/po") // matches db's image postgres:17
	if !m.CapturingInput() {
		t.Fatal("filter input should capture keys")
	}
	if got := names(m); len(got) != 1 || got[0] != "db" {
		t.Fatalf("filter 'po' shows %v, want [db]", got)
	}

	m = typeKeys(m, enter)
	if m.CapturingInput() {
		t.Fatal("enter should close the input")
	}
	if got := names(m); len(got) != 1 {
		t.Fatalf("enter should keep the filter, shows %v", got)
	}
	if !strings.Contains(screen(m), "/ po · esc to clear") {
		t.Fatalf("expected active-filter reminder:\n%s", screen(m))
	}

	m = typeKeys(m, esc)
	if got := names(m); len(got) != 3 {
		t.Fatalf("esc should clear the filter, shows %v", got)
	}
}

func TestFilterCapturesQuitAndActionKeys(t *testing.T) {
	fake := dockertest.New(api, db)
	m := newModel(t, fake)
	m = run(t, m, m.load())

	m = press(m, "/sxq")
	if len(fake.CallLog()) != 0 {
		t.Fatalf("typing in the filter ran actions: %v", fake.CallLog())
	}
	if m.filter.Value() != "sxq" {
		t.Fatalf("filter value %q, want sxq", m.filter.Value())
	}
}

func TestFilterSurvivesReload(t *testing.T) {
	fake := dockertest.New(api, db)
	m := newModel(t, fake)
	m = run(t, m, m.load())
	m = typeKeys(press(m, "/ca"), enter)

	fake.Items = []docker.Container{api, db, cache}
	m = run(t, m, m.load())
	if got := names(m); len(got) != 1 || got[0] != "cache" {
		t.Fatalf("after reload filter shows %v, want [cache]", got)
	}
}

func TestFilterNoMatch(t *testing.T) {
	m := newModel(t, dockertest.New(api))
	m = run(t, m, m.load())
	m = press(m, "/zzz")
	if !strings.Contains(screen(m), `No containers match "zzz"`) {
		t.Fatalf("expected no-match message:\n%s", screen(m))
	}
	if _, cmd := typeKeys(m, enter).Update(tea.KeyPressMsg{Code: 'x', Text: "x"}); cmd != nil {
		t.Fatal("actions should do nothing when the filter hides everything")
	}
}
