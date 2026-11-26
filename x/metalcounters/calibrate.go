//go:build darwin

package metalcounters

import (
	"time"

	"github.com/tmc/apple/metal"
)

// TimestampPair holds a correlated CPU and GPU timestamp sampled simultaneously
// via [metal.MTLDevice.SampleTimestampsGpuTimestamp].
type TimestampPair struct {
	CPU uint64
	GPU uint64
}

// Calibration maps raw GPU counter timestamps onto the CPU nanosecond clock
// domain using one or two correlated [TimestampPair] anchors.
//
// For best accuracy across long GPU workloads, call [BeginCalibration] before
// committing GPU work and [Calibration.Finish] after the GPU work completes.
type Calibration struct {
	Start TimestampPair
	End   TimestampPair
}

// SampleTimestamps queries dev for a simultaneous (CPU, GPU) timestamp pair.
// It returns a zero TimestampPair if dev is nil.
func SampleTimestamps(dev metal.MTLDevice) TimestampPair {
	if dev == nil || dev.GetID() == 0 {
		return TimestampPair{}
	}
	var cpuTS, gpuTS metal.MTLTimestamp
	dev.SampleTimestampsGpuTimestamp(&cpuTS, &gpuTS)
	return TimestampPair{
		CPU: cpuTS,
		GPU: gpuTS,
	}
}

// BeginCalibration captures the opening (CPU, GPU) timestamp pair before GPU work.
// Pair it with [Calibration.Finish] after the command buffer finishes.
func BeginCalibration(dev metal.MTLDevice) Calibration {
	start := SampleTimestamps(dev)
	return Calibration{Start: start, End: start}
}

// Finish captures the closing (CPU, GPU) timestamp pair after GPU work completes.
func (c *Calibration) Finish(dev metal.MTLDevice) {
	if c == nil {
		return
	}
	c.End = SampleTimestamps(dev)
}

// Calibrate captures a two-point Calibration separated by a brief pause so
// the GPU-to-CPU clock ratio can be estimated even without bracketing a pass.
func Calibrate(dev metal.MTLDevice) Calibration {
	c := BeginCalibration(dev)
	time.Sleep(100 * time.Microsecond)
	c.Finish(dev)
	return c
}

// Scale returns the estimated CPU nanoseconds per GPU timestamp tick.
// When only a single anchor is present or the GPU delta is zero, it returns 1.0.
func (c Calibration) Scale() float64 {
	if c.End.GPU > c.Start.GPU && c.End.CPU >= c.Start.CPU {
		return float64(c.End.CPU-c.Start.CPU) / float64(c.End.GPU-c.Start.GPU)
	}
	return 1.0
}

// ToNanos converts a raw GPU timestamp into the CPU nanosecond clock domain.
func (c Calibration) ToNanos(gpuTimestamp uint64) uint64 {
	if c.Start.CPU == 0 && c.Start.GPU == 0 {
		return gpuTimestamp
	}
	scale := c.Scale()
	if gpuTimestamp >= c.Start.GPU {
		delta := float64(gpuTimestamp-c.Start.GPU) * scale
		return c.Start.CPU + uint64(delta+0.5)
	}
	delta := uint64(float64(c.Start.GPU-gpuTimestamp)*scale + 0.5)
	if delta >= c.Start.CPU {
		return 0
	}
	return c.Start.CPU - delta
}

// Duration converts a raw GPU timestamp interval [startGPU, endGPU] into a
// [time.Duration]. If endGPU < startGPU, it returns 0.
func (c Calibration) Duration(startGPU, endGPU uint64) time.Duration {
	if endGPU <= startGPU {
		return 0
	}
	ns := float64(endGPU-startGPU) * c.Scale()
	return time.Duration(ns + 0.5)
}
