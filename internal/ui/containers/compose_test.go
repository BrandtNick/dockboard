package containers

import (
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/BrandtNick/docker-cli-dashy/internal/docker"
	"github.com/BrandtNick/docker-cli-dashy/internal/docker/dockertest"
)

func inProject(c docker.Container, project, service string) docker.Container {
	c.Compose = docker.Compose{Project: project, Service: service, WorkingDir: "/srv/" + project,
		ConfigFiles: []string{"/srv/" + project + "/compose.yml"}}
	return c
}

var (
	shopWeb = inProject(docker.Container{ID: "w1", Name: "shop-web-1", State: "running"}, "shop", "web")
	shopDB  = inProject(docker.Container{ID: "d1", Name: "shop-db-1", State: "running"}, "shop", "db")
	shopJob = inProject(docker.Container{ID: "j1", Name: "shop-job-1", State: "exited"}, "shop", "job")
	lone    = docker.Container{ID: "l1", Name: "scratch", State: "running"}
)

func composeModel(t *testing.T) (Model, *dockertest.Fake) {
	t.Helper()
	f := dockertest.New(lone, shopDB, shopJob, shopWeb)
	m, _ := loaded(t, f)
	return sized(m, 110, 12), f // short: no panel
}

func lines(m Model) []string { return strings.Split(screen(m), "\n") }

func TestGroupsUnderProjectHeader(t *testing.T) {
	m, _ := composeModel(t)
	l := lines(m)
	if !strings.Contains(l[1], "▾ shop") || !strings.Contains(l[1], "● 2/3 up") || !strings.Contains(l[1], "3 services") {
		t.Fatalf("first row should be the shop header:\n%s", screen(m))
	}
	if !strings.Contains(l[2], "├─ shop-db-1") || !strings.Contains(l[4], "└─ shop-web-1") {
		t.Fatalf("members should hang under the header:\n%s", screen(m))
	}
	if !strings.Contains(l[5], "scratch") || strings.Contains(l[5], "─") {
		t.Fatalf("standalone containers come last, without a branch:\n%s", screen(m))
	}
}

func TestFoldAndUngroup(t *testing.T) {
	m, _ := composeModel(t)
	m = press(m, " ")
	if strings.Contains(screen(m), "shop-db-1") || !strings.Contains(screen(m), "▸ shop") {
		t.Fatalf("enter on the header should fold it:\n%s", screen(m))
	}
	m = press(m, " ")
	if !strings.Contains(screen(m), "shop-db-1") {
		t.Fatal("second enter should unfold")
	}
	m = press(m, "c")
	if strings.Contains(screen(m), "▾ shop") || strings.Contains(screen(m), "├─") {
		t.Fatalf("c should switch to a flat list:\n%s", screen(m))
	}
}

func TestSelectionFollowsContainerAcrossRegrouping(t *testing.T) {
	m, _ := composeModel(t)
	m = press(m, "jj") // shop-job-1
	m = press(m, "c")
	if c, _ := m.Selected(); c.ID != shopJob.ID {
		t.Fatalf("selected %q after ungrouping, want shop-job-1", c.Name)
	}
}

func TestStackStopOnHeader(t *testing.T) {
	m, f := composeModel(t)
	m = press(m, "x")
	if out := screen(m); !strings.Contains(out, "Stop 2 running containers in shop") {
		t.Fatalf("x on the header should ask to stop the stack:\n%s", out)
	}
	confirm(t, m)
	if got := sortedCalls(f); !slices.Equal(got, []string{"stop d1", "stop w1"}) {
		t.Fatalf("calls %v, want only shop's running containers", got)
	}
}

func TestStackStartOnlyStopped(t *testing.T) {
	m, f := composeModel(t)
	confirm(t, press(m, "s"))
	if got := f.CallLog(); !slices.Equal(got, []string{"start j1"}) {
		t.Fatalf("calls %v, want only the exited member", got)
	}
}

func TestComposeDownAsksFirst(t *testing.T) {
	m, f := composeModel(t)
	m = press(m, "d")
	if out := screen(m); !strings.Contains(out, "Compose down shop") || !strings.Contains(out, "Volumes are kept") {
		t.Fatalf("d on the header should ask about compose down:\n%s", out)
	}
	m = confirm(t, m)
	if got := f.CallLog(); !slices.Equal(got, []string{"compose down shop"}) {
		t.Fatalf("calls %v", got)
	}
	if !strings.Contains(screen(m), "✓ Brought down shop") {
		t.Fatalf("status:\n%s", screen(m))
	}
}

func TestComposeUpFromMember(t *testing.T) {
	m, f := composeModel(t)
	m, cmd := update(press(m, "j"), keyMsg('u'))
	m, _ = update(m, cmd())
	if got := f.CallLog(); !slices.Equal(got, []string{"compose up shop"}) {
		t.Fatalf("calls %v", got)
	}
	m = press(m, "G") // scratch, no project
	m, _ = update(m, keyMsg('u'))
	if !strings.Contains(screen(m), "Not part of a Compose project") {
		t.Fatalf("status:\n%s", screen(m))
	}
	if len(f.CallLog()) != 1 {
		t.Fatalf("u outside a project should not call compose, calls %v", f.CallLog())
	}
}

func TestContainerKeysOnMemberStillSingle(t *testing.T) {
	m, f := composeModel(t)
	m, cmd := update(press(m, "j"), keyMsg('x')) // shop-db-1
	update(m, cmd())
	if got := f.CallLog(); !slices.Equal(got, []string{"stop d1"}) {
		t.Fatalf("calls %v, want a single stop", got)
	}
}

func TestFilterMatchesProject(t *testing.T) {
	m, _ := composeModel(t)
	m = press(m, "/shop")
	if len(m.items) != 3 {
		t.Fatalf("filtering by project should keep its 3 containers, got %d", len(m.items))
	}
}

func TestProjectPanel(t *testing.T) {
	m, _ := composeModel(t)
	m = sized(m, 110, 30)
	if out := screen(m); !strings.Contains(out, "services  db, job, web") || !strings.Contains(out, "/srv/shop") {
		t.Fatalf("panel should describe the project:\n%s", out)
	}
}

func keyMsg(r rune) tea.KeyPressMsg { return tea.KeyPressMsg{Code: r, Text: string(r)} }
