package components

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/BrandtNick/docker-cli-dashy/internal/theme"
)

func openConfirm(t *testing.T) Confirm {
	t.Helper()
	th, err := theme.Get(theme.Default)
	if err != nil {
		t.Fatal(err)
	}
	c := NewConfirm(th)
	c.Open("Delete container", "Remove api?", "delete")
	return c
}

func TestConfirmKeys(t *testing.T) {
	for _, tc := range []struct {
		key  tea.KeyPressMsg
		want ConfirmResult
	}{
		{tea.KeyPressMsg{Code: 'y', Text: "y"}, ConfirmYes},
		{tea.KeyPressMsg{Code: tea.KeyEnter}, ConfirmYes},
		{tea.KeyPressMsg{Code: 'n', Text: "n"}, ConfirmNo},
		{tea.KeyPressMsg{Code: tea.KeyEscape}, ConfirmNo},
		{tea.KeyPressMsg{Code: 'q', Text: "q"}, ConfirmNo},
		{tea.KeyPressMsg{Code: 'x', Text: "x"}, ConfirmPending},
	} {
		c, got := openConfirm(t).Update(tc.key)
		if got != tc.want {
			t.Errorf("%q: result %d, want %d", tc.key.String(), got, tc.want)
		}
		if c.IsOpen() != (tc.want == ConfirmPending) {
			t.Errorf("%q: open = %v after result %d", tc.key.String(), c.IsOpen(), got)
		}
	}
}

func TestClosedConfirmIgnoresKeys(t *testing.T) {
	c, _ := openConfirm(t).Update(tea.KeyPressMsg{Code: 'n', Text: "n"})
	if _, got := c.Update(tea.KeyPressMsg{Code: 'y', Text: "y"}); got != ConfirmPending {
		t.Fatal("closed dialog should ignore keys")
	}
}

func TestOverlayKeepsSizeAndShowsDialog(t *testing.T) {
	bg := strings.TrimSuffix(strings.Repeat(strings.Repeat(".", 60)+"\n", 20), "\n")
	out := Overlay(bg, openConfirm(t).View(), 60, 20)
	if w, h := lipgloss.Width(out), lipgloss.Height(out); w != 60 || h != 20 {
		t.Fatalf("overlay is %dx%d, want 60x20", w, h)
	}
	plain := ansi.Strip(out)
	if !strings.Contains(plain, "Remove api?") || !strings.HasPrefix(plain, "....") {
		t.Fatalf("overlay should show dialog over background:\n%s", plain)
	}
}
