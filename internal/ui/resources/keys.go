package resources

import "charm.land/bubbles/v2/key"

var (
	filterAccept = key.NewBinding(key.WithKeys("enter"))
	filterCancel = key.NewBinding(key.WithKeys("esc"))
)

type keyMap struct {
	Up          key.Binding
	Down        key.Binding
	PageUp      key.Binding
	PageDown    key.Binding
	Top         key.Binding
	Bottom      key.Binding
	Delete      key.Binding
	Prune       key.Binding
	PruneAll    key.Binding
	SystemPrune key.Binding
	Scan        key.Binding
	Findings    key.Binding
	Filter      key.Binding
	ClearFilter key.Binding
	Sort        key.Binding
	SortFlip    key.Binding
}

func defaultKeyMap() keyMap {
	return keyMap{
		Up:          key.NewBinding(key.WithKeys("up", "k"), key.WithHelp("↑/k", "up")),
		Down:        key.NewBinding(key.WithKeys("down", "j"), key.WithHelp("↓/j", "down")),
		PageUp:      key.NewBinding(key.WithKeys("pgup", "ctrl+u"), key.WithHelp("pgup", "page up")),
		PageDown:    key.NewBinding(key.WithKeys("pgdown", "ctrl+d"), key.WithHelp("pgdn", "page down")),
		Top:         key.NewBinding(key.WithKeys("home", "g"), key.WithHelp("g", "top")),
		Bottom:      key.NewBinding(key.WithKeys("end", "G"), key.WithHelp("G", "bottom")),
		Delete:      key.NewBinding(key.WithKeys("d"), key.WithHelp("d", "delete")),
		Prune:       key.NewBinding(key.WithKeys("P"), key.WithHelp("P", "prune")),
		PruneAll:    key.NewBinding(key.WithKeys("A"), key.WithHelp("A", "prune all unused")),
		SystemPrune: key.NewBinding(key.WithKeys("S"), key.WithHelp("S", "system prune")),
		Scan:        key.NewBinding(key.WithKeys("v"), key.WithHelp("v", "scan for vulnerabilities")),
		Findings:    key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "show findings")),
		Filter:      key.NewBinding(key.WithKeys("/"), key.WithHelp("/", "filter")),
		ClearFilter: key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "clear filter")),
		Sort:        key.NewBinding(key.WithKeys("o"), key.WithHelp("o", "sort by next column")),
		SortFlip:    key.NewBinding(key.WithKeys("O"), key.WithHelp("O", "reverse sort")),
	}
}

func (m Model) ShortHelp() []key.Binding {
	return []key.Binding{m.keys.Delete, m.keys.Prune, m.keys.Filter}
}

func (m Model) FullHelp() [][]key.Binding {
	k := m.keys
	actions := []key.Binding{k.Delete, k.Prune}
	if m.spec.PruneAll != nil {
		actions = append(actions, k.PruneAll)
	}
	if m.spec.SystemPrune {
		actions = append(actions, k.SystemPrune)
	}
	if m.spec.Scan {
		actions = append(actions, k.Scan, k.Findings)
	}
	return [][]key.Binding{
		{k.Up, k.Down, k.PageUp, k.PageDown, k.Top, k.Bottom},
		append(actions, k.Filter, k.ClearFilter, k.Sort, k.SortFlip),
	}
}
