//go:build darwin

package main

import (
	"testing"

	"github.com/tmc/apple/x/screentensor"
)

func TestScreenVLMStreamSynthetic(t *testing.T) {
	cases := []struct {
		name  string
		dtype screentensor.DType
		tol   float32
	}{
		{"fp16", screentensor.FP16, 1e-3},
		{"fp32", screentensor.FP32, 1e-5},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rep, err := RunSynthetic(SyntheticConfig{
				Width:         1280,
				Height:        720,
				VLMSize:       384,
				Frames:        20,
				DType:         tc.dtype,
				DiffThreshold: 0.005,
			})
			if err != nil {
				t.Fatalf("RunSynthetic(%s): %v", tc.name, err)
			}
			// Frame 0 (keyframe) + frame 10 (update) = 2 changed, 18 skipped.
			if rep.ChangedFrames != 2 {
				t.Errorf("ChangedFrames = %d, want 2", rep.ChangedFrames)
			}
			if rep.SkippedFrames != 18 {
				t.Errorf("SkippedFrames = %d, want 18", rep.SkippedFrames)
			}
			if rep.MaxAbsDiff > tc.tol {
				t.Errorf("max_abs_diff = %g, want <= %g", rep.MaxAbsDiff, tc.tol)
			}
			if rep.MaxStaticScore != 0 {
				t.Errorf("MaxStaticScore = %g, want 0", rep.MaxStaticScore)
			}
			if rep.MinChangedScore < 0.005 {
				t.Errorf("MinChangedScore = %g, want >= 0.005", rep.MinChangedScore)
			}
			t.Logf("dtype=%s max_abs_diff=%g changed=%d(%.1fus) skipped=%d(%.1fus) stream=%.1fus cpucopy=%.1fus",
				tc.name, rep.MaxAbsDiff,
				rep.ChangedFrames, rep.changedAvgUs(),
				rep.SkippedFrames, rep.skippedAvgUs(),
				rep.streamAvgUs(), rep.cpuCopyAvgUs())
		})
	}
}
