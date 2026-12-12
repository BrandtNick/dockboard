package docker

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"time"

	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/client"
)

type Stats struct {
	Time       time.Time
	CPUPercent float64
	MemUsage   uint64
	MemLimit   uint64
}

// Stats streams resource usage for one container, about once a second,
// until ctx is cancelled or the container stops. The error channel receives
// one value when the stream ends.
func (s sdkClient) Stats(ctx context.Context, id string) (<-chan Stats, <-chan error) {
	out := make(chan Stats)
	errc := make(chan error, 1)
	go func() {
		defer close(out)
		res, err := s.c.ContainerStats(ctx, id, client.ContainerStatsOptions{Stream: true})
		if err != nil {
			errc <- err
			return
		}
		defer func() { _ = res.Body.Close() }()

		dec := json.NewDecoder(res.Body)
		for {
			var raw container.StatsResponse
			if err := dec.Decode(&raw); err != nil {
				if errors.Is(err, io.EOF) && ctx.Err() != nil {
					err = ctx.Err()
				}
				errc <- err
				return
			}
			select {
			case out <- fromStatsResponse(raw):
			case <-ctx.Done():
				errc <- ctx.Err()
				return
			}
		}
	}()
	return out, errc
}

// fromStatsResponse computes the same figures as `docker stats`: CPU as a
// percentage of one core (so 4 busy cores read 400%), and memory without
// the reclaimable page cache.
func fromStatsResponse(r container.StatsResponse) Stats {
	return Stats{
		Time:       r.Read,
		CPUPercent: cpuPercent(r.CPUStats, r.PreCPUStats),
		MemUsage:   memUsage(r.MemoryStats),
		MemLimit:   r.MemoryStats.Limit,
	}
}

// cpuPercent is 0 for the first sample of a stream, which has no previous
// reading to compare against.
func cpuPercent(cur, prev container.CPUStats) float64 {
	if prev.SystemUsage == 0 || cur.CPUUsage.TotalUsage < prev.CPUUsage.TotalUsage || cur.SystemUsage <= prev.SystemUsage {
		return 0
	}
	cpuDelta := float64(cur.CPUUsage.TotalUsage - prev.CPUUsage.TotalUsage)
	sysDelta := float64(cur.SystemUsage - prev.SystemUsage)
	cpus := float64(cur.OnlineCPUs)
	if cpus == 0 {
		cpus = float64(len(cur.CPUUsage.PercpuUsage))
	}
	return cpuDelta / sysDelta * cpus * 100
}

func memUsage(m container.MemoryStats) uint64 {
	// cgroup v2 reports inactive_file, cgroup v1 total_inactive_file.
	for _, k := range []string{"inactive_file", "total_inactive_file"} {
		if v, ok := m.Stats[k]; ok && v < m.Usage {
			return m.Usage - v
		}
	}
	return m.Usage
}
