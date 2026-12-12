package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMissingFileIsEmpty(t *testing.T) {
	c, err := Load(filepath.Join(t.TempDir(), "nope.yaml"))
	if err != nil || c.Theme != "" {
		t.Fatalf("got %+v, %v; want empty config and no error", c, err)
	}
}

func TestEmptyFileIsEmpty(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if c, err := Load(path); err != nil || c.Theme != "" {
		t.Fatalf("got %+v, %v", c, err)
	}
}

func TestSaveThenLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "dockboard", "config.yaml")
	if err := Save(path, Config{Theme: "dracula"}); err != nil {
		t.Fatal(err)
	}
	c, err := Load(path)
	if err != nil || c.Theme != "dracula" {
		t.Fatalf("got %+v, %v; want dracula", c, err)
	}
	entries, _ := os.ReadDir(filepath.Dir(path))
	if len(entries) != 1 {
		t.Fatalf("temp files left behind: %v", entries)
	}
}

func TestUnknownKeyRejected(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte("them: dark\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := Load(path)
	if err == nil || !strings.Contains(err.Error(), path) || !strings.Contains(err.Error(), "them") {
		t.Fatalf("err = %v, want one naming the file and the bad key", err)
	}
}

func TestPathUsesXDG(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", "/tmp/xdg")
	p, err := Path()
	if err != nil || p != "/tmp/xdg/dockboard/config.yaml" {
		t.Fatalf("Path = %q, %v", p, err)
	}
}

func TestReadPathFallsBackToDashy(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	current := filepath.Join(dir, "dockboard", "config.yaml")
	legacy := filepath.Join(dir, "dashy", "config.yaml")

	if p, _ := ReadPath(); p != current {
		t.Fatalf("with no files ReadPath = %q, want %q", p, current)
	}
	if err := Save(legacy, Config{Theme: "dark"}); err != nil {
		t.Fatal(err)
	}
	if p, _ := ReadPath(); p != legacy {
		t.Fatalf("with only the old file ReadPath = %q, want %q", p, legacy)
	}
	if err := Save(current, Config{Theme: "nord"}); err != nil {
		t.Fatal(err)
	}
	if p, _ := ReadPath(); p != current {
		t.Fatalf("once the new file exists ReadPath = %q, want %q", p, current)
	}
}
