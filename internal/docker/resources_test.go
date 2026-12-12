package docker

import (
	"context"
	"errors"
	"net/netip"
	"strings"
	"testing"

	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/api/types/image"
	"github.com/moby/moby/api/types/network"
	"github.com/moby/moby/api/types/volume"
)

func TestFromImageSummaryOneRowPerTag(t *testing.T) {
	rows := fromImageSummary(image.Summary{
		ID:         "sha256:abc",
		RepoTags:   []string{"app:1.4", "registry.local:5000/team/app:latest", "noversion"},
		Size:       100,
		Containers: 2,
	})
	want := [][2]string{{"app", "1.4"}, {"registry.local:5000/team/app", "latest"}, {"noversion", "latest"}}
	if len(rows) != len(want) {
		t.Fatalf("got %d rows, want %d: %+v", len(rows), len(want), rows)
	}
	for i, w := range want {
		if rows[i].Repo != w[0] || rows[i].Tag != w[1] || rows[i].Containers != 2 || rows[i].Dangling() {
			t.Errorf("row %d = %+v, want %s:%s", i, rows[i], w[0], w[1])
		}
	}
}

func TestFromImageSummaryDangling(t *testing.T) {
	for _, tags := range [][]string{nil, {"<none>:<none>"}} {
		rows := fromImageSummary(image.Summary{ID: "sha256:def", RepoTags: tags})
		if len(rows) != 1 || !rows[0].Dangling() || rows[0].Tag != "<none>" {
			t.Errorf("tags %v: got %+v, want one dangling row", tags, rows)
		}
	}
}

func TestFromVolume(t *testing.T) {
	v := fromVolume(volume.Volume{
		Name: "pgdata", Driver: "local", CreatedAt: "2026-12-01T10:00:00Z",
		UsageData: &volume.UsageData{Size: 4096, RefCount: 1},
	})
	if v.Size != 4096 || v.RefCount != 1 || v.Created.IsZero() {
		t.Fatalf("got %+v", v)
	}
	if v := fromVolume(volume.Volume{Name: "x"}); v.Size != -1 || v.RefCount != -1 {
		t.Fatalf("missing usage should read as unknown, got %+v", v)
	}
}

func TestNetworksCountAttachedContainers(t *testing.T) {
	counts := attachedCounts([]container.Summary{
		{NetworkSettings: &container.NetworkSettingsSummary{Networks: map[string]*network.EndpointSettings{"app_default": {}, "bridge": {}}}},
		{NetworkSettings: &container.NetworkSettingsSummary{Networks: map[string]*network.EndpointSettings{"app_default": {}}}},
		{},
	})
	if counts["app_default"] != 2 || counts["bridge"] != 1 {
		t.Fatalf("counts = %v", counts)
	}

	n := fromNetwork(network.Summary{Network: network.Network{
		Name: "app_default", Driver: "bridge",
		IPAM: network.IPAM{Config: []network.IPAMConfig{
			{Subnet: netip.MustParsePrefix("172.20.0.0/16")},
			{Subnet: netip.MustParsePrefix("fd00::/64")},
		}},
	}}, 2)
	if n.Subnet != "172.20.0.0/16, fd00::/64" || n.Containers != 2 || n.Builtin() {
		t.Fatalf("got %+v", n)
	}
	if !(Network{Name: "bridge"}).Builtin() {
		t.Fatal("bridge should be builtin")
	}
}

func TestSystemPruneOrderAndStopOnError(t *testing.T) {
	f := &orderClient{}
	p, err := SystemPrune(context.Background(), f)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"containers", "networks", "images", "build-cache"}
	if strings.Join(f.calls, ",") != strings.Join(want, ",") {
		t.Fatalf("order %v, want %v", f.calls, want)
	}
	if p.Reclaimed() != 300 {
		t.Fatalf("Reclaimed = %d, want 300 (containers + images + cache)", p.Reclaimed())
	}

	f = &orderClient{failOn: "images"}
	if _, err := SystemPrune(context.Background(), f); err == nil || !strings.HasPrefix(err.Error(), "images:") {
		t.Fatalf("err = %v, want one naming the images step", err)
	}
	if len(f.calls) != 3 {
		t.Fatalf("should stop after the failing step, ran %v", f.calls)
	}
}

// orderClient records which prunes ran. Only the prune methods are used.
type orderClient struct {
	Client
	calls  []string
	failOn string
}

func (o *orderClient) step(name string) (Pruned, error) {
	o.calls = append(o.calls, name)
	if name == o.failOn {
		return Pruned{}, errors.New("boom")
	}
	return Pruned{Count: 1, Reclaimed: 100}, nil
}

func (o *orderClient) PruneContainers(context.Context) (Pruned, error) { return o.step("containers") }
func (o *orderClient) PruneNetworks(context.Context) (Pruned, error)   { return o.step("networks") }
func (o *orderClient) PruneImages(_ context.Context, all bool) (Pruned, error) {
	if all {
		return o.step("images --all")
	}
	return o.step("images")
}
func (o *orderClient) PruneBuildCache(context.Context) (Pruned, error) { return o.step("build-cache") }
