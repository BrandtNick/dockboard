package resources

import (
	"context"
	"fmt"
	"strings"
	"time"

	"charm.land/lipgloss/v2"

	"github.com/BrandtNick/docker-cli-dashy/internal/docker"
	"github.com/BrandtNick/docker-cli-dashy/internal/metrics"
	"github.com/BrandtNick/docker-cli-dashy/internal/theme"
	"github.com/BrandtNick/docker-cli-dashy/internal/ui/components"
)

// Images lists images one row per tag.
func Images(th theme.Theme) Spec {
	st := th.Styles
	return Spec{
		Title:     "Images",
		Noun:      "image",
		EventType: "image",
		Columns: []components.Column{
			{Title: "REPOSITORY", Width: 16, Flex: 4},
			{Title: "TAG", Width: 10, Flex: 1},
			{Title: "ID", Width: 12, DropOrder: 3},
			{Title: "SIZE", Width: 7},
			{Title: "CREATED", Width: 14, DropOrder: 2},
			{Title: "IN USE", Width: 8, DropOrder: 1},
			{Title: "VULNS", Width: 12},
		},
		Load: func(ctx context.Context, c docker.Client) ([]Item, string, error) {
			imgs, usage, err := c.Images(ctx)
			if err != nil {
				return nil, "", err
			}
			now := time.Now()
			items := make([]Item, len(imgs))
			for i, im := range imgs {
				items[i] = imageItem(im, st, th.Palette, now)
			}
			summary := usageSummary("image", usage)
			if bc, err := c.BuildCache(ctx); err == nil && bc.Count > 0 {
				summary += fmt.Sprintf(" · build cache %s (%s reclaimable)",
					metrics.Bytes(uint64(max(bc.Size, 0))), metrics.Bytes(uint64(max(bc.Reclaimable, 0))))
			}
			return items, summary, nil
		},
		Delete: func(ctx context.Context, c docker.Client, it Item) error {
			return c.RemoveImage(ctx, it.Key, false)
		},
		Prune: func(ctx context.Context, c docker.Client) (docker.Pruned, error) {
			return c.PruneImages(ctx, false)
		},
		PruneBody: "Removes dangling images: untagged layers left behind by rebuilds and re-pulls. Tagged images are kept.",
		PruneAll: func(ctx context.Context, c docker.Client) (docker.Pruned, error) {
			return c.PruneImages(ctx, true)
		},
		PruneAllBody: func(count int, size int64) string {
			return fmt.Sprintf("Removes %d %s no container uses, tagged ones included, up to %s. "+
				"Layers shared with images still in use are kept. Pull or rebuild to get them back.",
				count, plural(count, "image"), metrics.Bytes(uint64(size)))
		},
		SystemPrune: true,
		Scan:        true,
		Sorts:       []Sort{byName(0), bySize(3), byCreated(4), byUses(5)},
	}
}

func imageItem(im docker.Image, st theme.Styles, p theme.Palette, now time.Time) Item {
	id := shortID(im.ID)
	ref := im.Repo + ":" + im.Tag
	// Tagged rows delete by reference, which untags just this row (and
	// removes the image with its last tag). Dangling rows delete by ID.
	it := Item{Key: ref, Label: ref, Search: ref + " " + id, ID: im.ID, Size: im.Size, InUse: im.Containers > 0,
		Created: im.Created, Uses: im.Containers}
	repo := components.Cell{Text: im.Repo, Style: st.Text}
	if im.Dangling() {
		it.Key, it.Label, it.Unnamed = im.ID, id, true
		repo = components.Cell{Text: "<none>", Style: lipgloss.NewStyle().Foreground(p.Warning)}
	}
	if im.Containers > 0 {
		it.Warning = fmt.Sprintf("Used by %d %s. Docker refuses to remove it until %s removed.",
			im.Containers, plural(int(im.Containers), "container"), pick(im.Containers == 1, "it is", "they are"))
	}
	it.Cells = []components.Cell{
		repo,
		{Text: im.Tag, Style: st.Muted},
		{Text: id, Style: st.Muted},
		{Text: metrics.Bytes(uint64(max(im.Size, 0))), Style: st.Text},
		{Text: metrics.Ago(im.Created, now), Style: st.Muted},
		inUseCell(im.Containers, st),
		{}, // VULNS, filled in by the page
	}
	return it
}

// shortID trims "sha256:" and shortens to 12 characters, like the docker CLI.
func shortID(id string) string {
	id = strings.TrimPrefix(id, "sha256:")
	if len(id) > 12 {
		return id[:12]
	}
	return id
}

func inUseCell(n int64, st theme.Styles) components.Cell {
	switch {
	case n > 0:
		return components.Cell{Text: fmt.Sprintf("● %d", n), Style: st.Success}
	case n == 0:
		return components.Cell{Text: "○", Style: st.Muted}
	}
	return components.Cell{Text: "?", Style: st.Muted}
}

// usageSummary reads like "134 images · 84G · 75G reclaimable · 2 in use".
func usageSummary(noun string, u docker.Usage) string {
	return fmt.Sprintf("%d %s · %s · %s reclaimable · %d in use",
		u.Count, plural(int(u.Count), noun),
		metrics.Bytes(uint64(max(u.Size, 0))), metrics.Bytes(uint64(max(u.Reclaimable, 0))), u.Active)
}

func plural(n int, noun string) string {
	if n == 1 {
		return noun
	}
	return noun + "s"
}

func pick(cond bool, a, b string) string {
	if cond {
		return a
	}
	return b
}
