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

	images, iu, err := c.Images(ctx)
	if err != nil {
		t.Fatalf("Images: %v", err)
	}
	t.Logf("images: %d rows, usage %+v", len(images), iu)
	for _, im := range images {
		t.Logf("  %s:%s size=%d containers=%d", im.Repo, im.Tag, im.Size, im.Containers)
	}
	vols, vu, err := c.Volumes(ctx)
	if err != nil {
		t.Fatalf("Volumes: %v", err)
	}
	t.Logf("volumes: %d, usage %+v", len(vols), vu)
	for _, v := range vols {
		t.Logf("  %.40s size=%d refs=%d", v.Name, v.Size, v.RefCount)
	}
	bc, err := c.BuildCache(ctx)
	if err != nil {
		t.Fatalf("BuildCache: %v", err)
	}
	t.Logf("build cache: %+v", bc)
	nets, err := c.Networks(ctx)
	if err != nil {
		t.Fatalf("Networks: %v", err)
	}
	for _, n := range nets {
		t.Logf("  net %s %s %s containers=%d", n.Name, n.Driver, n.Subnet, n.Containers)
	}

	for _, ct := range list {
		if ct.State != "running" {
			continue
		}
		stats, errc := c.Stats(ctx, ct.ID)
		for range 2 {
			select {
			case s := <-stats:
				t.Logf("%s cpu=%.2f%% mem=%d/%d", ct.Name, s.CPUPercent, s.MemUsage, s.MemLimit)
			case err := <-errc:
				t.Fatalf("Stats(%s): %v", ct.Name, err)
			}
		}
		lines, lerrc := c.Logs(ctx, ct.ID, 3)
		for range 3 {
			select {
			case l := <-lines:
				t.Logf("%s log %s stderr=%v %.60q", ct.Name, l.Time.Format("15:04:05"), l.Stderr, l.Text)
			case err := <-lerrc:
				t.Fatalf("Logs(%s): %v", ct.Name, err)
			}
		}
		break
	}
}
