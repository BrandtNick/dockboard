package containers

import (
	"errors"
	"os/exec"
	"slices"
	"strings"
	"testing"

	"github.com/BrandtNick/docker-cli-dashy/internal/docker/dockertest"
)

func exitErr(t *testing.T, code string) error {
	t.Helper()
	err := exec.Command("sh", "-c", "exit "+code).Run()
	if err == nil {
		t.Fatal("expected a non-zero exit")
	}
	return err
}

func TestShellCommand(t *testing.T) {
	cmd := shellCommand("a1")
	if !slices.Equal(cmd.Args[:4], []string{"docker", "exec", "-it", "a1"}) {
		t.Fatalf("args = %v", cmd.Args)
	}
	if !strings.Contains(strings.Join(cmd.Args, " "), "exec bash") {
		t.Fatalf("shell should prefer bash: %v", cmd.Args)
	}
}

func TestShellNeedsRunningContainer(t *testing.T) {
	m := newModel(t, dockertest.New(cache))
	m = run(t, m, m.load())
	m = press(m, "e")
	if !strings.Contains(screen(m), "cache is not running") {
		t.Fatalf("expected not-running status:\n%s", screen(m))
	}
}

func TestShellDoneMessages(t *testing.T) {
	for _, tc := range []struct {
		name string
		err  error
		want string
	}{
		{"clean exit", nil, ""},
		{"user exit code", exitErr(t, "1"), ""},
		{"no shell", exitErr(t, "127"), "No shell found in api"},
		{"cannot execute", exitErr(t, "126"), "No shell found in api"},
		{"start failure", errors.New("tty unavailable"), "Could not open a shell in api: tty unavailable"},
	} {
		m := newModel(t, dockertest.New(api))
		m = run(t, m, m.load())
		next, _ := m.Update(shellDoneMsg{name: "api", err: tc.err})
		got := next.(Model).status.text
		if tc.want == "" && got != "" {
			t.Errorf("%s: status %q, want none", tc.name, got)
		}
		if tc.want != "" && !strings.Contains(got, tc.want) {
			t.Errorf("%s: status %q, want %q", tc.name, got, tc.want)
		}
	}
}
