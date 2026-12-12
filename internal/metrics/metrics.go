// Package metrics holds sample history and number formatting for charts.
package metrics

import "fmt"

// Ring keeps the most recent samples, dropping the oldest when full.
type Ring struct {
	buf   []float64
	start int
	n     int
}

func NewRing(size int) *Ring {
	return &Ring{buf: make([]float64, max(size, 1))}
}

func (r *Ring) Push(v float64) {
	if r.n < len(r.buf) {
		r.buf[(r.start+r.n)%len(r.buf)] = v
		r.n++
		return
	}
	r.buf[r.start] = v
	r.start = (r.start + 1) % len(r.buf)
}

// Values returns the samples from oldest to newest.
func (r *Ring) Values() []float64 {
	out := make([]float64, r.n)
	for i := range r.n {
		out[i] = r.buf[(r.start+i)%len(r.buf)]
	}
	return out
}

func (r *Ring) Len() int { return r.n }

func (r *Ring) Last() (float64, bool) {
	if r.n == 0 {
		return 0, false
	}
	return r.buf[(r.start+r.n-1)%len(r.buf)], true
}

// Bytes formats a size compactly in powers of 1024: 512B, 64K, 4.2M, 210M,
// 1.5G.
func Bytes(b uint64) string {
	const unit = 1024
	if b < unit {
		return fmt.Sprintf("%dB", b)
	}
	v := float64(b)
	for _, suffix := range []string{"K", "M", "G", "T"} {
		v /= unit
		if v < unit || suffix == "T" {
			if v < 10 {
				return fmt.Sprintf("%.1f%s", v, suffix)
			}
			return fmt.Sprintf("%.0f%s", v, suffix)
		}
	}
	return "" // unreachable
}

// Percent formats a percentage without decimals above 10 and with one below,
// so small loads stay visible: 0.4%, 12%, 230%.
func Percent(p float64) string {
	if p < 10 {
		return fmt.Sprintf("%.1f%%", p)
	}
	return fmt.Sprintf("%.0f%%", p)
}
