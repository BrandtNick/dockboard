package resources

import (
	"slices"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/BrandtNick/docker-cli-dashy/internal/docker"
	"github.com/BrandtNick/docker-cli-dashy/internal/docker/dockertest"
	"github.com/BrandtNick/docker-cli-dashy/internal/theme"
)

func specModel(t *testing.T, spec func(theme.Theme) Spec, f *dockertest.Fake) Model {
	t.Helper()
	th, err := theme.Get(theme.Default)
	if err != nil {
		t.Fatal(err)
	}
	m := New(spec(th), f, th).SetSize(110, 12).(Model)
	next, _ := m.Update(m.load()())
	return next.(Model)
}

func TestImagesTab(t *testing.T) {
	f := dockertest.New()
	f.ImageList = []docker.Image{
		{ID: "sha256:aaaaaaaaaaaa1111", Repo: "app", Tag: "1.4", Size: 210 << 20, Containers: 2, Created: time.Now().Add(-49 * time.Hour)},
		{ID: "sha256:bbbbbbbbbbbb2222", Repo: "<none>", Tag: "<none>", Size: 50 << 20},
	}
	f.ImageUsage = docker.Usage{Count: 2, Active: 1, Size: 260 << 20, Reclaimable: 50 << 20}
	m := specModel(t, Images, f)

	out := screen(m)
	for _, want := range []string{
		"2 images · 260M · 50M reclaimable · 1 in use",
		"app", "1.4", "aaaaaaaaaaaa", "210M", "2 days ago", "● 2", "<none>", "○",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q:\n%s", want, out)
		}
	}

	// Tagged rows delete by reference, dangling rows by ID.
	m = press(m, "d")
	if !strings.Contains(screen(m), "Used by 2 containers") {
		t.Fatalf("in-use warning missing:\n%s", screen(m))
	}
	m, cmd := update(m, tea.KeyPressMsg{Code: 'y', Text: "y"})
	m, _ = update(m, cmd())
	m = press(m, "jd")
	_, cmd = update(m, tea.KeyPressMsg{Code: 'y', Text: "y"})
	cmd()
	want := []string{"rmi app:1.4", "rmi sha256:bbbbbbbbbbbb2222"}
	if !slices.Equal(f.CallLog(), want) {
		t.Fatalf("calls %v, want %v", f.CallLog(), want)
	}
}

func TestShortID(t *testing.T) {
	if got := shortID("sha256:0123456789abcdef"); got != "0123456789ab" {
		t.Fatalf("got %q", got)
	}
	if got := shortID("abc"); got != "abc" {
		t.Fatalf("got %q", got)
	}
}
