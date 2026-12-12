package resources

import (
	"context"
	"fmt"
	"regexp"
	"time"

	"github.com/BrandtNick/docker-cli-dashy/internal/docker"
	"github.com/BrandtNick/docker-cli-dashy/internal/metrics"
	"github.com/BrandtNick/docker-cli-dashy/internal/theme"
	"github.com/BrandtNick/docker-cli-dashy/internal/ui/components"
)

// anonymousName matches the random names Docker gives unnamed volumes.
var anonymousName = regexp.MustCompile(`^[0-9a-f]{64}$`)

func Volumes(th theme.Theme) Spec {
	st := th.Styles
	return Spec{
		Title:     "Volumes",
		Noun:      "volume",
		EventType: "volume",
		Columns: []components.Column{
			{Title: "NAME", Width: 20, Flex: 1},
			{Title: "DRIVER", Width: 8, DropOrder: 2},
			{Title: "SIZE", Width: 7},
			{Title: "CREATED", Width: 14, DropOrder: 1},
			{Title: "IN USE", Width: 8},
		},
		Load: func(ctx context.Context, c docker.Client) ([]Item, string, error) {
			vols, usage, err := c.Volumes(ctx)
			if err != nil {
				return nil, "", err
			}
			now := time.Now()
			items := make([]Item, len(vols))
			for i, v := range vols {
				items[i] = volumeItem(v, st, now)
			}
			return items, usageSummary("volume", usage), nil
		},
		Delete: func(ctx context.Context, c docker.Client, it Item) error {
			return c.RemoveVolume(ctx, it.Key, false)
		},
		Prune: func(ctx context.Context, c docker.Client) (docker.Pruned, error) {
			return c.PruneVolumes(ctx, false)
		},
		PruneBody: "Removes anonymous volumes that no container uses. Named volumes are kept.",
		PruneAll: func(ctx context.Context, c docker.Client) (docker.Pruned, error) {
			return c.PruneVolumes(ctx, true)
		},
		PruneAllBody: func(count int, size int64) string {
			return fmt.Sprintf("Removes %d unused %s, named ones included, holding %s. "+
				"Their data is deleted for good.", count, plural(count, "volume"), metrics.Bytes(uint64(size)))
		},
		Sorts: []Sort{byName(0), bySize(2), byCreated(3), byUses(4)},
	}
}

func volumeItem(v docker.Volume, st theme.Styles, now time.Time) Item {
	name := components.Cell{Text: v.Name, Style: st.Text}
	if anonymousName.MatchString(v.Name) {
		name.Style = st.Muted
	}
	size := components.Cell{Text: "?", Style: st.Muted}
	if v.Size >= 0 {
		size = components.Cell{Text: metrics.Bytes(uint64(v.Size)), Style: st.Text}
	}
	it := Item{
		ID:      v.Name,
		Size:    v.Size,
		InUse:   v.RefCount > 0,
		Created: v.Created,
		Uses:    v.RefCount,
		Unnamed: anonymousName.MatchString(v.Name),
		Key:     v.Name,
		Label:   v.Name,
		Search:  v.Name + " " + v.Driver,
		Cells: []components.Cell{
			name,
			{Text: v.Driver, Style: st.Muted},
			size,
			{Text: metrics.Ago(v.Created, now), Style: st.Muted},
			inUseCell(v.RefCount, st),
		},
	}
	if len(it.Label) > 24 {
		it.Label = it.Label[:12] + "…"
	}
	if v.RefCount > 0 {
		it.Warning = fmt.Sprintf("Used by %d %s. Docker refuses to remove it until %s removed.",
			v.RefCount, plural(int(v.RefCount), "container"), pick(v.RefCount == 1, "it is", "they are"))
	}
	return it
}
