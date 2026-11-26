//go:build darwin

package main

import (
	"testing"
)

func TestVTMetalVLMPipeline(t *testing.T) {
	for _, codec := range []string{"hevc", "h264"} {
		t.Run(codec, func(t *testing.T) {
			rep, err := Run(Config{
				Width:   640,
				Height:  360,
				VLMSize: 224,
				Frames:  12,
				Codec:   codec,
			})
			if err != nil {
				t.Fatalf("Run(%s) failed: %v", codec, err)
			}
			if rep.FirstSurfaceID == 0 {
				t.Errorf("expected non-zero IOSurface ID")
			}
			if rep.UniqueSurfaces == 0 {
				t.Errorf("expected at least 1 IOSurface")
			}
			if rep.CompressedBytes <= 0 {
				t.Errorf("expected positive compressed bytes, got %d", rep.CompressedBytes)
			}
			if rep.MaxAbsDiff > 1e-6 {
				t.Errorf("zero-copy vs cpu-copy max_abs_diff=%g exceeds 1e-6", rep.MaxAbsDiff)
			}
			if !rep.QuadrantCheckOK {
				t.Errorf("synthetic RGB quadrant dominance check failed after encode->decode->Metal preprocess")
			}
			if rep.DistinctTensors < rep.Frames/2 {
				t.Errorf("expected distinct tensors across frames, got %d/%d", rep.DistinctTensors, rep.Frames)
			}
			if rep.SampleStd < 0.1 {
				t.Errorf("expected non-degenerate normalized tensor std, got %v", rep.SampleStd)
			}
			t.Logf("codec=%s hw_decode=%v surface_id=%d max_abs_diff=%g distinct=%d/%d encode=%.1fus decode=%.1fus zerocopy=%.1fus cpucopy=%.1fus",
				rep.Codec, rep.HardwareDecode, rep.FirstSurfaceID, rep.MaxAbsDiff,
				rep.DistinctTensors, rep.Frames,
				rep.encodeAvgUs(), rep.decodeAvgUs(), rep.zeroCopyAvgUs(), rep.cpuCopyAvgUs())
		})
	}
}
