package metrics

import (
	"slices"
	"testing"
)

func TestRingKeepsNewest(t *testing.T) {
	r := NewRing(3)
	if _, ok := r.Last(); ok {
		t.Fatal("empty ring should have no last value")
	}
	for i := 1; i <= 5; i++ {
		r.Push(float64(i))
	}
	if got := r.Values(); !slices.Equal(got, []float64{3, 4, 5}) {
		t.Fatalf("Values = %v, want [3 4 5]", got)
	}
	if v, _ := r.Last(); v != 5 {
		t.Fatalf("Last = %v, want 5", v)
	}
	if r.Len() != 3 {
		t.Fatalf("Len = %d, want 3", r.Len())
	}
}

func TestRingPartiallyFilled(t *testing.T) {
	r := NewRing(4)
	r.Push(1)
	r.Push(2)
	if got := r.Values(); !slices.Equal(got, []float64{1, 2}) {
		t.Fatalf("Values = %v, want [1 2]", got)
	}
}

func TestBytes(t *testing.T) {
	for _, tc := range []struct {
		in   uint64
		want string
	}{
		{0, "0B"},
		{512, "512B"},
		{1024, "1.0K"},
		{64 * 1024, "64K"},
		{4_400_000, "4.2M"},
		{210 << 20, "210M"},
		{1536 << 20, "1.5G"},
		{3 << 40, "3.0T"},
		{5000 << 40, "5000T"},
	} {
		if got := Bytes(tc.in); got != tc.want {
			t.Errorf("Bytes(%d) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestPercent(t *testing.T) {
	for _, tc := range []struct {
		in   float64
		want string
	}{{0, "0.0%"}, {0.42, "0.4%"}, {12.4, "12%"}, {230, "230%"}} {
		if got := Percent(tc.in); got != tc.want {
			t.Errorf("Percent(%v) = %q, want %q", tc.in, got, tc.want)
		}
	}
}
