package components

import (
	"math"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestSparkline(t *testing.T) {
	for _, tc := range []struct {
		name   string
		values []float64
		width  int
		ceil   float64
		want   string
	}{
		{"scales to ceil", []float64{0, 50, 100}, 3, 100, "▁▅█"},
		{"pads on the left", []float64{100}, 4, 100, "   █"},
		{"keeps newest", []float64{100, 100, 0, 0}, 2, 100, "▁▁"},
		{"clamps over ceil", []float64{250}, 1, 100, "█"},
		{"zero ceil", []float64{5, 5}, 2, 0, "▁▁"},
		{"nan", []float64{math.NaN()}, 1, 100, "▁"},
		{"no width", []float64{1}, 0, 100, ""},
	} {
		if got := Sparkline(tc.values, tc.width, tc.ceil); got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestAreaChart(t *testing.T) {
	got := AreaChart([]float64{100, 50, 25, 0}, 5, 2, 100)
	want := " █   \n ██▄ "
	if got != want {
		t.Fatalf("got\n%q\nwant\n%q", got, want)
	}
}

func TestAreaChartSize(t *testing.T) {
	values := make([]float64, 100)
	for i := range values {
		values[i] = float64(i)
	}
	out := AreaChart(values, 30, 6, Ceil(values, 1))
	lines := strings.Split(out, "\n")
	if len(lines) != 6 {
		t.Fatalf("got %d rows, want 6", len(lines))
	}
	for i, l := range lines {
		if n := utf8.RuneCountInString(l); n != 30 {
			t.Errorf("row %d has %d columns, want 30", i, n)
		}
	}
	if !strings.HasSuffix(lines[0], "█") {
		t.Errorf("newest (max) value should reach the top row: %q", lines[0])
	}
}

func TestCeil(t *testing.T) {
	if got := Ceil([]float64{1, 2}, 10); got != 10 {
		t.Errorf("Ceil below floor = %v, want 10", got)
	}
	if got := Ceil([]float64{1, 42}, 10); got != 42 {
		t.Errorf("Ceil above floor = %v, want 42", got)
	}
}
