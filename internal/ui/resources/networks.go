package resources

import (
	"context"
	"fmt"

	"github.com/BrandtNick/docker-cli-dashy/internal/docker"
	"github.com/BrandtNick/docker-cli-dashy/internal/theme"
	"github.com/BrandtNick/docker-cli-dashy/internal/ui/components"
)

func Networks(th theme.Theme) Spec {
	st := th.Styles
	return Spec{
		Title:     "Networks",
		Noun:      "network",
		EventType: "network",
		Columns: []components.Column{
			{Title: "NAME", Width: 16, Flex: 3},
			{Title: "DRIVER", Width: 8},
			{Title: "SCOPE", Width: 6, DropOrder: 2},
			{Title: "SUBNET", Width: 14, Flex: 2, DropOrder: 1},
			{Title: "CONTAINERS", Width: 10},
		},
		Load: func(ctx context.Context, c docker.Client) ([]Item, string, error) {
			nets, err := c.Networks(ctx)
			if err != nil {
				return nil, "", err
			}
			items := make([]Item, len(nets))
			inUse := 0
			for i, n := range nets {
				items[i] = networkItem(n, st)
				if n.Containers > 0 {
					inUse++
				}
			}
			return items, fmt.Sprintf("%d %s · %d in use", len(nets), plural(len(nets), "network"), inUse), nil
		},
		Delete: func(ctx context.Context, c docker.Client, it Item) error {
			return c.RemoveNetwork(ctx, it.Key)
		},
		Prune: func(ctx context.Context, c docker.Client) (docker.Pruned, error) {
			return c.PruneNetworks(ctx)
		},
		PruneBody: "Removes custom networks that no container uses. bridge, host and none are kept.",
		Sorts:     []Sort{byName(0), byUses(4)},
	}
}

func networkItem(n docker.Network, st theme.Styles) Item {
	name := components.Cell{Text: n.Name, Style: st.Text}
	if n.Builtin() {
		name.Style = st.Muted
	}
	it := Item{
		Uses:   int64(n.Containers),
		Key:    n.ID,
		Label:  n.Name,
		Search: n.Name + " " + n.Driver + " " + n.Subnet,
		Cells: []components.Cell{
			name,
			{Text: n.Driver, Style: st.Muted},
			{Text: n.Scope, Style: st.Muted},
			{Text: n.Subnet, Style: st.Text},
			inUseCell(int64(n.Containers), st),
		},
	}
	if n.Builtin() {
		it.Protected = n.Name + " is built into Docker and cannot be removed"
	}
	if n.Containers > 0 {
		it.Warning = fmt.Sprintf("%d %s attached. Docker refuses to remove it until %s disconnected.",
			n.Containers, pick(n.Containers == 1, "container is", "containers are"), pick(n.Containers == 1, "it is", "they are"))
	}
	return it
}
