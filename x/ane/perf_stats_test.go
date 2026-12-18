//go:build darwin

package ane_test

import (
	"errors"
	"math"
	"testing"
	"time"

	"github.com/tmc/apple/x/ane"
	"github.com/tmc/apple/x/ane/mil"
	"github.com/tmc/apple/x/ane/telemetry"
)

func TestPerfStatsRepeatIdenticalWeights(t *testing.T) {
	c, err := ane.Open()
	if errors.Is(err, ane.ErrNoANE) {
		t.Skip("no ANE available")
	}
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	const (
		batch  = 3
		inDim  = 5
		outDim = 7
		cycles = 4
	)
	milText := []byte(mil.GenConv(inDim, outDim, batch))
	w := make([]float32, outDim*inDim)
	for i := range w {
		w[i] = float32(i+1) / float32(len(w))
	}
	blob, err := mil.BuildWeightBlob(w, outDim, inDim)
	if err != nil {
		t.Fatalf("build weight blob: %v", err)
	}

	input := make([]float32, inDim*batch)
	for i := range input {
		input[i] = float32(i+1) * 0.25
	}

	var baseline []float32
	cases := []struct {
		name      string
		mask      uint32
		withStats bool
	}{
		{"default_mask0", 0, false},
		{"optin_mask1_compile", 1, false},
		{"optin_mask1_compileWithStats", 1, true},
		{"optin_maskF", 0xF, true},
		{"optin_maskAll", ^uint32(0), true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			for cycle := range cycles {
				opts := ane.CompileOptions{
					ModelType:     ane.ModelTypeMIL,
					MILText:       milText,
					WeightBlob:    blob,
					QoS:           21,
					PerfStatsMask: tc.mask,
				}
				var (
					m  *ane.Model
					cs ane.CompileStats
				)
				if tc.withStats {
					m, cs, err = c.CompileWithStats(opts)
				} else {
					m, err = c.Compile(opts)
				}
				if err != nil {
					t.Fatalf("cycle %d: compile (mask=0x%x): %v", cycle, tc.mask, err)
				}

				if tc.withStats && !cs.Available() {
					m.Close()
					t.Fatalf("cycle %d: CompileWithStats returned unavailable wall-clock stats", cycle)
				}

				rawMask := m.RawPerfStatsMask()
				if tc.mask == 0 && rawMask != 0 {
					m.Close()
					t.Fatalf("cycle %d: RawPerfStatsMask = 0x%x with mask=0, want 0", cycle, rawMask)
				}

				if err := m.WriteInputF32(0, input); err != nil {
					m.Close()
					t.Fatalf("cycle %d: write input: %v", cycle, err)
				}

				evalStats, err := telemetry.EvalWithStats(m)
				if err != nil {
					m.Close()
					t.Fatalf("cycle %d: EvalWithStats: %v", cycle, err)
				}

				out := make([]float32, outDim*batch)
				if err := m.ReadOutputF32(0, out); err != nil {
					m.Close()
					t.Fatalf("cycle %d: read output: %v", cycle, err)
				}

				if err := m.Close(); err != nil {
					t.Fatalf("cycle %d: close: %v", cycle, err)
				}

				// Distinguish real hardware timing from unavailable counter data.
				if evalStats.HWExecutionNS > 0 {
					if !evalStats.Available() {
						t.Errorf("cycle %d: HWExecutionNS=%d but Available()=false", cycle, evalStats.HWExecutionNS)
					}
					if evalStats.HWExecutionNS > uint64(time.Second) {
						t.Errorf("cycle %d: implausible HWExecutionNS=%d (> 1s)", cycle, evalStats.HWExecutionNS)
					}
				} else if !evalStats.Available() {
					if evalStats.String() != "EvalStats{}" {
						t.Errorf("cycle %d: unavailable stats String() = %q, want %q", cycle, evalStats.String(), "EvalStats{}")
					}
					if evalStats.PerfStatsEntries != 0 || len(evalStats.PerfCounters) != 0 {
						t.Errorf("cycle %d: unavailable stats has entries=%d counters=%d", cycle, evalStats.PerfStatsEntries, len(evalStats.PerfCounters))
					}
				}

				if tc.mask == 0 && cycle == 0 {
					baseline = out
				} else if baseline != nil {
					var maxDiff float64
					for i := range baseline {
						if d := math.Abs(float64(out[i] - baseline[i])); d > maxDiff {
							maxDiff = d
						}
					}
					if maxDiff > 1e-5 {
						t.Errorf("cycle %d: output parity maxAbsDiff=%g vs mask=0 baseline, want <= 1e-5", cycle, maxDiff)
					}
				}

				if cycle == 0 {
					t.Logf("mask=0x%x driverMask=0x%x available=%v hwNS=%d entries=%d counters=%d",
						tc.mask, rawMask, evalStats.Available(), evalStats.HWExecutionNS, evalStats.PerfStatsEntries, len(evalStats.PerfCounters))
				}
			}
		})
	}
}
