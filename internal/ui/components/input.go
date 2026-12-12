package components

import (
	"charm.land/bubbles/v2/textinput"
	"charm.land/lipgloss/v2"

	"github.com/BrandtNick/docker-cli-dashy/internal/theme"
)

// NewFilterInput is the themed "/ " text input used for filters and search.
func NewFilterInput(th theme.Theme, placeholder string) textinput.Model {
	ti := textinput.New()
	ti.Prompt = "/ "
	ti.Placeholder = placeholder
	StyleFilterInput(&ti, th)
	return ti
}

// StyleFilterInput applies th to an input made by NewFilterInput.
func StyleFilterInput(ti *textinput.Model, th theme.Theme) {
	st := textinput.DefaultStyles(true)
	st.Focused.Prompt = lipgloss.NewStyle().Foreground(th.Palette.Primary)
	st.Focused.Text = lipgloss.NewStyle().Foreground(th.Palette.Text)
	st.Focused.Placeholder = lipgloss.NewStyle().Foreground(th.Palette.Muted)
	ti.SetStyles(st)
}
