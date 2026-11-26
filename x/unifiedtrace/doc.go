//go:build darwin

// Package unifiedtrace correlates Go [runtime/trace] events, [signpost]
// intervals, and Metal GPU command buffer timestamps onto a single monotonic
// Darwin nanosecond timeline with zero cgo.
//
// All three telemetry sources share Darwin's monotonic mach_absolute_time
// domain:
//
//   - [MachClock] reads mach_absolute_time, mach_continuous_time, and
//     mach_timebase_info via purego, and measures the live continuous-to-absolute
//     domain offset.
//   - [Calibrator] samples paired CPU and GPU timestamps via
//     [metal.MTLDeviceObject.SampleTimestampsGpuTimestamp] and fits an ordinary
//     least squares [Calibration] reporting slope, drift (ppm), monotonicity,
//     and max/RMS residuals.
//   - [ParseGoTrace] decodes Go execution trace v2 streams (EvFrequency and
//     EvClockSnapshot) to extract STW GC pauses, GC cycles, sync/mutex lock
//     waits, user tasks, and user regions in monotonic nanoseconds.
//   - [Recorder] captures all three sources concurrently and produces a
//     [Timeline] that computes overlap summaries ([Timeline.Summarize]) and
//     writes Chrome Trace Event JSON ([Timeline.WriteChromeTrace]) for Perfetto
//     and chrome://tracing.
//
// Basic usage:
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
package unifiedtrace
