package ui

import (
	"errors"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/BrandtNick/docker-cli-dashy/internal/docker/dockertest"
	"github.com/BrandtNick/docker-cli-dashy/internal/theme"
	"github.com/BrandtNick/docker-cli-dashy/internal/ui/page"
)

func newTestApp(t *testing.T) App {
	t.Helper()
	th, err := theme.Get(theme.Default)
	if err != nil {
		t.Fatal(err)
	}
	return NewApp(th, dockertest.New())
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

func TestThemeCycles(t *testing.T) {
	a := newTestApp(t)
	names := theme.Names()
	for i := 1; i <= len(names); i++ {
		a, _ = press(a, tea.KeyPressMsg{Code: 'T', Text: "T"})
		if want := names[i%len(names)]; a.theme.Name != want {
			t.Fatalf("after %d presses theme is %q, want %q", i, a.theme.Name, want)
		}
	}
}

func TestThemeSwitchShowsToast(t *testing.T) {
	m, _ := newTestApp(t).Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	a, _ := press(m.(App), tea.KeyPressMsg{Code: 'T', Text: "T"})
	out := ansi.Strip(a.View().Content)
	if !strings.Contains(out, "Theme: "+theme.Names()[1]) {
		t.Fatalf("expected a toast naming the theme:\n%s", out)
	}
	if w, h := lipgloss.Width(a.View().Content), lipgloss.Height(a.View().Content); w != 80 || h != 24 {
		t.Fatalf("view with toast is %dx%d, want 80x24", w, h)
	}

	m, _ = a.Update(clearToastMsg{id: a.toast.id - 1})
	if !strings.Contains(ansi.Strip(m.(App).View().Content), "Theme: "+theme.Names()[1]) {
		t.Fatal("an older toast's timer should not clear a newer toast")
	}
	m, _ = a.Update(clearToastMsg{id: a.toast.id})
	if strings.Contains(ansi.Strip(m.(App).View().Content), "Theme: "+theme.Names()[1]) {
		t.Fatal("toast should clear when its timer fires")
	}
}

func TestThemeSwitchSaves(t *testing.T) {
	th, _ := theme.Get(theme.Default)
	var saved []string
	a := NewApp(th, dockertest.New(), WithThemeSaver(func(name string) error {
		saved = append(saved, name)
		return errors.New("read-only file system")
	}))
	m, _ := a.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	a, _ = press(m.(App), tea.KeyPressMsg{Code: 'T', Text: "T"})

	m, _ = a.Update(a.saveThemeCmd(a.theme.Name)())
	if want := theme.Names()[1]; len(saved) != 1 || saved[0] != want {
		t.Fatalf("saved %v, want [%s]", saved, want)
	}
	if out := ansi.Strip(m.(App).View().Content); !strings.Contains(out, "not saved: read-only file system") {
		t.Fatalf("save error should show in a toast:\n%s", out)
	}
}

func TestNoSaverNoSave(t *testing.T) {
	if cmd := newTestApp(t).saveThemeCmd(theme.Names()[1]); cmd != nil {
		t.Fatal("without a saver there should be nothing to run")
	}
}

func TestViewPaintsThemeBackground(t *testing.T) {
	a := newTestApp(t)
	for range len(theme.Names()) {
		if v := a.View(); v.BackgroundColor != a.theme.Palette.Background || v.ForegroundColor != a.theme.Palette.Text {
			t.Fatalf("%s: view colors %v/%v, want the theme's background and text", a.theme.Name, v.BackgroundColor, v.ForegroundColor)
		}
		a, _ = press(a, tea.KeyPressMsg{Code: 'T', Text: "T"})
	}
	m, _ := a.Update(tea.WindowSizeMsg{Width: 30, Height: 5})
	if v := m.(App).View(); v.BackgroundColor != a.theme.Palette.Background {
		t.Fatal("the too-small notice should be painted too")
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

type spyPage struct {
	placeholderPage
	got *[]tea.Msg
}

func (s spyPage) Update(msg tea.Msg) (page.Page, tea.Cmd) {
	*s.got = append(*s.got, msg)
	return s, nil
}

type capturingPage struct{ spyPage }

func (capturingPage) CapturingInput() bool { return true }

func (c capturingPage) Update(msg tea.Msg) (page.Page, tea.Cmd) {
	*c.got = append(*c.got, msg)
	return c, nil
}

func TestCapturingPageGetsGlobalKeys(t *testing.T) {
	a := newTestApp(t)
	var got []tea.Msg
	a.pages = []page.Page{capturingPage{spyPage{got: &got}}, a.pages[1]}

	for _, k := range []tea.KeyPressMsg{{Code: 'q', Text: "q"}, {Code: tea.KeyTab}, {Code: '2', Text: "2"}} {
		var cmd tea.Cmd
		a, cmd = press(a, k)
		if cmd != nil {
			t.Fatalf("%q: app acted on a captured key", k.String())
		}
	}
	if len(got) != 3 || a.active != 0 {
		t.Fatalf("page got %d keys, active tab %d; want 3 keys and tab 0", len(got), a.active)
	}

	_, cmd := press(a, tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl})
	if cmd == nil {
		t.Fatal("ctrl+c should still quit while a page captures input")
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Fatal("ctrl+c should still quit while a page captures input")
	}
}

func TestMessageRouting(t *testing.T) {
	a := newTestApp(t)
	var first, second []tea.Msg
	a.pages = []page.Page{spyPage{got: &first}, spyPage{got: &second}}

	type tick struct{}
	a, _ = press(a, tea.KeyPressMsg{Code: 'x', Text: "x"})
	m, _ := a.Update(tick{})
	a = m.(App)

	if len(first) != 2 {
		t.Fatalf("active page got %d messages, want key + tick", len(first))
	}
	if len(second) != 1 {
		t.Fatalf("inactive page got %d messages, want only the tick", len(second))
	}
	if _, ok := second[0].(tick); !ok {
		t.Fatalf("inactive page got %T, want tick", second[0])
	}
}

func TestHeaderShowsDockerVersion(t *testing.T) {
	m, _ := newTestApp(t).Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	a := m.(App)
	m, _ = a.Update(a.fetchVersion()())
	header := m.(App).headerView()
	if !strings.Contains(header, "docker 29.0.0-test") {
		t.Fatalf("header missing version: %q", header)
	}
	if w := lipgloss.Width(header); w != 80 {
		t.Fatalf("header width %d, want 80", w)
	}
}

func TestHeaderShowsUnreachableDaemon(t *testing.T) {
	m, _ := newTestApp(t).Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	a := m.(App)
	if strings.Contains(ansi.Strip(a.headerView()), "unreachable") {
		t.Fatal("should not claim unreachable before the first check")
	}
	m, cmd := a.Update(versionMsg{err: errors.New("connection refused")})
	if !strings.Contains(ansi.Strip(m.(App).headerView()), "● docker unreachable") {
		t.Fatalf("header: %q", ansi.Strip(m.(App).headerView()))
	}
	if cmd == nil {
		t.Fatal("a failed check should schedule a retry")
	}
	m, _ = m.(App).Update(versionMsg{version: "29.1.0"})
	if h := ansi.Strip(m.(App).headerView()); !strings.Contains(h, "docker 29.1.0") || strings.Contains(h, "unreachable") {
		t.Fatalf("header after reconnect: %q", h)
	}
}

func TestTooSmallTerminal(t *testing.T) {
	m, _ := newTestApp(t).Update(tea.WindowSizeMsg{Width: 50, Height: 10})
	out := m.(App).View().Content
	if !strings.Contains(ansi.Strip(out), "Terminal is 50×10.") {
		t.Fatalf("expected too-small notice:\n%s", ansi.Strip(out))
	}
	if w, h := lipgloss.Width(out), lipgloss.Height(out); w != 50 || h != 10 {
		t.Fatalf("notice is %dx%d, want 50x10", w, h)
	}
}

func TestViewFillsWindow(t *testing.T) {
	m, _ := newTestApp(t).Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	out := m.(App).View().Content
	if w, h := lipgloss.Width(out), lipgloss.Height(out); w != 80 || h != 24 {
		t.Fatalf("view is %dx%d, want 80x24", w, h)
	}

	a, _ := press(m.(App), tea.KeyPressMsg{Code: '?', Text: "?"})
	out = a.View().Content
	if w, h := lipgloss.Width(out), lipgloss.Height(out); w != 80 || h != 24 {
		t.Fatalf("view with full help is %dx%d, want 80x24", w, h)
	}
}
