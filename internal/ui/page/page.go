// Package page defines the contract between the root app and each tab.
package page

import (
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"

	"github.com/BrandtNick/docker-cli-dashy/internal/theme"
)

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
	// ShortHelp and FullHelp list the page's own keys for the help bar.
	ShortHelp() []key.Binding
	FullHelp() [][]key.Binding
	// CapturingInput reports that the page wants every key, for example
	// while a dialog or text field is open. Only ctrl+c still quits.
	CapturingInput() bool
	// SetTheme restyles the page. The command may reload data whose rows
	// were styled when loaded.
	SetTheme(theme.Theme) (Page, tea.Cmd)
}
