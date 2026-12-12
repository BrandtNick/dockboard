package docker

import (
	"slices"
	"strings"
	"testing"
)

func TestComposeUpArgs(t *testing.T) {
	args, err := composeUpArgs(Compose{Project: "plan", ConfigFiles: []string{"/a/compose.yml", "/a/override.yml"}})
	want := []string{"compose", "-p", "plan", "-f", "/a/compose.yml", "-f", "/a/override.yml", "up", "-d"}
	if err != nil || !slices.Equal(args, want) {
		t.Fatalf("got %v, %v; want %v", args, err, want)
	}
	if _, err := composeUpArgs(Compose{Project: "plan"}); err == nil || !strings.Contains(err.Error(), "no compose file") {
		t.Fatalf("missing files should explain why up is impossible, got %v", err)
	}
}

func TestLastLine(t *testing.T) {
	if got := lastLine("pulling\n\nError: no such service: web\n"); got != "Error: no such service: web" {
		t.Fatalf("got %q", got)
	}
}
