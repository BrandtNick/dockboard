package containers

import (
	"slices"
	"strings"
	"testing"

	"github.com/BrandtNick/docker-cli-dashy/internal/docker"
	"github.com/BrandtNick/docker-cli-dashy/internal/docker/dockertest"
)

func shownNames(m Model) []string {
	var out []string
	for _, r := range m.rows {
		if r.header {
			out = append(out, "["+r.project+"]")
		} else {
			out = append(out, r.c.Name)
		}
	}
	return out
}

func header(m Model) string { return strings.Split(screen(m), "\n")[0] }

func TestSortCyclesColumnsAndFlips(t *testing.T) {
	m, _ := loaded(t, dockertest.New(db, cache, api))
	if got := shownNames(m); !slices.Equal(got, []string{"api", "cache", "db"}) || !strings.Contains(header(m), "NAME ▲") {
		t.Fatalf("default should be name ascending, got %v / %q", got, header(m))
	}
	m = press(m, "O")
	if got := shownNames(m); !slices.Equal(got, []string{"db", "cache", "api"}) || !strings.Contains(header(m), "NAME ▼") {
		t.Fatalf("O should reverse, got %v / %q", got, header(m))
	}
	m = press(m, "oo") // image, then state
	if !strings.Contains(header(m), "STATE ▲") || strings.Contains(header(m), "NAME ▼") {
		t.Fatalf("header %q should mark STATE only", header(m))
	}
	if got := shownNames(m); got[2] != "cache" {
		t.Fatalf("state order should put the exited container last, got %v", got)
	}
}

func TestSortByCPUFollowsSamples(t *testing.T) {
	f := dockertest.New(api, db)
	for _, id := range []string{"a1", "b2"} {
		f.StatsFeeds[id] = make(chan docker.Stats, 2)
	}
	m, cmd := loaded(t, f)
	m, waits := openStreams(t, m, cmd)
	m = press(m, "ooo") // CPU, biggest first
	if !strings.Contains(header(m), "CPU ▼") {
		t.Fatalf("header %q", header(m))
	}

	f.StatsFeeds["a1"] <- docker.Stats{CPUPercent: 5}
	m, _ = update(m, waits["a1"]())
	f.StatsFeeds["b2"] <- docker.Stats{CPUPercent: 50}
	m, _ = update(m, waits["b2"]())
	if got := shownNames(m); !slices.Equal(got, []string{"db", "api"}) {
		t.Fatalf("busiest container should come first, got %v", got)
	}
	if c, _ := m.Selected(); c.ID != api.ID {
		t.Fatalf("selection should stay on api as rows move, got %q", c.Name)
	}
}

func TestSortWithinComposeGroups(t *testing.T) {
	m, _ := composeModel(t)
	m = press(m, "O") // name descending
	want := []string{"[shop]", "shop-web-1", "shop-job-1", "shop-db-1", "scratch"}
	if got := shownNames(m); !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}
