package docker

import (
	"net/netip"
	"testing"

	"github.com/moby/moby/api/types/container"
)

func TestFormatPorts(t *testing.T) {
	v4 := netip.MustParseAddr("0.0.0.0")
	v6 := netip.MustParseAddr("::")
	got := formatPorts([]container.PortSummary{
		{IP: v6, PrivatePort: 80, PublicPort: 8080, Type: "tcp"},
		{PrivatePort: 5432, Type: "tcp"},
		{IP: v4, PrivatePort: 80, PublicPort: 8080, Type: "tcp"},
		{PrivatePort: 53, Type: "udp"},
	})
	if want := "53/udp, 8080→80, 5432"; got != want {
		t.Fatalf("formatPorts = %q, want %q", got, want)
	}
}

func TestFormatPortsEmpty(t *testing.T) {
	if got := formatPorts(nil); got != "" {
		t.Fatalf("formatPorts(nil) = %q, want empty", got)
	}
}

func TestFromSummary(t *testing.T) {
	c := fromSummary(container.Summary{
		ID:      "0123456789abcdef",
		Names:   []string{"/api"},
		Image:   "app:1.4",
		State:   container.StateRunning,
		Status:  "Up 3 hours",
		Created: 1700000000,
	})
	if c.Name != "api" || c.State != "running" || c.Image != "app:1.4" || c.Status != "Up 3 hours" {
		t.Fatalf("unexpected mapping: %+v", c)
	}
	if c.Created.Unix() != 1700000000 {
		t.Fatalf("Created = %v", c.Created)
	}
}

func TestComposeLabels(t *testing.T) {
	c := fromSummary(container.Summary{ID: "x", Labels: map[string]string{
		"com.docker.compose.project":              "plan",
		"com.docker.compose.service":              "server",
		"com.docker.compose.project.working_dir":  "/srv/plan",
		"com.docker.compose.project.config_files": "/srv/plan/compose.yml,/srv/plan/compose.override.yml",
	}}).Compose
	if c.Project != "plan" || c.Service != "server" || c.WorkingDir != "/srv/plan" || len(c.ConfigFiles) != 2 {
		t.Fatalf("got %+v", c)
	}
	if got := fromSummary(container.Summary{ID: "y"}).Compose; got.Project != "" || got.ConfigFiles != nil {
		t.Fatalf("plain container should have no compose info, got %+v", got)
	}
}

func TestFromSummaryWithoutName(t *testing.T) {
	c := fromSummary(container.Summary{ID: "0123456789abcdef"})
	if c.Name != "0123456789ab" {
		t.Fatalf("Name = %q, want short ID", c.Name)
	}
}
