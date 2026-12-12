//go:build integration

package docker

import (
	"context"
	"testing"
	"time"
)

// Run with: go test -tags integration ./internal/docker
func TestLiveDaemon(t *testing.T) {
	c, err := New()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.Close() })

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	v, err := c.ServerVersion(ctx)
	if err != nil {
		t.Fatalf("ServerVersion: %v", err)
	}
	t.Logf("docker %s", v)

	list, err := c.Containers(ctx)
	if err != nil {
		t.Fatalf("Containers: %v", err)
	}
	for _, ct := range list {
		t.Logf("%-30s %-10s %-25s %s", ct.Name, ct.State, ct.Status, ct.Ports)
	}
}
