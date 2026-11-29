//go:build darwin

package main

import (
	"fmt"
	"math"
	"slices"
	"time"
)

const (
	// cacheLineBytes is the Apple silicon cache-line and ANE row-stride alignment.
	cacheLineBytes = 64

	// scaleFactor is the exact multiplier encoded into the ANE Conv1x1 weights
	// (W = 2*I). Multiplying integers in [1..516] by 2 produces exact integers
	// in [2..1032], well inside IEEE 754 float16's exact integer range [0..2048],
	// while proving the ANE actually executed rather than bypassing input to output.
	scaleFactor = 2

	// genModulus keeps expected input values in [1..516] so 2*x stays in [2..1032].
	genModulus = 500
)

// expectedInput returns the exact integer value written by the GPU for
// generation g (1-based) at element index lane within a 64-byte cache line.
func expectedInput(gen uint32, lane int) uint32 {
	return (gen%genModulus) + 1 + uint32(lane&15)
}

// expectedOutput returns the exact integer value expected after the ANE
// applies W = 2*I.
func expectedOutput(gen uint32, lane int) uint32 {
	return scaleFactor * expectedInput(gen, lane)
}

// expectedDigest computes the exact 64-bit checksum across all logical elements
// for a given generation, channels, and spatial width. It matches the Metal
// verify kernel's per-line reduction so any single-element error is caught.
func expectedDigest(gen uint32, channels, width, elemSize int) uint64 {
	elemsPerLine := cacheLineBytes / elemSize
	var sum uint64
	for c := 0; c < channels; c++ {
		for w := 0; w < width; w++ {
			lane := w % elemsPerLine
			v := uint64(expectedOutput(gen, lane))
			idx := uint64(c*width + w + 1)
			sum += v * (idx*2654435761&0xffffffff | 1)
		}
	}
	return sum
}

// oracleLineReport mirrors the GPU-written atomic counters for one verify pass.
type oracleLineReport struct {
	CurrentLines    uint32
	StaleLines      uint32
	TornLines       uint32
	MismatchedElems uint32
	DigestLo        uint32
	DigestHi        uint32
}

func (r oracleLineReport) digest() uint64 {
	return uint64(r.DigestLo) | (uint64(r.DigestHi) << 32)
}

// oracleSummary aggregates visibility oracle results across all iterations of an arm.
type oracleSummary struct {
	Iterations      int
	TotalLines      uint64
	CurrentLines    uint64
	StaleLines      uint64
	TornLines       uint64
	MismatchedElems uint64
	DigestFailures  int
}

func (s oracleSummary) ok() bool {
	return s.StaleLines == 0 && s.TornLines == 0 && s.MismatchedElems == 0 && s.DigestFailures == 0 && s.CurrentLines == s.TotalLines
}

// latencyStats holds distribution statistics in microseconds.
type latencyStats struct {
	Count int
	MinUS float64
	P50US float64
	P95US float64
	P99US float64
	MaxUS float64
	MeanUS float64
}

// computeLatencyStats computes min/p50/p95/p99/max/mean in microseconds from durations.
func computeLatencyStats(samples []time.Duration) latencyStats {
	if len(samples) == 0 {
		return latencyStats{}
	}
	sorted := make([]float64, len(samples))
	var sum float64
	for i, d := range samples {
		us := float64(d.Nanoseconds()) / 1e3
		sorted[i] = us
		sum += us
	}
	slices.Sort(sorted)
	return latencyStats{
		Count:  len(sorted),
		MinUS:  sorted[0],
		P50US:  percentile(sorted, 0.50),
		P95US:  percentile(sorted, 0.95),
		P99US:  percentile(sorted, 0.99),
		MaxUS:  sorted[len(sorted)-1],
		MeanUS: sum / float64(len(sorted)),
	}
}

func percentile(sorted []float64, p float64) float64 {
	if len(sorted) == 0 {
		return 0
	}
	if len(sorted) == 1 {
		return sorted[0]
	}
	idx := p * float64(len(sorted)-1)
	lo := int(math.Floor(idx))
	hi := int(math.Ceil(idx))
	if lo == hi {
		return sorted[lo]
	}
	frac := idx - float64(lo)
	return sorted[lo]*(1-frac) + sorted[hi]*frac
}

func (s latencyStats) String() string {
	return fmt.Sprintf("p50=%7.1fµs  p95=%7.1fµs  p99=%7.1fµs  min=%6.1fµs  max=%7.1fµs",
		s.P50US, s.P95US, s.P99US, s.MinUS, s.MaxUS)
}
