package containers

import "charm.land/bubbles/v2/key"

type keyMap struct {
	Up          key.Binding
	Down        key.Binding
	PageUp      key.Binding
	PageDown    key.Binding
	Top         key.Binding
	Bottom      key.Binding
	Start       key.Binding
	Stop        key.Binding
	Restart     key.Binding
	Delete      key.Binding
	Shell       key.Binding
	Filter      key.Binding
	ClearFilter key.Binding
	Panel       key.Binding
	Logs        key.Binding

	Sort      key.Binding
	SortFlip  key.Binding
	Group     key.Binding
	Fold      key.Binding
	ComposeUp key.Binding

	StopAll       key.Binding
	RestartAll    key.Binding
	RemoveStopped key.Binding
}

func defaultKeyMap() keyMap {
	return keyMap{
		Up:          key.NewBinding(key.WithKeys("up", "k"), key.WithHelp("↑/k", "up")),
		Down:        key.NewBinding(key.WithKeys("down", "j"), key.WithHelp("↓/j", "down")),
		PageUp:      key.NewBinding(key.WithKeys("pgup", "ctrl+u"), key.WithHelp("pgup", "page up")),
		PageDown:    key.NewBinding(key.WithKeys("pgdown", "ctrl+d"), key.WithHelp("pgdn", "page down")),
		Top:         key.NewBinding(key.WithKeys("home", "g"), key.WithHelp("g", "top")),
		Bottom:      key.NewBinding(key.WithKeys("end", "G"), key.WithHelp("G", "bottom")),
		Start:       key.NewBinding(key.WithKeys("s"), key.WithHelp("s", "start")),
		Stop:        key.NewBinding(key.WithKeys("x"), key.WithHelp("x", "stop")),
		Restart:     key.NewBinding(key.WithKeys("r"), key.WithHelp("r", "restart")),
		Delete:      key.NewBinding(key.WithKeys("d"), key.WithHelp("d", "delete")),
		Shell:       key.NewBinding(key.WithKeys("e"), key.WithHelp("e", "shell")),
		Filter:      key.NewBinding(key.WithKeys("/"), key.WithHelp("/", "filter")),
		ClearFilter: key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "clear filter")),
		Panel:       key.NewBinding(key.WithKeys("p"), key.WithHelp("p", "stats panel")),
		Logs:        key.NewBinding(key.WithKeys("l"), key.WithHelp("l", "logs")),

		Sort:      key.NewBinding(key.WithKeys("o"), key.WithHelp("o", "sort by next column")),
		SortFlip:  key.NewBinding(key.WithKeys("O"), key.WithHelp("O", "reverse sort")),
		Group:     key.NewBinding(key.WithKeys("c"), key.WithHelp("c", "group by compose")),
		Fold:      key.NewBinding(key.WithKeys("enter", "space"), key.WithHelp("enter", "fold project")),
		ComposeUp: key.NewBinding(key.WithKeys("u"), key.WithHelp("u", "compose up")),

		StopAll:       key.NewBinding(key.WithKeys("X"), key.WithHelp("X", "stop all shown")),
		RestartAll:    key.NewBinding(key.WithKeys("R"), key.WithHelp("R", "restart all shown")),
		RemoveStopped: key.NewBinding(key.WithKeys("D"), key.WithHelp("D", "remove stopped shown")),
	}
}

func (m Model) ShortHelp() []key.Binding {
	if m.logsOpen {
		return m.logsView.ShortHelp()
	}
	return []key.Binding{m.keys.Start, m.keys.Stop, m.keys.Restart, m.keys.Delete, m.keys.Shell, m.keys.Logs, m.keys.Filter}
}

func (m Model) FullHelp() [][]key.Binding {
	if m.logsOpen {
		return m.logsView.FullHelp()
	}
	k := m.keys
	return [][]key.Binding{
		{k.Up, k.Down, k.PageUp, k.PageDown, k.Top, k.Bottom},
		{k.Start, k.Stop, k.Restart, k.Delete, k.Shell, k.Logs},
		{k.StopAll, k.RestartAll, k.RemoveStopped},
		{k.Sort, k.SortFlip, k.Group, k.Fold, k.ComposeUp},
		{k.Filter, k.ClearFilter, k.Panel},
	}
}
