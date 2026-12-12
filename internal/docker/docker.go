// Package docker wraps the Docker SDK behind a small interface so the UI can
// be tested against a fake.
package docker

import (
	"context"
	"fmt"
	"io"
	"slices"
	"strings"
	"time"

	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/client"
)

type Container struct {
	ID      string
	Name    string
	Image   string
	State   string
	Status  string
	Ports   string
	Created time.Time
	Compose Compose // zero if the container is not part of a Compose project
}

// Compose is the Compose project a container belongs to, read from the
// labels docker compose sets.
type Compose struct {
	Project     string
	Service     string
	WorkingDir  string
	ConfigFiles []string
}

const (
	labelProject     = "com.docker.compose.project"
	labelService     = "com.docker.compose.service"
	labelWorkingDir  = "com.docker.compose.project.working_dir"
	labelConfigFiles = "com.docker.compose.project.config_files"
)

func composeFromLabels(labels map[string]string) Compose {
	c := Compose{
		Project:    labels[labelProject],
		Service:    labels[labelService],
		WorkingDir: labels[labelWorkingDir],
	}
	if files := labels[labelConfigFiles]; files != "" {
		c.ConfigFiles = strings.Split(files, ",")
	}
	return c
}

type Event struct {
	Type   string // "container", "image", "volume" or "network"
	Action string
	ID     string
}

type Client interface {
	ServerVersion(ctx context.Context) (string, error)
	Containers(ctx context.Context) ([]Container, error)
	// Events streams daemon events of the given types until ctx is
	// cancelled. The error channel receives one value when the stream ends.
	Events(ctx context.Context, types ...string) (<-chan Event, <-chan error)
	// Stats streams resource usage for one container until ctx is cancelled
	// or the container stops. The error channel receives one value at the end.
	Stats(ctx context.Context, id string) (<-chan Stats, <-chan error)
	// Logs streams the last tail lines, then follows new output until ctx
	// is cancelled or the container stops. The error channel receives one
	// value at the end.
	Logs(ctx context.Context, id string, tail int) (<-chan LogLine, <-chan error)
	Start(ctx context.Context, id string) error
	Stop(ctx context.Context, id string) error
	Restart(ctx context.Context, id string) error
	Remove(ctx context.Context, id string, force bool) error

	Images(ctx context.Context) ([]Image, Usage, error)
	Volumes(ctx context.Context) ([]Volume, Usage, error)
	Networks(ctx context.Context) ([]Network, error)
	RemoveImage(ctx context.Context, id string, force bool) error
	RemoveVolume(ctx context.Context, name string, force bool) error
	RemoveNetwork(ctx context.Context, id string) error
	// PruneImages and PruneVolumes remove more with all; see the sdk docs.
	PruneImages(ctx context.Context, all bool) (Pruned, error)
	PruneVolumes(ctx context.Context, all bool) (Pruned, error)
	PruneNetworks(ctx context.Context) (Pruned, error)
	PruneContainers(ctx context.Context) (Pruned, error)
	PruneBuildCache(ctx context.Context) (Pruned, error)
	BuildCache(ctx context.Context) (Usage, error)

	// ComposeUp and ComposeDown shell out to `docker compose`.
	ComposeUp(ctx context.Context, c Compose) error
	ComposeDown(ctx context.Context, project string) error
	Close() error
}

type sdkClient struct {
	c *client.Client
}

// New connects using the standard DOCKER_HOST/DOCKER_* environment variables.
// It does not contact the daemon; the first call does.
func New() (Client, error) {
	c, err := client.New(client.FromEnv)
	if err != nil {
		return nil, fmt.Errorf("create docker client: %w", err)
	}
	return sdkClient{c: c}, nil
}

func (s sdkClient) ServerVersion(ctx context.Context) (string, error) {
	v, err := s.c.ServerVersion(ctx, client.ServerVersionOptions{})
	if err != nil {
		return "", err
	}
	return v.Version, nil
}

func (s sdkClient) Containers(ctx context.Context) ([]Container, error) {
	res, err := s.c.ContainerList(ctx, client.ContainerListOptions{All: true})
	if err != nil {
		return nil, err
	}
	out := make([]Container, 0, len(res.Items))
	for _, item := range res.Items {
		out = append(out, fromSummary(item))
	}
	slices.SortFunc(out, func(a, b Container) int { return strings.Compare(a.Name, b.Name) })
	return out, nil
}

func (s sdkClient) Events(ctx context.Context, types ...string) (<-chan Event, <-chan error) {
	res := s.c.Events(ctx, client.EventsListOptions{
		Filters: make(client.Filters).Add("type", types...),
	})
	out := make(chan Event)
	errc := make(chan error, 1)
	go func() {
		defer close(out)
		for {
			select {
			case m, ok := <-res.Messages:
				if !ok {
					errc <- io.EOF
					return
				}
				select {
				case out <- Event{Type: string(m.Type), Action: string(m.Action), ID: m.Actor.ID}:
				case <-ctx.Done():
					errc <- ctx.Err()
					return
				}
			case err := <-res.Err:
				errc <- err
				return
			case <-ctx.Done():
				errc <- ctx.Err()
				return
			}
		}
	}()
	return out, errc
}

func (s sdkClient) Start(ctx context.Context, id string) error {
	_, err := s.c.ContainerStart(ctx, id, client.ContainerStartOptions{})
	return err
}

func (s sdkClient) Stop(ctx context.Context, id string) error {
	_, err := s.c.ContainerStop(ctx, id, client.ContainerStopOptions{})
	return err
}

func (s sdkClient) Restart(ctx context.Context, id string) error {
	_, err := s.c.ContainerRestart(ctx, id, client.ContainerRestartOptions{})
	return err
}

func (s sdkClient) Remove(ctx context.Context, id string, force bool) error {
	_, err := s.c.ContainerRemove(ctx, id, client.ContainerRemoveOptions{Force: force})
	return err
}

func (s sdkClient) Close() error {
	return s.c.Close()
}

func fromSummary(s container.Summary) Container {
	name := s.ID
	if len(name) > 12 {
		name = name[:12]
	}
	if len(s.Names) > 0 {
		name = strings.TrimPrefix(s.Names[0], "/")
	}
	return Container{
		ID:      s.ID,
		Name:    name,
		Image:   s.Image,
		State:   string(s.State),
		Status:  s.Status,
		Ports:   formatPorts(s.Ports),
		Created: time.Unix(s.Created, 0),
		Compose: composeFromLabels(s.Labels),
	}
}

// formatPorts renders ports as "8080→80, 5432, 53/udp". The same mapping
// published on both IPv4 and IPv6 is shown once.
func formatPorts(ports []container.PortSummary) string {
	sorted := slices.Clone(ports)
	slices.SortFunc(sorted, func(a, b container.PortSummary) int {
		if a.PrivatePort != b.PrivatePort {
			return int(a.PrivatePort) - int(b.PrivatePort)
		}
		return int(a.PublicPort) - int(b.PublicPort)
	})
	var parts []string
	seen := map[string]bool{}
	for _, p := range sorted {
		s := fmt.Sprint(p.PrivatePort)
		if p.PublicPort != 0 {
			s = fmt.Sprintf("%d→%d", p.PublicPort, p.PrivatePort)
		}
		if p.Type != "" && p.Type != "tcp" {
			s += "/" + p.Type
		}
		if !seen[s] {
			seen[s] = true
			parts = append(parts, s)
		}
	}
	return strings.Join(parts, ", ")
}
