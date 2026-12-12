package theme

import (
	"fmt"
	"image/color"
	"strings"

	"charm.land/bubbles/v2/help"
	"charm.land/lipgloss/v2"
)

const Default = "dark"

type Palette struct {
	Text    color.Color
	Muted   color.Color
	Border  color.Color
	Primary color.Color
	Accent  color.Color
	Success color.Color
	Warning color.Color
	Error   color.Color
}

type Styles struct {
	Logo        lipgloss.Style
	TabActive   lipgloss.Style
	TabInactive lipgloss.Style
	Frame       lipgloss.Style
	Muted       lipgloss.Style
	Help        help.Styles
}

type Theme struct {
	Name    string
	Palette Palette
	Styles  Styles
}

var palettes = map[string]Palette{
	"dark": {
		Text:    lipgloss.Color("#E4E4E7"),
		Muted:   lipgloss.Color("#71717A"),
		Border:  lipgloss.Color("#3F3F46"),
		Primary: lipgloss.Color("#7D56F4"),
		Accent:  lipgloss.Color("#22D3EE"),
		Success: lipgloss.Color("#22C55E"),
		Warning: lipgloss.Color("#EAB308"),
		Error:   lipgloss.Color("#EF4444"),
	},
	"light": {
		Text:    lipgloss.Color("#18181B"),
		Muted:   lipgloss.Color("#71717A"),
		Border:  lipgloss.Color("#D4D4D8"),
		Primary: lipgloss.Color("#6D28D9"),
		Accent:  lipgloss.Color("#0891B2"),
		Success: lipgloss.Color("#15803D"),
		Warning: lipgloss.Color("#A16207"),
		Error:   lipgloss.Color("#B91C1C"),
	},
	"catppuccin": {
		Text:    lipgloss.Color("#CDD6F4"),
		Muted:   lipgloss.Color("#7F849C"),
		Border:  lipgloss.Color("#45475A"),
		Primary: lipgloss.Color("#CBA6F7"),
		Accent:  lipgloss.Color("#89DCEB"),
		Success: lipgloss.Color("#A6E3A1"),
		Warning: lipgloss.Color("#F9E2AF"),
		Error:   lipgloss.Color("#F38BA8"),
	},
	"dracula": {
		Text:    lipgloss.Color("#F8F8F2"),
		Muted:   lipgloss.Color("#6272A4"),
		Border:  lipgloss.Color("#44475A"),
		Primary: lipgloss.Color("#BD93F9"),
		Accent:  lipgloss.Color("#8BE9FD"),
		Success: lipgloss.Color("#50FA7B"),
		Warning: lipgloss.Color("#F1FA8C"),
		Error:   lipgloss.Color("#FF5555"),
	},
}

var names = []string{"dark", "light", "catppuccin", "dracula"}

func Names() []string {
	return append([]string(nil), names...)
}

func Get(name string) (Theme, error) {
	p, ok := palettes[name]
	if !ok {
		return Theme{}, fmt.Errorf("unknown theme %q (available: %s)", name, strings.Join(names, ", "))
	}
	return Theme{Name: name, Palette: p, Styles: newStyles(p)}, nil
}

func newStyles(p Palette) Styles {
	tab := lipgloss.NewStyle().Padding(0, 1)
	return Styles{
		Logo:        lipgloss.NewStyle().Bold(true).Foreground(p.Primary).Padding(0, 1),
		TabActive:   tab.Bold(true).Foreground(p.Text).Background(p.Primary),
		TabInactive: tab.Foreground(p.Muted),
		Frame:       lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(p.Border),
		Muted:       lipgloss.NewStyle().Foreground(p.Muted),
		Help: help.Styles{
			Ellipsis:       lipgloss.NewStyle().Foreground(p.Muted),
			ShortKey:       lipgloss.NewStyle().Foreground(p.Accent),
			ShortDesc:      lipgloss.NewStyle().Foreground(p.Muted),
			ShortSeparator: lipgloss.NewStyle().Foreground(p.Border),
			FullKey:        lipgloss.NewStyle().Foreground(p.Accent),
			FullDesc:       lipgloss.NewStyle().Foreground(p.Muted),
			FullSeparator:  lipgloss.NewStyle().Foreground(p.Border),
		},
	}
}
