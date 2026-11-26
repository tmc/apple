//go:build darwin

package main

import (
	"testing"

	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/x/metalicb"
)

func TestICBDecodeGraphParity(t *testing.T) {
	dev := metal.MTLCreateSystemDefaultDevice()
	if dev.GetID() == 0 {
		t.Skip("no Metal device available")
	}
	if !metalicb.SupportsComputeICB(dev) {
		t.Skip("device does not support compute ICBs")
	}

	rep, err := runBench(config{
		layers: 32,
		dim:    2048,
		work:   8,
		steps:  16,
		warmup: 2,
	})
	if err != nil {
		t.Fatalf("runBench: %v", err)
	}

	if rep.maxAbsDiff != 0 || !rep.exactBitMatch {
		t.Fatalf("numerical mismatch: maxAbsDiff=%g exactBitMatch=%v", rep.maxAbsDiff, rep.exactBitMatch)
	}
	if rep.traditional.encodeMedianUS <= 0 || rep.icb.encodeMedianUS <= 0 {
		t.Fatalf("expected positive encode times: trad=%.2fµs icb=%.2fµs",
			rep.traditional.encodeMedianUS, rep.icb.encodeMedianUS)
	}
	if rep.traditional.gpuCmdBufUS <= 0 || rep.icb.gpuCmdBufUS <= 0 {
		t.Fatalf("expected positive GPU times: trad=%.2fµs icb=%.2fµs",
			rep.traditional.gpuCmdBufUS, rep.icb.gpuCmdBufUS)
	}

	t.Logf("encode: trad=%.2fµs icb=%.2fµs (%.2fx); gpu: trad=%.2fµs icb=%.2fµs (%.2fx); exactBitMatch=%v",
		rep.traditional.encodeMedianUS, rep.icb.encodeMedianUS, rep.encodeSpeedup,
		rep.traditional.gpuCmdBufUS, rep.icb.gpuCmdBufUS, rep.gpuSpeedup,
		rep.exactBitMatch)
}
