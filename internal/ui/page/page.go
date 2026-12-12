// Package page defines the contract between the root app and each tab.
package page

import tea "charm.land/bubbletea/v2"

// Page is one tab's content. Key presses go only to the active page; every
// other message goes to all pages so background work keeps running.
type Page interface {
	Title() string
	Init() tea.Cmd
	Update(tea.Msg) (Page, tea.Cmd)
	// SetSize is called whenever the space available to the page changes.
	SetSize(width, height int) Page
	// View renders into exactly the size given by the last SetSize.
	View() string
}
