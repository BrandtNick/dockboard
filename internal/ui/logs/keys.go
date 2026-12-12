package logs

import (
	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/viewport"
)

type keyMap struct {
	Follow     key.Binding
	Timestamps key.Binding
	Wrap       key.Binding
	Top        key.Binding
	Bottom     key.Binding
	Search     key.Binding
	NextMatch  key.Binding
	PrevMatch  key.Binding
	Back       key.Binding
	Scroll     key.Binding
}

func defaultKeyMap() keyMap {
	return keyMap{
		Follow:     key.NewBinding(key.WithKeys("f"), key.WithHelp("f", "follow")),
		Timestamps: key.NewBinding(key.WithKeys("t"), key.WithHelp("t", "timestamps")),
		Wrap:       key.NewBinding(key.WithKeys("w"), key.WithHelp("w", "wrap")),
		Top:        key.NewBinding(key.WithKeys("home", "g"), key.WithHelp("g", "top")),
		Bottom:     key.NewBinding(key.WithKeys("end", "G"), key.WithHelp("G", "bottom")),
		Search:     key.NewBinding(key.WithKeys("/"), key.WithHelp("/", "search")),
		NextMatch:  key.NewBinding(key.WithKeys("n"), key.WithHelp("n/N", "next/prev match")),
		PrevMatch:  key.NewBinding(key.WithKeys("N")),
		// Back is handled by the page that owns the viewer.
		Back:   key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "back")),
		Scroll: key.NewBinding(key.WithKeys("up"), key.WithHelp("↑↓/pgup/pgdn", "scroll")),
	}
}

// viewportKeys are the viewport's pager keys minus letters this viewer uses
// for itself (f, d, u, b).
func viewportKeys() viewport.KeyMap {
	k := viewport.DefaultKeyMap()
	k.PageDown.SetKeys("pgdown", "space")
	k.PageUp.SetKeys("pgup")
	k.HalfPageDown.SetKeys("ctrl+d")
	k.HalfPageUp.SetKeys("ctrl+u")
	return k
}

func (m Model) ShortHelp() []key.Binding {
	return []key.Binding{m.keys.Back, m.keys.Follow, m.keys.Search, m.keys.Wrap}
}

func (m Model) FullHelp() [][]key.Binding {
	k := m.keys
	return [][]key.Binding{
		{k.Scroll, k.Top, k.Bottom, k.Follow},
		{k.Search, k.NextMatch, k.Timestamps, k.Wrap, k.Back},
	}
}
