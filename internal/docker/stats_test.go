package docker

import (
	"math"
	"testing"

	"github.com/moby/moby/api/types/container"
)

func cpu(total, system uint64, online uint32) container.CPUStats {
	return container.CPUStats{
		CPUUsage:    container.CPUUsage{TotalUsage: total},
		SystemUsage: system,
		OnlineCPUs:  online,
	}
}

func TestCPUPercent(t *testing.T) {
	for _, tc := range []struct {
		name      string
		cur, prev container.CPUStats
		want      float64
	}{
		{"one of four cores busy", cpu(1_250, 10_000, 4), cpu(0, 5_000, 4), 100},
		{"quarter of one core", cpu(1_000, 20_000, 2), cpu(500, 16_000, 2), 25},
		{"no previous sample", cpu(1_000, 10_000, 4), container.CPUStats{}, 0},
		{"system clock did not advance", cpu(2_000, 10_000, 4), cpu(1_000, 10_000, 4), 0},
		{"counter reset", cpu(100, 20_000, 4), cpu(1_000, 10_000, 4), 0},
		{"online cpus missing", container.CPUStats{
			CPUUsage:    container.CPUUsage{TotalUsage: 500, PercpuUsage: []uint64{1, 2}},
			SystemUsage: 2_000,
		}, cpu(0, 1_000, 0), 100},
	} {
		if got := cpuPercent(tc.cur, tc.prev); math.Abs(got-tc.want) > 1e-9 {
			t.Errorf("%s: got %.2f%%, want %.2f%%", tc.name, got, tc.want)
		}
	}
}

func TestMemUsageSubtractsPageCache(t *testing.T) {
	for _, tc := range []struct {
		name string
		m    container.MemoryStats
		want uint64
	}{
		{"cgroup v2", container.MemoryStats{Usage: 1000, Stats: map[string]uint64{"inactive_file": 300}}, 700},
		{"cgroup v1", container.MemoryStats{Usage: 1000, Stats: map[string]uint64{"total_inactive_file": 100}}, 900},
		{"no cache figure", container.MemoryStats{Usage: 1000}, 1000},
		{"cache larger than usage", container.MemoryStats{Usage: 100, Stats: map[string]uint64{"inactive_file": 300}}, 100},
	} {
		if got := memUsage(tc.m); got != tc.want {
			t.Errorf("%s: got %d, want %d", tc.name, got, tc.want)
		}
	}
}
