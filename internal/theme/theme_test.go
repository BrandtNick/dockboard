package theme

import (
	"image/color"
	"math"
	"reflect"
	"testing"

	"charm.land/lipgloss/v2"
)

func TestEveryNamedThemeResolves(t *testing.T) {
	for _, name := range Names() {
		th, err := Get(name)
		if err != nil {
			t.Fatalf("Get(%q): %v", name, err)
		}
		if th.Name != name {
			t.Errorf("Get(%q).Name = %q", name, th.Name)
		}
		v := reflect.ValueOf(th.Palette)
		for i := range v.NumField() {
			if v.Field(i).IsNil() {
				t.Errorf("theme %q: palette field %s is unset", name, v.Type().Field(i).Name)
			}
		}
	}
}

func TestEveryPaletteIsNamed(t *testing.T) {
	if len(Names()) != len(palettes) {
		t.Fatalf("Names() has %d entries, palettes has %d", len(Names()), len(palettes))
	}
}

func TestDefaultExists(t *testing.T) {
	if _, err := Get(Default); err != nil {
		t.Fatalf("default theme: %v", err)
	}
}

func TestStateStyles(t *testing.T) {
	th, _ := Get("dark")
	st := th.Styles
	if got, want := st.State("running").GetForeground(), th.Palette.Success; got != want {
		t.Errorf("running = %v, want success color %v", got, want)
	}
	if got, want := st.State("exited").GetForeground(), th.Palette.Muted; got != want {
		t.Errorf("exited = %v, want muted color %v", got, want)
	}
	if got, want := st.State("dead").GetForeground(), th.Palette.Error; got != want {
		t.Errorf("dead = %v, want error color %v", got, want)
	}
}

func TestContrastText(t *testing.T) {
	black, white := lipgloss.Color("#000000"), lipgloss.Color("#FFFFFF")
	if got := ContrastText(lipgloss.Color("#FFFF00")); got != black {
		t.Errorf("yellow background should get black text, got %v", got)
	}
	if got := ContrastText(lipgloss.Color("#1E1E5A")); got != white {
		t.Errorf("navy background should get white text, got %v", got)
	}
}

func TestSearchStylesDifferInEveryTheme(t *testing.T) {
	for _, name := range Names() {
		th, _ := Get(name)
		hit, cur := th.Styles.SearchHit, th.Styles.SearchCurrent
		if hit.GetBackground() == cur.GetBackground() {
			t.Errorf("%s: current match should stand out from other matches", name)
		}
		if !cur.GetUnderline() {
			t.Errorf("%s: current match should be underlined", name)
		}
	}
}

func TestUnknownTheme(t *testing.T) {
	if _, err := Get("nope"); err == nil {
		t.Fatal("expected an error for an unknown theme")
	}
}

// contrast is the WCAG contrast ratio between two colors.
func contrast(a, b color.Color) float64 {
	lum := func(c color.Color) float64 {
		r, g, bl, _ := c.RGBA()
		ch := func(v uint32) float64 {
			x := float64(v) / 0xffff
			if x <= 0.03928 {
				return x / 12.92
			}
			return math.Pow((x+0.055)/1.055, 2.4)
		}
		return 0.2126*ch(r) + 0.7152*ch(g) + 0.0722*ch(bl)
	}
	la, lb := lum(a), lum(b)
	return (max(la, lb) + 0.05) / (min(la, lb) + 0.05)
}

func TestPalettesAreReadable(t *testing.T) {
	for _, name := range Names() {
		th, _ := Get(name)
		pal := th.Palette
		for _, c := range []struct {
			name string
			fg   color.Color
			bg   color.Color
			min  float64
		}{
			{"text", pal.Text, pal.Background, 4.5},
			{"text on selection", pal.Text, pal.Selection, 4.5},
			{"muted", pal.Muted, pal.Background, 3},
			{"primary", pal.Primary, pal.Background, 3},
			{"accent", pal.Accent, pal.Background, 3},
			{"success", pal.Success, pal.Background, 3},
			{"warning", pal.Warning, pal.Background, 3},
			{"error", pal.Error, pal.Background, 3},
			{"active tab", ContrastText(pal.Primary), pal.Primary, 3},
		} {
			if r := contrast(c.fg, c.bg); r < c.min {
				t.Errorf("%s: %s contrast %.1f, want at least %.1f", name, c.name, r, c.min)
			}
		}
	}
}

func TestRetiredNamesStillLoad(t *testing.T) {
	for old, want := range map[string]string{"dark": "tokyonight", "light": "solarized-light", "catppuccin": "nord", "dracula": "synthwave"} {
		th, err := Get(old)
		if err != nil || th.Name != want {
			t.Errorf("Get(%q) = %q, %v; want %q", old, th.Name, err, want)
		}
	}
}
