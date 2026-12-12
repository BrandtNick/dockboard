package resources

import (
	"context"
	"errors"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/BrandtNick/docker-cli-dashy/internal/docker"
	"github.com/BrandtNick/docker-cli-dashy/internal/docker/dockertest"
	"github.com/BrandtNick/docker-cli-dashy/internal/scan"
)

type stubScanner struct {
	report  scan.Report
	err     error
	scanned *[]string
}

func (s stubScanner) Name() string { return "stub" }

func (s stubScanner) Scan(_ context.Context, image string) (scan.Report, error) {
	*s.scanned = append(*s.scanned, image)
	return s.report, s.err
}

// useScanner installs s for the test, or no scanner at all when nil.
func useScanner(t *testing.T, s *stubScanner) {
	t.Helper()
	prev := detectScanner
	t.Cleanup(func() { detectScanner = prev })
	detectScanner = func() (scan.Scanner, error) {
		if s == nil {
			return nil, scan.ErrNoScanner
		}
		return *s, nil
	}
}

func imagesModel(t *testing.T) Model {
	t.Helper()
	f := dockertest.New()
	f.ImageList = []docker.Image{
		{ID: "sha256:aaa", Repo: "shop/web", Tag: "1.4"},
		{ID: "sha256:aaa", Repo: "shop/web", Tag: "latest"},
		{ID: "sha256:bbb", Repo: "valkey", Tag: "7"},
	}
	return specModel(t, Images, f)
}

func scanSelected(t *testing.T, m Model) Model {
	t.Helper()
	m, cmd := update(m, tea.KeyPressMsg{Code: 'v', Text: "v"})
	if cmd == nil {
		t.Fatalf("v should start a scan:\n%s", screen(m))
	}
	if !strings.Contains(screen(m), "scanning…") {
		t.Fatalf("column should show the scan running:\n%s", screen(m))
	}
	m, _ = update(m, cmd())
	return m
}

var sampleReport = scan.Report{
	Scanner: "stub",
	Findings: []scan.Finding{
		{ID: "CVE-1", Package: "openssl", Installed: "3.1", Fixed: "3.2", Severity: scan.Critical, Title: "bad"},
		{ID: "CVE-2", Package: "zlib", Installed: "1.3", Severity: scan.Medium, Title: "meh"},
	},
	Counts: [5]int{1, 0, 1, 0, 0},
}

func TestNoScannerExplainsInstall(t *testing.T) {
	useScanner(t, nil)
	m, cmd := update(imagesModel(t), tea.KeyPressMsg{Code: 'v', Text: "v"})
	if cmd != nil || !strings.Contains(screen(m), "install Trivy") {
		t.Fatalf("expected install advice:\n%s", screen(m))
	}
}

func TestScanFillsColumnForEveryTag(t *testing.T) {
	var scanned []string
	useScanner(t, &stubScanner{report: sampleReport, scanned: &scanned})
	m := scanSelected(t, imagesModel(t)) // shop/web:1.4
	if len(scanned) != 1 || scanned[0] != "shop/web:1.4" {
		t.Fatalf("scanned %v", scanned)
	}
	out := screen(m)
	// Two tag rows plus the status line.
	if strings.Count(out, "C1 M1") != 3 {
		t.Fatalf("both tags of the scanned image should show its counts:\n%s", out)
	}
	if !strings.Contains(out, "✓ Scanned shop/web:1.4: C1 M1") {
		t.Fatalf("status:\n%s", out)
	}
}

func TestFindingsList(t *testing.T) {
	var scanned []string
	useScanner(t, &stubScanner{report: sampleReport, scanned: &scanned})
	m := sized(imagesModel(t), 120, 20)
	m, _ = update(m, tea.KeyPressMsg{Code: tea.KeyEnter}) // before scanning
	if !strings.Contains(screen(m), "Press v to scan shop/web:1.4") {
		t.Fatalf("enter without a report should hint at v:\n%s", screen(m))
	}
	m = scanSelected(t, m)
	m, _ = update(m, tea.KeyPressMsg{Code: tea.KeyEnter})
	out := screen(m)
	if !m.CapturingInput() || !strings.Contains(out, "Vulnerabilities in shop/web:1.4") {
		t.Fatalf("enter should open the findings:\n%s", out)
	}
	crit, med := strings.Index(out, "CVE-1"), strings.Index(out, "CVE-2")
	if crit < 0 || med < 0 || crit > med || !strings.Contains(out, "no fix") {
		t.Fatalf("findings should list critical first and mark missing fixes:\n%s", out)
	}
	m, _ = update(m, tea.KeyPressMsg{Code: tea.KeyEscape})
	if m.findings != nil {
		t.Fatal("esc should close the findings")
	}
}

func TestCleanAndFailedScans(t *testing.T) {
	var scanned []string
	useScanner(t, &stubScanner{report: scan.Report{Scanner: "stub"}, scanned: &scanned})
	m := scanSelected(t, imagesModel(t))
	if !strings.Contains(screen(m), "✓ clean") {
		t.Fatalf("clean image:\n%s", screen(m))
	}

	useScanner(t, &stubScanner{err: errors.New("image not found"), scanned: &scanned})
	m = scanSelected(t, press(m, "G"))
	if !strings.Contains(screen(m), "✗ Scan of valkey:7 failed: image not found") {
		t.Fatalf("failure status:\n%s", screen(m))
	}
}

func sized(m Model, w, h int) Model { return m.SetSize(w, h).(Model) }
