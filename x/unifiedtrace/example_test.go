//go:build darwin

package unifiedtrace_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"

	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/x/unifiedtrace"
)

func Example() {
	dev := metal.MTLCreateSystemDefaultDevice()
	rec, err := unifiedtrace.NewRecorder(dev, nil)
	if err != nil {
		log.Fatal(err)
	}
	if err := rec.Start(); err != nil {
		log.Fatal(err)
	}

	span := rec.BeginSignpost("work", nil)
	// Encode and commit Metal work here, then call rec.RecordCommandBuffer.
	span.End()

	tl, err := rec.Stop()
	if err != nil {
		log.Fatal(err)
	}
	sum := tl.Summarize()
	fmt.Printf("signposts=%d regions=%d\n", sum.SignpostCount, sum.UserRegionCount)
}

func ExampleIntervalOverlapNS() {
	fmt.Println(unifiedtrace.IntervalOverlapNS(100, 250, 200, 400))
	fmt.Println(unifiedtrace.IntervalOverlapNS(100, 200, 200, 300))
	// Output:
	// 50
	// 0
}

func ExampleFitCalibration() {
	samples := []unifiedtrace.ClockSample{
		{CPUNS: 1_000_000, GPUNS: 500_000},
		{CPUNS: 2_000_000, GPUNS: 1_500_000},
		{CPUNS: 3_000_000, GPUNS: 2_500_000},
	}
	cal, err := unifiedtrace.FitCalibration(samples)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("slope=%.3f drift=%.1fppm mapped=%d\n", cal.Slope, cal.DriftPPM, cal.GPUToCPUNS(2_000_000))
	// Output:
	// slope=1.000 drift=0.0ppm mapped=2500000
}

func ExampleTimeline_WriteChromeTrace() {
	tl := &unifiedtrace.Timeline{
		DeviceName: "Apple GPU",
		StartNS:    1_000,
		EndNS:      5_000,
		Signposts: []unifiedtrace.SignpostEvent{
			{Name: "encode", StartNS: 1_500, EndNS: 2_500},
		},
		GPUEvents: []unifiedtrace.GPUEvent{
			{Name: "step[0]", CommitNS: 2_500, GPUStartNS: 3_000, GPUEndNS: 4_500},
		},
	}
	var buf bytes.Buffer
	if err := tl.WriteChromeTrace(&buf); err != nil {
		log.Fatal(err)
	}
	var ct unifiedtrace.ChromeTrace
	if err := json.Unmarshal(buf.Bytes(), &ct); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("unit=%s events=%d\n", ct.DisplayTimeUnit, len(ct.TraceEvents))
	// Output:
	// unit=ns events=15
}

func ExampleTimeline_RecordSpan() {
	tl := &unifiedtrace.Timeline{StartNS: 1_000, EndNS: 5_000}
	tl.RecordCounter("thermal", 1_500, map[string]float64{"level": 1})
	tl.RecordMarker("trigger", 2_000, map[string]any{"reason": "p99_spike"})
	tl.RecordSpan("ane", "eval", 2_500, 4_000, map[string]any{"layer": 0})

	sum := tl.Summarize()
	fmt.Printf("counters=%d markers=%d spans=%d\n", sum.CounterCount, sum.MarkerCount, sum.SpanCount)
	// Output:
	// counters=1 markers=1 spans=1
}
