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
	// Selection is the background of the highlighted row.
	Selection color.Color
}

type Styles struct {
	Logo        lipgloss.Style
	TabActive   lipgloss.Style
	TabInactive lipgloss.Style
	Frame       lipgloss.Style
	Muted       lipgloss.Style
	Text        lipgloss.Style
	TableHeader lipgloss.Style
	Error       lipgloss.Style
	Success     lipgloss.Style
	// SearchHit marks every search match; SearchCurrent marks the one
	// the user is on. Both use solid backgrounds with readable text.
	SearchHit     lipgloss.Style
	SearchCurrent lipgloss.Style
	Help          help.Styles

	states       map[string]lipgloss.Style
	defaultState lipgloss.Style
}

// State returns the style for a container state such as "running" or "exited".
func (s Styles) State(state string) lipgloss.Style {
	if st, ok := s.states[state]; ok {
		return st
	}
	return s.defaultState
}

type Theme struct {
	Name    string
	Palette Palette
	Styles  Styles
}

var palettes = map[string]Palette{
	"dark": {
		Text:      lipgloss.Color("#E4E4E7"),
		Muted:     lipgloss.Color("#71717A"),
		Border:    lipgloss.Color("#3F3F46"),
		Primary:   lipgloss.Color("#7D56F4"),
		Accent:    lipgloss.Color("#22D3EE"),
		Success:   lipgloss.Color("#22C55E"),
		Warning:   lipgloss.Color("#EAB308"),
		Error:     lipgloss.Color("#EF4444"),
		Selection: lipgloss.Color("#2E2A4A"),
	},
	"light": {
		Text:      lipgloss.Color("#18181B"),
		Muted:     lipgloss.Color("#71717A"),
		Border:    lipgloss.Color("#D4D4D8"),
		Primary:   lipgloss.Color("#6D28D9"),
		Accent:    lipgloss.Color("#0891B2"),
		Success:   lipgloss.Color("#15803D"),
		Warning:   lipgloss.Color("#A16207"),
		Error:     lipgloss.Color("#B91C1C"),
		Selection: lipgloss.Color("#EDE9FE"),
	},
	"catppuccin": {
		Text:      lipgloss.Color("#CDD6F4"),
		Muted:     lipgloss.Color("#7F849C"),
		Border:    lipgloss.Color("#45475A"),
		Primary:   lipgloss.Color("#CBA6F7"),
		Accent:    lipgloss.Color("#89DCEB"),
		Success:   lipgloss.Color("#A6E3A1"),
		Warning:   lipgloss.Color("#F9E2AF"),
		Error:     lipgloss.Color("#F38BA8"),
		Selection: lipgloss.Color("#313244"),
	},
	"dracula": {
		Text:      lipgloss.Color("#F8F8F2"),
		Muted:     lipgloss.Color("#6272A4"),
		Border:    lipgloss.Color("#44475A"),
		Primary:   lipgloss.Color("#BD93F9"),
		Accent:    lipgloss.Color("#8BE9FD"),
		Success:   lipgloss.Color("#50FA7B"),
		Warning:   lipgloss.Color("#F1FA8C"),
		Error:     lipgloss.Color("#FF5555"),
		Selection: lipgloss.Color("#44475A"),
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
	fg := func(c color.Color) lipgloss.Style { return lipgloss.NewStyle().Foreground(c) }
	return Styles{
		Text:        fg(p.Text),
		TableHeader: fg(p.Muted).Bold(true),
		Error:       fg(p.Error),
		Success:     fg(p.Success),
		SearchHit:   lipgloss.NewStyle().Background(p.Accent).Foreground(ContrastText(p.Accent)).Bold(true),
		SearchCurrent: lipgloss.NewStyle().Background(p.Warning).Foreground(ContrastText(p.Warning)).
			Bold(true).Underline(true),
		defaultState: fg(p.Muted),
		states: map[string]lipgloss.Style{
			"running":    fg(p.Success),
			"created":    fg(p.Accent),
			"paused":     fg(p.Warning),
			"restarting": fg(p.Warning),
			"removing":   fg(p.Warning),
			"dead":       fg(p.Error),
		},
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

// ContrastText returns black or white, whichever reads better on bg.
func ContrastText(bg color.Color) color.Color {
	r, g, b, _ := bg.RGBA() // 16-bit channels
	luminance := (0.2126*float64(r) + 0.7152*float64(g) + 0.0722*float64(b)) / 0xffff
	if luminance > 0.5 {
		return lipgloss.Color("#000000")
	}
	return lipgloss.Color("#FFFFFF")
}
