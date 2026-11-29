//go:build darwin

// Package metalcounters provides a zero-cgo wrapper around Metal GPU timestamp
// counter sampling for both Metal 3 ([metal.MTLCounterSampleBuffer]) and
// Metal 4 ([metal.MTL4CounterHeap]).
//
// Use [Probe] to inspect timestamp counter availability on a [metal.MTLDevice],
// [NewSampler] (or [NewHeapSampler] on Metal 4 devices) to allocate a sample
// buffer, and [BeginCalibration] to correlate GPU timestamps with CPU
// nanoseconds via [metal.MTLDevice.SampleTimestampsGpuTimestamp]:
//
//	dev := metal.MTLCreateSystemDefaultDevice()
//	s, err := metalcounters.NewSampler(dev, 64)
//	if err != nil {
//		return err
//	}
//	defer s.Close()
//
//	cal := metalcounters.BeginCalibration(dev)
//	// Encode compute work with s.Sample(enc, i) or s.AttachComputePass(desc, 0, 1),
//	// commit, and wait until completed.
//	cal.Finish(dev)
//
//	nanos, err := s.ResolveNanos(cal)
//	if err != nil {
//		return err
//	}
//	_ = nanos
//
// The zero value of [Sampler] is not usable; construct one with [NewSampler] or
// [NewHeapSampler] and release the underlying Metal object with [Sampler.Close].
package metalcounters
