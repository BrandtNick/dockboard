package ui

import (
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestQuitKeys(t *testing.T) {
	for _, key := range []tea.KeyPressMsg{
		{Code: 'q', Text: "q"},
		{Code: 'c', Mod: tea.ModCtrl},
	} {
		_, cmd := NewApp().Update(key)
		if cmd == nil {
			t.Fatalf("%q: expected a quit command, got nil", key.String())
		}
		if _, ok := cmd().(tea.QuitMsg); !ok {
			t.Fatalf("%q: expected tea.QuitMsg", key.String())
		}
	}
}

func TestWindowResize(t *testing.T) {
	m, _ := NewApp().Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	app := m.(App)
	if app.width != 80 || app.height != 24 {
		t.Fatalf("got %dx%d, want 80x24", app.width, app.height)
	}
}
