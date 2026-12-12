package theme

import (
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
