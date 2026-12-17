package main

import (
	"math"
	"sync/atomic"
	"testing"
)

func TestRecordPeak(t *testing.T) {
	var meter atomic.Uint32
	recordPeak(&meter, []int16{math.MinInt16})
	recordPeak(&meter, []int16{1, -2})
	if got := math.Float32frombits(meter.Swap(0)); got != 1 {
		t.Errorf("first interval peak = %g, want 1", got)
	}
	recordPeak(&meter, []int16{-16384, 1})
	if got := math.Float32frombits(meter.Load()); got != 0.5 {
		t.Errorf("second interval peak = %g, want 0.5", got)
	}
}
