// Package page defines the contract between the root app and each tab.
package page

import tea "charm.land/bubbletea/v2"

// Page is one tab's content. Key presses go only to the active page; every
// other message goes to all pages so background work keeps running.
type Page interface {
	Title() string
	Init() tea.Cmd
	Update(tea.Msg) (Page, tea.Cmd)
	// View renders into exactly width x height cells.
	View(width, height int) string
}
