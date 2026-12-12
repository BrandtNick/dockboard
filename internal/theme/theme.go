package theme

import (
	"fmt"
	"image/color"
	"strings"

	"charm.land/bubbles/v2/help"
	"charm.land/lipgloss/v2"
)

const Default = "tokyonight"

type Palette struct {
	// Background is painted behind the whole app while it runs.
	Background color.Color
	Text       color.Color
	Muted      color.Color
	Border     color.Color
	Primary    color.Color
	Accent     color.Color
	Success    color.Color
	Warning    color.Color
	Error      color.Color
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

// Colors are tuned from each scheme so text reads at 4.5:1 or better and
// accents at 3:1 against the background (checked in tests).
var palettes = map[string]Palette{
	"tokyonight": {
		Background: lipgloss.Color("#1A1B26"),
		Text:       lipgloss.Color("#C0CAF5"),
		Muted:      lipgloss.Color("#737AA2"),
		Border:     lipgloss.Color("#3B4261"),
		Primary:    lipgloss.Color("#7AA2F7"),
		Accent:     lipgloss.Color("#7DCFFF"),
		Success:    lipgloss.Color("#9ECE6A"),
		Warning:    lipgloss.Color("#E0AF68"),
		Error:      lipgloss.Color("#F7768E"),
		Selection:  lipgloss.Color("#283457"),
	},
	"gruvbox": {
		Background: lipgloss.Color("#282828"),
		Text:       lipgloss.Color("#EBDBB2"),
		Muted:      lipgloss.Color("#A89984"),
		Border:     lipgloss.Color("#504945"),
		Primary:    lipgloss.Color("#FE8019"),
		Accent:     lipgloss.Color("#83A598"),
		Success:    lipgloss.Color("#B8BB26"),
		Warning:    lipgloss.Color("#FABD2F"),
		Error:      lipgloss.Color("#FB4934"),
		Selection:  lipgloss.Color("#3C3836"),
	},
	"nord": {
		Background: lipgloss.Color("#2E3440"),
		Text:       lipgloss.Color("#ECEFF4"),
		Muted:      lipgloss.Color("#8C99B3"),
		Border:     lipgloss.Color("#4C566A"),
		Primary:    lipgloss.Color("#88C0D0"),
		Accent:     lipgloss.Color("#81A1C1"),
		Success:    lipgloss.Color("#A3BE8C"),
		Warning:    lipgloss.Color("#EBCB8B"),
		Error:      lipgloss.Color("#E0707A"),
		Selection:  lipgloss.Color("#3B4252"),
	},
	"synthwave": {
		Background: lipgloss.Color("#1A1029"),
		Text:       lipgloss.Color("#F2E9FF"),
		Muted:      lipgloss.Color("#9886B8"),
		Border:     lipgloss.Color("#3D2B5A"),
		Primary:    lipgloss.Color("#FF2E97"),
		Accent:     lipgloss.Color("#2DE2E6"),
		Success:    lipgloss.Color("#72F1B8"),
		Warning:    lipgloss.Color("#FEDE5D"),
		Error:      lipgloss.Color("#FE4450"),
		Selection:  lipgloss.Color("#36215C"),
	},
	"matrix": {
		Background: lipgloss.Color("#050A06"),
		Text:       lipgloss.Color("#9CFFB0"),
		Muted:      lipgloss.Color("#3FA05A"),
		Border:     lipgloss.Color("#1C4A28"),
		Primary:    lipgloss.Color("#00FF41"),
		Accent:     lipgloss.Color("#7DFFA0"),
		Success:    lipgloss.Color("#00FF41"),
		Warning:    lipgloss.Color("#D4FF4D"),
		Error:      lipgloss.Color("#FF5555"),
		Selection:  lipgloss.Color("#0F3B1C"),
	},
	"solarized-light": {
		Background: lipgloss.Color("#FDF6E3"),
		Text:       lipgloss.Color("#4A5F66"),
		Muted:      lipgloss.Color("#7A8A8C"),
		Border:     lipgloss.Color("#D3CBB7"),
		Primary:    lipgloss.Color("#2075B5"),
		Accent:     lipgloss.Color("#1A8079"),
		Success:    lipgloss.Color("#6B7A00"),
		Warning:    lipgloss.Color("#9A7300"),
		Error:      lipgloss.Color("#C9302C"),
		Selection:  lipgloss.Color("#EEE8D5"),
	},
}

var names = []string{"tokyonight", "gruvbox", "nord", "synthwave", "matrix", "solarized-light"}

// aliases keep configs and flags written for the first themes working.
var aliases = map[string]string{
	"dark":       "tokyonight",
	"light":      "solarized-light",
	"catppuccin": "nord",
	"dracula":    "synthwave",
}

func Names() []string {
	return append([]string(nil), names...)
}

// Get returns a theme by name or by one of the retired names in aliases.
func Get(name string) (Theme, error) {
	if canonical, ok := aliases[name]; ok {
		name = canonical
	}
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
		TabActive:   tab.Bold(true).Foreground(ContrastText(p.Primary)).Background(p.Primary),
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
