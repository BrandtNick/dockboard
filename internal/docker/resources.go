package docker

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/api/types/image"
	"github.com/moby/moby/api/types/network"
	"github.com/moby/moby/api/types/volume"
	"github.com/moby/moby/client"
)

type Image struct {
	ID         string
	Repo       string // "<none>" when untagged
	Tag        string // "<none>" when untagged
	Size       int64
	Created    time.Time
	Containers int64 // containers using the image, -1 if unknown
}

// Dangling is an untagged image left behind by a rebuild or re-pull.
func (i Image) Dangling() bool { return i.Repo == "<none>" }

type Volume struct {
	Name       string
	Driver     string
	Mountpoint string
	Created    time.Time
	Size       int64 // -1 if the driver does not report it
	RefCount   int64 // containers using the volume, -1 if unknown
}

type Network struct {
	ID         string
	Name       string
	Driver     string
	Scope      string
	Subnet     string
	Containers int
}

// Builtin networks are created by the daemon and cannot be removed.
func (n Network) Builtin() bool {
	return n.Name == "bridge" || n.Name == "host" || n.Name == "none"
}

// Usage is the disk summary for one kind of resource.
type Usage struct {
	Count       int64
	Active      int64
	Size        int64
	Reclaimable int64
}

// Pruned reports what a prune removed.
type Pruned struct {
	Count     int
	Reclaimed uint64
}

func (s sdkClient) Images(ctx context.Context) ([]Image, Usage, error) {
	du, err := s.c.DiskUsage(ctx, client.DiskUsageOptions{Images: true, Verbose: true})
	if err != nil {
		return nil, Usage{}, err
	}
	var out []Image
	for _, it := range du.Images.Items {
		out = append(out, fromImageSummary(it)...)
	}
	slices.SortFunc(out, func(a, b Image) int {
		return strings.Compare(a.Repo+":"+a.Tag, b.Repo+":"+b.Tag)
	})
	u := du.Images
	return out, Usage{Count: u.TotalCount, Active: u.ActiveCount, Size: u.TotalSize, Reclaimable: u.Reclaimable}, nil
}

// fromImageSummary returns one row per tag, like `docker images`.
func fromImageSummary(s image.Summary) []Image {
	base := Image{
		ID:         s.ID,
		Size:       s.Size,
		Created:    time.Unix(s.Created, 0),
		Containers: s.Containers,
	}
	var out []Image
	for _, ref := range s.RepoTags {
		if ref == "<none>:<none>" {
			continue
		}
		i := base
		// Split on the last colon so registry ports (host:5000/app:1) survive.
		if at := strings.LastIndex(ref, ":"); at > strings.LastIndex(ref, "/") {
			i.Repo, i.Tag = ref[:at], ref[at+1:]
		} else {
			i.Repo, i.Tag = ref, "latest"
		}
		out = append(out, i)
	}
	if len(out) == 0 {
		base.Repo, base.Tag = "<none>", "<none>"
		out = append(out, base)
	}
	return out
}

func (s sdkClient) Volumes(ctx context.Context) ([]Volume, Usage, error) {
	du, err := s.c.DiskUsage(ctx, client.DiskUsageOptions{Volumes: true, Verbose: true})
	if err != nil {
		return nil, Usage{}, err
	}
	out := make([]Volume, 0, len(du.Volumes.Items))
	for _, v := range du.Volumes.Items {
		out = append(out, fromVolume(v))
	}
	slices.SortFunc(out, func(a, b Volume) int { return strings.Compare(a.Name, b.Name) })
	u := du.Volumes
	return out, Usage{Count: u.TotalCount, Active: u.ActiveCount, Size: u.TotalSize, Reclaimable: u.Reclaimable}, nil
}

func fromVolume(v volume.Volume) Volume {
	out := Volume{Name: v.Name, Driver: v.Driver, Mountpoint: v.Mountpoint, Size: -1, RefCount: -1}
	if t, err := time.Parse(time.RFC3339, v.CreatedAt); err == nil {
		out.Created = t
	}
	if v.UsageData != nil {
		out.Size, out.RefCount = v.UsageData.Size, v.UsageData.RefCount
	}
	return out
}

func (s sdkClient) Networks(ctx context.Context) ([]Network, error) {
	nets, err := s.c.NetworkList(ctx, client.NetworkListOptions{})
	if err != nil {
		return nil, err
	}
	ctrs, err := s.c.ContainerList(ctx, client.ContainerListOptions{All: true})
	if err != nil {
		return nil, err
	}
	attached := attachedCounts(ctrs.Items)
	out := make([]Network, 0, len(nets.Items))
	for _, n := range nets.Items {
		out = append(out, fromNetwork(n, attached[n.Name]))
	}
	slices.SortFunc(out, func(a, b Network) int { return strings.Compare(a.Name, b.Name) })
	return out, nil
}

// attachedCounts counts containers per network name. The network list does
// not include its containers, so they are counted from the container side.
func attachedCounts(ctrs []container.Summary) map[string]int {
	counts := map[string]int{}
	for _, c := range ctrs {
		if c.NetworkSettings == nil {
			continue
		}
		for name := range c.NetworkSettings.Networks {
			counts[name]++
		}
	}
	return counts
}

func fromNetwork(n network.Summary, containers int) Network {
	var subnets []string
	for _, cfg := range n.IPAM.Config {
		if cfg.Subnet.IsValid() {
			subnets = append(subnets, cfg.Subnet.String())
		}
	}
	return Network{
		ID:         n.ID,
		Name:       n.Name,
		Driver:     n.Driver,
		Scope:      n.Scope,
		Subnet:     strings.Join(subnets, ", "),
		Containers: containers,
	}
}

func (s sdkClient) RemoveImage(ctx context.Context, id string, force bool) error {
	_, err := s.c.ImageRemove(ctx, id, client.ImageRemoveOptions{Force: force, PruneChildren: true})
	return err
}

func (s sdkClient) RemoveVolume(ctx context.Context, name string, force bool) error {
	_, err := s.c.VolumeRemove(ctx, name, client.VolumeRemoveOptions{Force: force})
	return err
}

func (s sdkClient) RemoveNetwork(ctx context.Context, id string) error {
	_, err := s.c.NetworkRemove(ctx, id, client.NetworkRemoveOptions{})
	return err
}

// PruneImages removes dangling images, like `docker image prune`, or with
// all every image no container uses, like `docker image prune -a`.
func (s sdkClient) PruneImages(ctx context.Context, all bool) (Pruned, error) {
	opts := client.ImagePruneOptions{}
	if all {
		opts.Filters = make(client.Filters).Add("dangling", "false")
	}
	res, err := s.c.ImagePrune(ctx, opts)
	if err != nil {
		return Pruned{}, err
	}
	return Pruned{Count: len(res.Report.ImagesDeleted), Reclaimed: res.Report.SpaceReclaimed}, nil
}

// PruneVolumes removes unused anonymous volumes, like `docker volume prune`,
// or with all unused named volumes too, like `docker volume prune -a`.
func (s sdkClient) PruneVolumes(ctx context.Context, all bool) (Pruned, error) {
	res, err := s.c.VolumePrune(ctx, client.VolumePruneOptions{All: all})
	if err != nil {
		return Pruned{}, err
	}
	return Pruned{Count: len(res.Report.VolumesDeleted), Reclaimed: res.Report.SpaceReclaimed}, nil
}

// PruneNetworks removes custom networks no container uses.
func (s sdkClient) PruneNetworks(ctx context.Context) (Pruned, error) {
	res, err := s.c.NetworkPrune(ctx, client.NetworkPruneOptions{})
	if err != nil {
		return Pruned{}, err
	}
	return Pruned{Count: len(res.Report.NetworksDeleted)}, nil
}

// PruneContainers removes all stopped containers.
func (s sdkClient) PruneContainers(ctx context.Context) (Pruned, error) {
	res, err := s.c.ContainerPrune(ctx, client.ContainerPruneOptions{})
	if err != nil {
		return Pruned{}, err
	}
	return Pruned{Count: len(res.Report.ContainersDeleted), Reclaimed: res.Report.SpaceReclaimed}, nil
}

// PruneBuildCache removes build cache no image refers to.
func (s sdkClient) PruneBuildCache(ctx context.Context) (Pruned, error) {
	res, err := s.c.BuildCachePrune(ctx, client.BuildCachePruneOptions{})
	if err != nil {
		return Pruned{}, err
	}
	return Pruned{Count: len(res.Report.CachesDeleted), Reclaimed: res.Report.SpaceReclaimed}, nil
}

func (s sdkClient) BuildCache(ctx context.Context) (Usage, error) {
	du, err := s.c.DiskUsage(ctx, client.DiskUsageOptions{BuildCache: true})
	if err != nil {
		return Usage{}, err
	}
	b := du.BuildCache
	return Usage{Count: b.TotalCount, Active: b.ActiveCount, Size: b.TotalSize, Reclaimable: b.Reclaimable}, nil
}

// SystemPruned breaks down what SystemPrune removed.
type SystemPruned struct {
	Containers, Networks, Images, BuildCache Pruned
}

func (p SystemPruned) Reclaimed() uint64 {
	return p.Containers.Reclaimed + p.Images.Reclaimed + p.BuildCache.Reclaimed
}

// SystemPrune does what `docker system prune` does: stopped containers,
// unused networks, dangling images and unused build cache, in that order
// so each step frees what the next can then remove. Volumes are kept. It
// stops at the first error and reports what it removed so far.
func SystemPrune(ctx context.Context, c Client) (SystemPruned, error) {
	var p SystemPruned
	var err error
	if p.Containers, err = c.PruneContainers(ctx); err != nil {
		return p, fmt.Errorf("containers: %w", err)
	}
	if p.Networks, err = c.PruneNetworks(ctx); err != nil {
		return p, fmt.Errorf("networks: %w", err)
	}
	if p.Images, err = c.PruneImages(ctx, false); err != nil {
		return p, fmt.Errorf("images: %w", err)
	}
	if p.BuildCache, err = c.PruneBuildCache(ctx); err != nil {
		return p, fmt.Errorf("build cache: %w", err)
	}
	return p, nil
}
