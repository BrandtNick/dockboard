package resources

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/BrandtNick/docker-cli-dashy/internal/docker"
	"github.com/BrandtNick/docker-cli-dashy/internal/docker/dockertest"
	"github.com/BrandtNick/docker-cli-dashy/internal/theme"
	"github.com/BrandtNick/docker-cli-dashy/internal/ui/components"
)

// testSpec lists fake images by repo; "bridge" is protected.
var testSpec = Spec{
	Title:     "Things",
	Noun:      "thing",
	EventType: "image",
	Columns:   []components.Column{{Title: "NAME", Width: 10, Flex: 1}},
	Load: func(ctx context.Context, c docker.Client) ([]Item, string, error) {
		imgs, _, err := c.Images(ctx)
		if err != nil {
			return nil, "", err
		}
		var items []Item
		for _, im := range imgs {
			it := Item{Key: im.ID, Label: im.Repo, Search: im.Repo, Cells: []components.Cell{{Text: im.Repo}}}
			if im.Repo == "bridge" {
				it.Protected = "bridge is built in"
			}
			if im.Containers > 0 {
				it.Warning = "In use."
			}
			items = append(items, it)
		}
		return items, "3 things · 1.0G", nil
	},
	Delete: func(ctx context.Context, c docker.Client, it Item) error {
		return c.RemoveImage(ctx, it.Key, false)
	},
	Prune:     func(ctx context.Context, c docker.Client) (docker.Pruned, error) { return c.PruneImages(ctx, false) },
	PruneBody: "Removes unused things.",
}

func newFake() *dockertest.Fake {
	f := dockertest.New()
	f.ImageList = []docker.Image{
		{ID: "i1", Repo: "alpha", Containers: 1},
		{ID: "i2", Repo: "beta"},
		{ID: "i3", Repo: "bridge"},
	}
	return f
}

func newModel(t *testing.T, f *dockertest.Fake) Model {
	t.Helper()
	th, err := theme.Get(theme.Default)
	if err != nil {
		t.Fatal(err)
	}
	m := New(func(theme.Theme) Spec { return testSpec }, f, th).SetSize(80, 12).(Model)
	next, _ := m.Update(m.load()())
	return next.(Model)
}

func update(m Model, msg tea.Msg) (Model, tea.Cmd) {
	next, cmd := m.Update(msg)
	return next.(Model), cmd
}

func press(m Model, keys string) Model {
	for _, r := range keys {
		m, _ = update(m, tea.KeyPressMsg{Code: r, Text: string(r)})
	}
	return m
}

func screen(m Model) string { return ansi.Strip(m.View()) }

func TestRendersSummaryAndRows(t *testing.T) {
	out := screen(newModel(t, newFake()))
	for _, want := range []string{"3 things · 1.0G", "NAME", "alpha", "beta", "bridge"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q:\n%s", want, out)
		}
	}
}

func TestIgnoresOtherPagesMessages(t *testing.T) {
	m := newModel(t, newFake())
	m, _ = update(m, loadedMsg{owner: "Volumes", items: nil, summary: "other"})
	if len(m.all) != 3 || m.summary == "other" {
		t.Fatal("a message for another page changed this one")
	}
}

func TestDeleteConfirmsThenRemoves(t *testing.T) {
	f := newFake()
	m := press(newModel(t, f), "d") // alpha, in use
	if !m.CapturingInput() || !strings.Contains(screen(m), "Remove thing alpha?") || !strings.Contains(screen(m), "In use.") {
		t.Fatalf("expected confirm dialog with warning:\n%s", screen(m))
	}
	m, cmd := update(m, tea.KeyPressMsg{Code: 'y', Text: "y"})
	if !strings.Contains(screen(m), "Removing alpha…") {
		t.Fatalf("expected progress status:\n%s", screen(m))
	}
	m, _ = update(m, cmd())
	if !slices.Equal(f.CallLog(), []string{"rmi i1"}) {
		t.Fatalf("calls %v, want [rmi i1]", f.CallLog())
	}
	if !strings.Contains(screen(m), "✓ Removed alpha") {
		t.Fatalf("expected success status:\n%s", screen(m))
	}
}

func TestDeleteErrorShown(t *testing.T) {
	f := newFake()
	m := press(newModel(t, f), "d")
	f.SetErr(errors.New("image is being used by running container"))
	m, cmd := update(m, tea.KeyPressMsg{Code: 'y', Text: "y"})
	m, _ = update(m, cmd())
	if !strings.Contains(screen(m), "✗ Could not remove alpha: image is being used") {
		t.Fatalf("expected error status:\n%s", screen(m))
	}
}

func TestProtectedItemRefusesDelete(t *testing.T) {
	f := newFake()
	m := press(newModel(t, f), "jjd") // bridge
	if m.confirm.IsOpen() || !strings.Contains(screen(m), "✗ bridge is built in") {
		t.Fatalf("protected item should refuse with a reason:\n%s", screen(m))
	}
}

func TestPrune(t *testing.T) {
	f := newFake()
	f.PruneResult = docker.Pruned{Count: 2, Reclaimed: 1 << 30}
	m := press(newModel(t, f), "P")
	if !strings.Contains(screen(m), "Removes unused things.") {
		t.Fatalf("prune dialog should explain itself:\n%s", screen(m))
	}
	m, cmd := update(m, tea.KeyPressMsg{Code: 'y', Text: "y"})
	m, _ = update(m, cmd())
	if !slices.Equal(f.CallLog(), []string{"prune images"}) {
		t.Fatalf("calls %v", f.CallLog())
	}
	if !strings.Contains(screen(m), "✓ Pruned 2 things, freed 1.0G") {
		t.Fatalf("expected prune result:\n%s", screen(m))
	}
}

func TestPruneText(t *testing.T) {
	for _, tc := range []struct {
		p    docker.Pruned
		want string
	}{
		{docker.Pruned{}, "Nothing to prune"},
		{docker.Pruned{Count: 1}, "Pruned 1 thing"},
		{docker.Pruned{Count: 3, Reclaimed: 2048}, "Pruned 3 things, freed 2.0K"},
	} {
		if got := pruneText("thing", tc.p); got != tc.want {
			t.Errorf("pruneText(%+v) = %q, want %q", tc.p, got, tc.want)
		}
	}
}

func TestFilter(t *testing.T) {
	m := press(newModel(t, newFake()), "/be")
	if len(m.items) != 1 || m.items[0].Label != "beta" {
		t.Fatalf("filter shows %+v, want beta", m.items)
	}
	m, _ = update(m, tea.KeyPressMsg{Code: tea.KeyEnter})
	m, _ = update(m, tea.KeyPressMsg{Code: tea.KeyEscape})
	if len(m.items) != 3 {
		t.Fatal("esc should clear the filter")
	}
}

func TestEventDebouncedReload(t *testing.T) {
	f := newFake()
	f.EventFeeds["image"] = make(chan docker.Event, 4)
	m := newModel(t, f)
	m, wait := update(m, m.startStream()())

	f.EventFeeds["image"] <- docker.Event{Type: "image", Action: "delete"}
	m, cmd := update(m, wait())
	if !m.refreshPending || cmd == nil {
		t.Fatal("event should schedule a refresh")
	}
	f.ImageList = f.ImageList[:1]
	m, cmd = update(m, refreshMsg{owner: "Things"})
	m, _ = update(m, cmd())
	if len(m.all) != 1 {
		t.Fatalf("refresh should reload, have %d items", len(m.all))
	}
}

func TestViewExactSize(t *testing.T) {
	m := newModel(t, newFake())
	for _, keys := range []string{"", "d", "/zzz", "P"} {
		v := press(m, keys).View()
		if w, h := lipgloss.Width(v), lipgloss.Height(v); w > 80 || h != 12 {
			t.Errorf("keys %q: view is %dx%d, want 80x12", keys, w, h)
		}
	}
}
