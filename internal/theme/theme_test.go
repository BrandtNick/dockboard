package theme

import (
	"reflect"
	"testing"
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

func TestUnknownTheme(t *testing.T) {
	if _, err := Get("nope"); err == nil {
		t.Fatal("expected an error for an unknown theme")
	}
}
