// Package core holds the open part of the Polymarket Setup Dashboard engine.
//
// Window computes a time-weighted average price (TWAP) over a sliding time
// window. The dashboard uses a 30 second window on the 5 minute chart and a
// 60 second window on the 15 minute chart.
//
// This is our own average of a Pyth price feed. It is not the Chainlink
// value that Polymarket uses to settle a round, so it can differ by a few
// dollars.
package core

import (
	"sync"
	"time"
)

type point struct {
	ts int64 // Unix time in milliseconds
	v  float64
}

// Window keeps recent price ticks and returns their time-weighted average.
// It is safe for concurrent use.
type Window struct {
	mu  sync.Mutex
	win time.Duration
	pts []point
}

// NewWindow returns a Window that averages the last d of price history.
func NewWindow(d time.Duration) *Window {
	return &Window{win: d}
}

// Add records price v at time ts (Unix milliseconds) and returns the TWAP
// over the last window. Each price holds until the next tick arrives.
// A tick older than the previous one is treated as arriving at the same time.
// With no elapsed time in the window, Add returns v.
func (w *Window) Add(ts int64, v float64) float64 {
	w.mu.Lock()
	defer w.mu.Unlock()

	if n := len(w.pts); n > 0 && ts < w.pts[n-1].ts {
		ts = w.pts[n-1].ts
	}
	w.pts = append(w.pts, point{ts, v})

	start := ts - w.win.Milliseconds()
	// Drop points that end before the window. Keep the one that covers its start.
	i := 0
	for i+1 < len(w.pts) && w.pts[i+1].ts <= start {
		i++
	}
	w.pts = w.pts[i:]

	var sum, span float64
	for j, p := range w.pts {
		from := p.ts
		if from < start {
			from = start
		}
		to := ts
		if j+1 < len(w.pts) {
			to = w.pts[j+1].ts
		}
		if to > from {
			d := float64(to - from)
			sum += p.v * d
			span += d
		}
	}
	if span == 0 {
		return v
	}
	return sum / span
}
