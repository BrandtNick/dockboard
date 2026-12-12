package ui

import (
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

func TestViewFillsWindow(t *testing.T) {
	m, _ := newTestApp(t).Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	out := m.(App).View().Content
	if w, h := lipgloss.Width(out), lipgloss.Height(out); w != 80 || h != 24 {
		t.Fatalf("view is %dx%d, want 80x24", w, h)
	}
}
