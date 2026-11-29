//go:build darwin

package main

import (
	"testing"
	"time"
)

func TestExpectedPatternAndDigest(t *testing.T) {
	for _, gen := range []uint32{1, 2, 499, 500, 501, 1000} {
		for lane := 0; lane < 32; lane++ {
			in := expectedInput(gen, lane)
			out := expectedOutput(gen, lane)
			if out != scaleFactor*in {
				t.Fatalf("gen=%d lane=%d: out=%d, want %d", gen, lane, out, scaleFactor*in)
			}
			// Must stay within IEEE 754 float16 exact integer range [0..2048].
			if out > 2048 {
				t.Fatalf("gen=%d lane=%d: out=%d exceeds fp16 exact integer range", gen, lane, out)
			}
		}
	}

	d1 := expectedDigest(1, 64, 256, 2)
	d2 := expectedDigest(2, 64, 256, 2)
	if d1 == 0 || d2 == 0 || d1 == d2 {
		t.Fatalf("expected distinct non-zero digests, got d1=%d d2=%d", d1, d2)
	}
}

func TestComputeLatencyStats(t *testing.T) {
	samples := make([]time.Duration, 100)
	for i := range samples {
		samples[i] = time.Duration(i+1) * time.Microsecond
	}
	st := computeLatencyStats(samples)
	if st.Count != 100 {
		t.Fatalf("count=%d, want 100", st.Count)
	}
	if st.MinUS != 1.0 || st.MaxUS != 100.0 {
		t.Fatalf("min/max = %.1f/%.1f, want 1.0/100.0", st.MinUS, st.MaxUS)
	}
	if st.P50US < 50.0 || st.P50US > 51.0 {
		t.Fatalf("p50=%.2f, want ~50.5", st.P50US)
	}
	if st.P95US < 95.0 || st.P95US > 96.0 {
		t.Fatalf("p95=%.2f, want ~95.05", st.P95US)
	}
	if st.P99US < 99.0 || st.P99US > 100.0 {
		t.Fatalf("p99=%.2f, want ~99.01", st.P99US)
	}
}

func TestFloat32ToFP16ExactIntegers(t *testing.T) {
	cases := []struct {
		in   float32
		want uint16
	}{
		{0, 0x0000},
		{1, 0x3c00},
		{2, 0x4000},
		{10, 0x4900},
		{1024, 0x6400},
	}
	for _, tc := range cases {
		got := float32ToFP16(tc.in)
		if got != tc.want {
			t.Errorf("float32ToFP16(%v) = %#04x, want %#04x", tc.in, got, tc.want)
		}
	}
}

func TestPingPongHardware(t *testing.T) {
	cfg := pingPongConfig{
		Channels: 64,
		Spatial:  256,
		Warmup:   5,
		Iters:    50,
	}
	h, err := newPingPongHarness(cfg)
	if err != nil {
		t.Fatalf("newPingPongHarness: %v", err)
	}
	defer h.Close()

	t.Run("ZeroCopyAliasing", func(t *testing.T) {
		if err := h.verifyZeroCopyAliasing(); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("OracleNegativeControl", func(t *testing.T) {
		rep, err := h.verifyOracleNegativeControl()
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("negative control detected stale=%d torn=%d mismatched=%d",
			rep.StaleLines, rep.TornLines, rep.MismatchedElems)
	})

	t.Run("SharedEventPingPong", func(t *testing.T) {
		res, err := h.runSharedEventArm(100)
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("%s: %s (lines=%d, stale=%d, torn=%d, digestErr=%d)",
			res.Name, res.Stats, res.Oracle.CurrentLines, res.Oracle.StaleLines, res.Oracle.TornLines, res.Oracle.DigestFailures)
		if !res.Oracle.ok() {
			t.Fatalf("visibility oracle failed: %+v", res.Oracle)
		}
	})

	t.Run("CPUWaitPingPong", func(t *testing.T) {
		res, err := h.runCPUWaitArm(10000)
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("%s: %s (lines=%d, stale=%d, torn=%d, digestErr=%d)",
			res.Name, res.Stats, res.Oracle.CurrentLines, res.Oracle.StaleLines, res.Oracle.TornLines, res.Oracle.DigestFailures)
		if !res.Oracle.ok() {
			t.Fatalf("visibility oracle failed: %+v", res.Oracle)
		}
	})

	t.Run("ImpostorMemcpyControl", func(t *testing.T) {
		res, err := h.runImpostorMemcpyArm(20000)
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("%s: %s (lines=%d, stale=%d, torn=%d, digestErr=%d)",
			res.Name, res.Stats, res.Oracle.CurrentLines, res.Oracle.StaleLines, res.Oracle.TornLines, res.Oracle.DigestFailures)
		if !res.Oracle.ok() {
			t.Fatalf("visibility oracle failed: %+v", res.Oracle)
		}
	})
}
