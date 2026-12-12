package scan

import (
	"os"
	"testing"
)

func load(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestParseTrivy(t *testing.T) {
	r, err := parseTrivy(load(t, "trivy.json"))
	if err != nil {
		t.Fatal(err)
	}
	if r.Total() != 3 || r.Counts[Critical] != 1 || r.Counts[High] != 1 || r.Counts[Medium] != 1 {
		t.Fatalf("counts %v total %d", r.Counts, r.Total())
	}
	first := r.Findings[0]
	if first.ID != "CVE-2024-0003" || first.Package != "golang.org/x/net" || first.Fixed != "0.23.0" {
		t.Fatalf("most severe finding should come first, got %+v", first)
	}
	if r.Findings[2].Fixed != "" {
		t.Fatal("unfixed finding should have no fixed version")
	}
}

func TestParseGrype(t *testing.T) {
	r, err := parseGrype(load(t, "grype.json"))
	if err != nil {
		t.Fatal(err)
	}
	if r.Total() != 2 || r.Counts[Critical] != 1 || r.Counts[Low] != 1 {
		t.Fatalf("counts %v; negligible should count as low", r.Counts)
	}
	if f := r.Findings[0]; f.ID != "GHSA-xxxx-0005" || f.Fixed != "2.0.1, 1.9.9" || f.Installed != "1.9.0" {
		t.Fatalf("got %+v", f)
	}
}

func TestParseCleanAndBroken(t *testing.T) {
	r, err := parseTrivy([]byte(`{"Results":[{"Target":"x"}]}`))
	if err != nil || r.Total() != 0 {
		t.Fatalf("clean image: %+v, %v", r, err)
	}
	if _, err := parseTrivy([]byte("not json")); err == nil {
		t.Fatal("broken output should be an error")
	}
	if _, err := parseGrype([]byte("{")); err == nil {
		t.Fatal("broken output should be an error")
	}
}

func TestDetectWithoutScanners(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	if _, err := Detect(); err != ErrNoScanner {
		t.Fatalf("err = %v, want ErrNoScanner", err)
	}
}
