// Package scan finds known vulnerabilities in images with an external
// scanner: Trivy or Grype, whichever is installed.
package scan

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"slices"
	"strings"
)

type Severity int

// Ordered from most to least severe.
const (
	Critical Severity = iota
	High
	Medium
	Low
	Unknown
)

func (s Severity) String() string {
	return [...]string{"CRITICAL", "HIGH", "MEDIUM", "LOW", "UNKNOWN"}[s]
}

func parseSeverity(s string) Severity {
	switch strings.ToUpper(s) {
	case "CRITICAL":
		return Critical
	case "HIGH":
		return High
	case "MEDIUM":
		return Medium
	case "LOW", "NEGLIGIBLE":
		return Low
	}
	return Unknown
}

type Finding struct {
	ID        string // CVE or advisory ID
	Package   string
	Installed string
	Fixed     string // empty when no fix is released
	Severity  Severity
	Title     string
}

type Report struct {
	Scanner  string
	Findings []Finding // most severe first
	Counts   [Unknown + 1]int
}

// Total is the number of findings.
func (r Report) Total() int { return len(r.Findings) }

func newReport(scanner string, findings []Finding) Report {
	r := Report{Scanner: scanner, Findings: findings}
	slices.SortStableFunc(r.Findings, func(a, b Finding) int {
		if a.Severity != b.Severity {
			return int(a.Severity) - int(b.Severity)
		}
		return strings.Compare(a.ID, b.ID)
	})
	for _, f := range r.Findings {
		r.Counts[f.Severity]++
	}
	return r
}

// Scanner scans one local image by reference or ID.
type Scanner interface {
	Name() string
	Scan(ctx context.Context, image string) (Report, error)
}

// ErrNoScanner means neither Trivy nor Grype is on PATH.
var ErrNoScanner = errors.New("no vulnerability scanner found: install Trivy (https://trivy.dev) or Grype (https://github.com/anchore/grype)")

// Detect returns the first installed scanner, preferring Trivy.
func Detect() (Scanner, error) {
	if path, err := exec.LookPath("trivy"); err == nil {
		return trivy{path: path}, nil
	}
	if path, err := exec.LookPath("grype"); err == nil {
		return grype{path: path}, nil
	}
	return nil, ErrNoScanner
}

type trivy struct{ path string }

func (trivy) Name() string { return "trivy" }

func (t trivy) Scan(ctx context.Context, image string) (Report, error) {
	out, err := run(ctx, t.path, "image", "--quiet", "--format", "json", "--scanners", "vuln", image)
	if err != nil {
		return Report{}, err
	}
	return parseTrivy(out)
}

type grype struct{ path string }

func (grype) Name() string { return "grype" }

func (g grype) Scan(ctx context.Context, image string) (Report, error) {
	out, err := run(ctx, g.path, "docker:"+image, "--output", "json", "--quiet")
	if err != nil {
		return Report{}, err
	}
	return parseGrype(out)
}

// run returns stdout, or an error with the scanner's last line of stderr.
func run(ctx context.Context, name string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		lines := strings.Split(strings.TrimSpace(stderr.String()), "\n")
		if last := strings.TrimSpace(lines[len(lines)-1]); last != "" {
			return nil, errors.New(last)
		}
		return nil, err
	}
	return stdout.Bytes(), nil
}

func parseTrivy(data []byte) (Report, error) {
	var doc struct {
		Results []struct {
			Vulnerabilities []struct {
				VulnerabilityID  string
				PkgName          string
				InstalledVersion string
				FixedVersion     string
				Severity         string
				Title            string
			}
		}
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		return Report{}, fmt.Errorf("read trivy output: %w", err)
	}
	var findings []Finding
	for _, res := range doc.Results {
		for _, v := range res.Vulnerabilities {
			findings = append(findings, Finding{
				ID: v.VulnerabilityID, Package: v.PkgName, Installed: v.InstalledVersion,
				Fixed: v.FixedVersion, Severity: parseSeverity(v.Severity), Title: v.Title,
			})
		}
	}
	return newReport("trivy", findings), nil
}

func parseGrype(data []byte) (Report, error) {
	var doc struct {
		Matches []struct {
			Vulnerability struct {
				ID          string `json:"id"`
				Severity    string `json:"severity"`
				Description string `json:"description"`
				Fix         struct {
					Versions []string `json:"versions"`
				} `json:"fix"`
			} `json:"vulnerability"`
			Artifact struct {
				Name    string `json:"name"`
				Version string `json:"version"`
			} `json:"artifact"`
		} `json:"matches"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		return Report{}, fmt.Errorf("read grype output: %w", err)
	}
	var findings []Finding
	for _, m := range doc.Matches {
		v := m.Vulnerability
		findings = append(findings, Finding{
			ID: v.ID, Package: m.Artifact.Name, Installed: m.Artifact.Version,
			Fixed: strings.Join(v.Fix.Versions, ", "), Severity: parseSeverity(v.Severity), Title: v.Description,
		})
	}
	return newReport("grype", findings), nil
}
