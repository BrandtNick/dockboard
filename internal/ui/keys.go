package ui

import (
	"charm.land/bubbles/v2/key"

	"github.com/BrandtNick/docker-cli-dashy/internal/ui/page"
)

type keyMap struct {
	NextTab key.Binding
	PrevTab key.Binding
	JumpTab key.Binding
	Theme   key.Binding
	Help    key.Binding
	Quit    key.Binding
	// ForceQuit works even while a page captures input.
	ForceQuit key.Binding
}

func defaultKeyMap() keyMap {
	return keyMap{
		NextTab:   key.NewBinding(key.WithKeys("tab"), key.WithHelp("tab", "next tab")),
		PrevTab:   key.NewBinding(key.WithKeys("shift+tab"), key.WithHelp("shift+tab", "prev tab")),
		JumpTab:   key.NewBinding(key.WithKeys("1", "2", "3", "4"), key.WithHelp("1-4", "go to tab")),
		Theme:     key.NewBinding(key.WithKeys("T"), key.WithHelp("T", "next theme")),
		Help:      key.NewBinding(key.WithKeys("?"), key.WithHelp("?", "help")),
		Quit:      key.NewBinding(key.WithKeys("q", "ctrl+c"), key.WithHelp("q", "quit")),
		ForceQuit: key.NewBinding(key.WithKeys("ctrl+c")),
	}
}

func (k keyMap) ShortHelp() []key.Binding {
	return []key.Binding{k.NextTab, k.Help, k.Quit}
}

func (k keyMap) FullHelp() [][]key.Binding {
	return [][]key.Binding{
		{k.NextTab, k.PrevTab, k.JumpTab},
		{k.Theme, k.Help, k.Quit},
	}
}

// pageKeys merges the active page's keys in front of the global ones.
type pageKeys struct {
	page   page.Page
	global keyMap
}

func (k pageKeys) ShortHelp() []key.Binding {
	return append(k.page.ShortHelp(), k.global.ShortHelp()...)
}

func (k pageKeys) FullHelp() [][]key.Binding {
	return append(k.page.FullHelp(), k.global.FullHelp()...)
}
