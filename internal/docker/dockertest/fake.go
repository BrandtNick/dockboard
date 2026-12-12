// Package dockertest provides an in-memory docker.Client for tests.
package dockertest

import (
	"context"
	"io"
	"sync"

	"github.com/BrandtNick/docker-cli-dashy/internal/docker"
)

type Fake struct {
	mu      sync.Mutex
	Items   []docker.Container
	Err     error
	Version string
	// Calls records actions as "start <id>", "stop <id>", "restart <id>",
	// "remove <id>" or "remove --force <id>".
	// Resource calls record as "rmi <id>", "rmi --force <id>", "rmv <name>",
	// "rmn <id>" and "prune <kind>", where kind is images, volumes,
	// networks, containers or build-cache, with " --all" for prune-all.
	Calls []string
	// EventFeeds feeds events by type; "container" exists from the start.
	EventFeeds map[string]chan docker.Event
	// StatsFeeds holds one channel per container ID; tests send samples on
	// it and close it to end the stream. Missing IDs get a stream that ends
	// immediately.
	StatsFeeds map[string]chan docker.Stats
	// LogFeeds works like StatsFeeds for log lines.
	LogFeeds map[string]chan docker.LogLine

	ImageList   []docker.Image
	ImageUsage  docker.Usage
	VolumeList  []docker.Volume
	VolumeUsage docker.Usage
	NetworkList []docker.Network
	// PruneResult is returned by every Prune call.
	PruneResult     docker.Pruned
	BuildCacheUsage docker.Usage

	statsOpened []string
}

var _ docker.Client = (*Fake)(nil)

func New(items ...docker.Container) *Fake {
	return &Fake{
		Items:      items,
		Version:    "29.0.0-test",
		EventFeeds: map[string]chan docker.Event{"container": make(chan docker.Event, 16)},
		StatsFeeds: map[string]chan docker.Stats{},
		LogFeeds:   map[string]chan docker.LogLine{},
	}
}

func (f *Fake) ServerVersion(context.Context) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.Version, f.Err
}

func (f *Fake) Containers(context.Context) ([]docker.Container, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.Err != nil {
		return nil, f.Err
	}
	return append([]docker.Container(nil), f.Items...), nil
}

// Events serves the feed for the first type that has one. A subscription
// with no feed stays open until ctx ends.
func (f *Fake) Events(ctx context.Context, types ...string) (<-chan docker.Event, <-chan error) {
	f.mu.Lock()
	var feed chan docker.Event
	for _, t := range types {
		if ch, ok := f.EventFeeds[t]; ok && feed == nil {
			feed = ch
		}
	}
	f.mu.Unlock()
	if feed == nil {
		feed = make(chan docker.Event)
	}
	return relay(ctx, feed, true)
}

func (f *Fake) Stats(ctx context.Context, id string) (<-chan docker.Stats, <-chan error) {
	f.mu.Lock()
	feed, ok := f.StatsFeeds[id]
	f.statsOpened = append(f.statsOpened, id)
	f.mu.Unlock()
	return relay(ctx, feed, ok)
}

func (f *Fake) Logs(ctx context.Context, id string, _ int) (<-chan docker.LogLine, <-chan error) {
	f.mu.Lock()
	feed, ok := f.LogFeeds[id]
	f.mu.Unlock()
	return relay(ctx, feed, ok)
}

// relay forwards a test feed until it closes (io.EOF) or ctx ends. Without
// a feed the stream ends at once.
func relay[T any](ctx context.Context, feed <-chan T, ok bool) (<-chan T, <-chan error) {
	out := make(chan T)
	errc := make(chan error, 1)
	go func() {
		defer close(out)
		if !ok {
			errc <- io.EOF
			return
		}
		for {
			select {
			case v, open := <-feed:
				if !open {
					errc <- io.EOF
					return
				}
				select {
				case out <- v:
				case <-ctx.Done():
					errc <- ctx.Err()
					return
				}
			case <-ctx.Done():
				errc <- ctx.Err()
				return
			}
		}
	}()
	return out, errc
}

func (f *Fake) record(call string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Calls = append(f.Calls, call)
	return f.Err
}

func (f *Fake) Start(_ context.Context, id string) error   { return f.record("start " + id) }
func (f *Fake) Stop(_ context.Context, id string) error    { return f.record("stop " + id) }
func (f *Fake) Restart(_ context.Context, id string) error { return f.record("restart " + id) }

func (f *Fake) Remove(_ context.Context, id string, force bool) error {
	if force {
		return f.record("remove --force " + id)
	}
	return f.record("remove " + id)
}

func (f *Fake) Close() error { return nil }

func (f *Fake) Images(context.Context) ([]docker.Image, docker.Usage, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.Err != nil {
		return nil, docker.Usage{}, f.Err
	}
	return append([]docker.Image(nil), f.ImageList...), f.ImageUsage, nil
}

func (f *Fake) Volumes(context.Context) ([]docker.Volume, docker.Usage, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.Err != nil {
		return nil, docker.Usage{}, f.Err
	}
	return append([]docker.Volume(nil), f.VolumeList...), f.VolumeUsage, nil
}

func (f *Fake) Networks(context.Context) ([]docker.Network, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.Err != nil {
		return nil, f.Err
	}
	return append([]docker.Network(nil), f.NetworkList...), nil
}

func (f *Fake) RemoveImage(_ context.Context, id string, force bool) error {
	if force {
		return f.record("rmi --force " + id)
	}
	return f.record("rmi " + id)
}

func (f *Fake) RemoveVolume(_ context.Context, name string, _ bool) error {
	return f.record("rmv " + name)
}

func (f *Fake) RemoveNetwork(_ context.Context, id string) error { return f.record("rmn " + id) }

func (f *Fake) PruneImages(_ context.Context, all bool) (docker.Pruned, error) {
	if all {
		return f.prune("images --all")
	}
	return f.prune("images")
}

func (f *Fake) PruneVolumes(_ context.Context, all bool) (docker.Pruned, error) {
	if all {
		return f.prune("volumes --all")
	}
	return f.prune("volumes")
}

func (f *Fake) PruneNetworks(context.Context) (docker.Pruned, error)   { return f.prune("networks") }
func (f *Fake) PruneContainers(context.Context) (docker.Pruned, error) { return f.prune("containers") }
func (f *Fake) PruneBuildCache(context.Context) (docker.Pruned, error) { return f.prune("build-cache") }

func (f *Fake) ComposeUp(_ context.Context, c docker.Compose) error {
	return f.record("compose up " + c.Project)
}

func (f *Fake) ComposeDown(_ context.Context, project string) error {
	return f.record("compose down " + project)
}

func (f *Fake) BuildCache(context.Context) (docker.Usage, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.BuildCacheUsage, f.Err
}

func (f *Fake) prune(kind string) (docker.Pruned, error) {
	if err := f.record("prune " + kind); err != nil {
		return docker.Pruned{}, err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.PruneResult, nil
}

// SetErr makes every following call fail with err (nil clears it).
func (f *Fake) SetErr(err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Err = err
}

// StatsOpened lists the container IDs Stats was called for, in order.
func (f *Fake) StatsOpened() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.statsOpened...)
}

func (f *Fake) CallLog() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.Calls...)
}
