package ui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/BrandtNick/docker-cli-dashy/internal/theme"
)

func newTestApp(t *testing.T) App {
	t.Helper()
	th, err := theme.Get(theme.Default)
	if err != nil {
		t.Fatal(err)
	}
	return NewApp(th)
}

func press(a App, k tea.KeyPressMsg) (App, tea.Cmd) {
	m, cmd := a.Update(k)
	return m.(App), cmd
}

func TestQuitKeys(t *testing.T) {
	for _, k := range []tea.KeyPressMsg{
		{Code: 'q', Text: "q"},
		{Code: 'c', Mod: tea.ModCtrl},
	} {
		_, cmd := press(newTestApp(t), k)
		if cmd == nil {
			t.Fatalf("%q: expected a quit command, got nil", k.String())
		}
		if _, ok := cmd().(tea.QuitMsg); !ok {
			t.Fatalf("%q: expected tea.QuitMsg", k.String())
		}
	}
}

func TestHelpToggle(t *testing.T) {
	a, _ := press(newTestApp(t), tea.KeyPressMsg{Code: '?', Text: "?"})
	if !a.help.ShowAll {
		t.Fatal("expected full help after ?")
	}
	a, _ = press(a, tea.KeyPressMsg{Code: '?', Text: "?"})
	if a.help.ShowAll {
		t.Fatal("expected short help after second ?")
	}
}

func TestTabCycling(t *testing.T) {
	a := newTestApp(t)
	n := len(a.pages)
	for i := 1; i <= n; i++ {
		a, _ = press(a, tea.KeyPressMsg{Code: tea.KeyTab})
		if want := i % n; a.active != want {
			t.Fatalf("after %d tabs: active = %d, want %d", i, a.active, want)
		}
	}
	a, _ = press(a, tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift})
	if a.active != n-1 {
		t.Fatalf("shift+tab from first tab: active = %d, want %d", a.active, n-1)
	}
}

func TestJumpToTab(t *testing.T) {
	a := newTestApp(t)
	for i, r := range "4213" {
		a, _ = press(a, tea.KeyPressMsg{Code: r, Text: string(r)})
		if want := int(r - '1'); a.active != want {
			t.Fatalf("step %d: key %q gave active = %d, want %d", i, r, a.active, want)
		}
	}
}

func TestHeaderShowsAllTabs(t *testing.T) {
	a := newTestApp(t)
	header := a.headerView()
	for _, p := range a.pages {
		if !strings.Contains(header, p.Title()) {
			t.Errorf("header missing tab %q", p.Title())
		}
	}
}

func TestViewFillsWindow(t *testing.T) {
	m, _ := newTestApp(t).Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	out := m.(App).View().Content
	if w, h := lipgloss.Width(out), lipgloss.Height(out); w != 80 || h != 24 {
		t.Fatalf("view is %dx%d, want 80x24", w, h)
	}
}
