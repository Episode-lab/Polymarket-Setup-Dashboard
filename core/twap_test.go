package core

import (
	"math"
	"testing"
	"time"
)

func near(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

func TestSingleTickReturnsItself(t *testing.T) {
	w := NewWindow(30 * time.Second)
	if got := w.Add(1000, 100); got != 100 {
		t.Fatalf("got %v, want 100", got)
	}
}

func TestWeightsByTime(t *testing.T) {
	w := NewWindow(30 * time.Second)
	w.Add(0, 100)
	// 100 holds for 10 s, then 200 holds for 20 s: (100*10 + 200*20) / 30.
	w.Add(10_000, 200)
	got := w.Add(30_000, 200)
	want := (100.0*10 + 200.0*20) / 30
	if !near(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestOldTicksLeaveTheWindow(t *testing.T) {
	w := NewWindow(10 * time.Second)
	w.Add(0, 100)
	w.Add(5_000, 100)
	// At 60 s only the last 10 s count, and the price held at 300.
	w.Add(50_000, 300)
	got := w.Add(60_000, 300)
	if !near(got, 300) {
		t.Fatalf("got %v, want 300", got)
	}
}

func TestOutOfOrderTickIsClamped(t *testing.T) {
	w := NewWindow(30 * time.Second)
	w.Add(10_000, 100)
	got := w.Add(5_000, 150) // older timestamp, treated as 10 000
	if !near(got, 150) {
		t.Fatalf("got %v, want 150", got)
	}
}
