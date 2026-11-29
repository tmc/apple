//go:build darwin

// Package unifiedtrace correlates Go [runtime/trace] events, [signpost]
// intervals, Metal GPU command buffer timestamps, and generic Perfetto
// counter/marker/span tracks onto a single monotonic Darwin nanosecond
// timeline with zero cgo.
//
// All telemetry sources share Darwin's monotonic mach_absolute_time domain:
//
//   - [MachClock] reads mach_absolute_time, mach_continuous_time, and
//     mach_timebase_info via purego, and measures the live continuous-to-absolute
//     domain offset.
//   - [Calibrator] samples paired CPU and GPU timestamps via
//     [metal.MTLDeviceObject.SampleTimestampsGpuTimestamp] and fits an ordinary
//     least squares [Calibration] reporting slope, drift (ppm), monotonicity,
//     max/RMS residuals, and sleep discontinuity detection
//     (|Δ(MachContNS - MachAbsNS)| > 1ms).
//   - [ParseGoTrace] decodes Go execution trace v2 streams (EvFrequency and
//     EvClockSnapshot) to extract STW GC pauses, GC cycles (including active
//     mid-GC cycles from [runtime/trace.FlightRecorder] snapshots), GC mark
//     assists, heap alloc/goal counters, sync/mutex lock waits, user tasks,
//     and user regions in monotonic nanoseconds.
//   - [Recorder] captures a bounded start/stop window into a [Timeline].
//   - [Ring] maintains fixed-capacity ring buffers with lazy rate-limited clock
//     anchoring (zero background goroutines) and pairs with
//     [runtime/trace.FlightRecorder] via [Ring.Snapshot].
//   - [Timeline] computes overlap summaries ([Timeline.Summarize]), streams
//     compact Chrome Trace Event JSON ([Timeline.WriteChromeTrace]) for
//     Perfetto and chrome://tracing, and writes diagnostic bundles
//     ([WriteBundle]).
//
// Basic start/stop usage:
//
//	dev := metal.MTLCreateSystemDefaultDevice()
//	rec, err := unifiedtrace.NewRecorder(dev, nil)
//	if err != nil {
//		log.Fatal(err)
//	}
//	if err := rec.Start(); err != nil {
//		log.Fatal(err)
//	}
//	span := rec.BeginSignpost("step", nil)
//	commitNS := rec.Clock().AbsoluteNowNS()
//	cb.Commit()
//	cb.WaitUntilCompleted()
//	rec.RecordCommandBuffer("step", commitNS, cb, nil)
//	span.End()
//	tl, err := rec.Stop()
//
// Continuous flight-recorder usage:
//
//	fr := trace.NewFlightRecorder(trace.FlightRecorderConfig{MinAge: 5 * time.Second})
//	fr.Start()
//	defer fr.Stop()
//	ring, err := unifiedtrace.NewRing(dev, unifiedtrace.RingOptions{})
//	// ... record spans, counters, markers, signposts, command buffers ...
//	tl, err := ring.Snapshot(fr)
//	err = unifiedtrace.WriteBundle(dir, tl, nil)
package unifiedtrace
