//go:build darwin

package unifiedtrace

import (
	"errors"
	"fmt"
	"math"
	"sync"
	"time"

	"github.com/ebitengine/purego"
	"github.com/tmc/apple/metal"
)

// MachClock reads Darwin's monotonic Mach clocks via purego with zero cgo.
// Both mach_absolute_time and mach_continuous_time advance at the same
// timebase frequency (numer/denom nanoseconds per tick); mach_continuous_time
// also advances across system sleep.
type MachClock struct {
	numer uint32
	denom uint32
}

var (
	machLoadOnce       sync.Once
	machLoadErr        error
	machAbsoluteTime   func() uint64
	machContinuousTime func() uint64
	machTimebaseInfo   func(*[2]uint32) int32
)

func loadMachClock() error {
	machLoadOnce.Do(func() {
		syms := []struct {
			name string
			fn   any
		}{
			{"mach_absolute_time", &machAbsoluteTime},
			{"mach_continuous_time", &machContinuousTime},
			{"mach_timebase_info", &machTimebaseInfo},
		}
		for _, s := range syms {
			sym, err := purego.Dlsym(purego.RTLD_DEFAULT, s.name)
			if err != nil || sym == 0 {
				machLoadErr = fmt.Errorf("unifiedtrace: resolve %s: %w", s.name, err)
				return
			}
			purego.RegisterFunc(s.fn, sym)
		}
	})
	return machLoadErr
}

// NewMachClock resolves the Mach timebase symbols and queries mach_timebase_info.
func NewMachClock() (*MachClock, error) {
	if err := loadMachClock(); err != nil {
		return nil, err
	}
	var tb [2]uint32
	if kr := machTimebaseInfo(&tb); kr != 0 {
		return nil, fmt.Errorf("unifiedtrace: mach_timebase_info returned %d", kr)
	}
	if tb[0] == 0 || tb[1] == 0 {
		return nil, fmt.Errorf("unifiedtrace: invalid mach timebase %d/%d", tb[0], tb[1])
	}
	return &MachClock{numer: tb[0], denom: tb[1]}, nil
}

// Timebase returns the Mach timebase numerator and denominator (nanoseconds per tick).
func (c *MachClock) Timebase() (numer, denom uint32) {
	return c.numer, c.denom
}

// TicksToNS converts raw Mach ticks to nanoseconds without uint64 overflow.
func (c *MachClock) TicksToNS(ticks uint64) uint64 {
	if c.numer == c.denom {
		return ticks
	}
	q := ticks / uint64(c.denom)
	r := ticks % uint64(c.denom)
	return q*uint64(c.numer) + (r*uint64(c.numer))/uint64(c.denom)
}

// AbsoluteNowNS returns mach_absolute_time converted to nanoseconds.
func (c *MachClock) AbsoluteNowNS() uint64 {
	return c.TicksToNS(machAbsoluteTime())
}

// ContinuousNowNS returns mach_continuous_time converted to nanoseconds.
func (c *MachClock) ContinuousNowNS() uint64 {
	return c.TicksToNS(machContinuousTime())
}

// ContinuousOffsetNS measures (mach_continuous_time - mach_absolute_time) in ns
// using a bracketed read to minimize measurement skew.
func (c *MachClock) ContinuousOffsetNS() int64 {
	a0 := c.AbsoluteNowNS()
	cont := c.ContinuousNowNS()
	a1 := c.AbsoluteNowNS()
	absMid := a0 + (a1-a0)/2
	return int64(cont) - int64(absMid)
}

// CFTimeToAbsNS converts a CoreFoundation / Metal CFTimeInterval (seconds on
// the mach_absolute_time domain) into integer nanoseconds.
func CFTimeToAbsNS(sec float64) uint64 {
	if sec <= 0 {
		return 0
	}
	return uint64(math.Round(sec * 1e9))
}

// ClockSample holds one paired CPU/GPU timestamp observation from
// MTLDevice.sampleTimestamps:gpuTimestamp: bracketed by Mach clock reads.
type ClockSample struct {
	CPUNS      uint64 // CPU monotonic timestamp in nanoseconds
	GPUNS      uint64 // GPU timestamp in nanoseconds
	MachAbsNS  uint64 // Bracketed mach_absolute_time in nanoseconds
	MachContNS uint64 // Bracketed mach_continuous_time in nanoseconds
}

// sleepDiscontinuityThresholdNS is the |Δ(MachContNS - MachAbsNS)| threshold
// (1 ms) above which Calibration.SleepDiscontinuity is flagged.
const sleepDiscontinuityThresholdNS = 1_000_000

// Calibration summarizes the ordinary least squares linear fit mapping GPU
// timestamps onto the CPU monotonic clock:
//
//	cpuNS ≈ Slope*(gpuNS - RefGPUNS) + RefCPUNS + InterceptNS
type Calibration struct {
	Samples              []ClockSample
	RefGPUNS             uint64
	RefCPUNS             uint64
	Slope                float64 // dimensionless; 1.0 indicates zero relative drift
	InterceptNS          float64 // residual intercept at RefGPUNS in nanoseconds
	DriftPPM             float64 // (Slope - 1) * 1e6
	MaxResidualNS        float64 // max |actual - predicted| across all samples
	RMSResidualNS        float64 // RMS residual across all samples
	MonotonicCPU         bool
	MonotonicGPU         bool
	SleepDiscontinuity   bool  // true when |Δ(MachContNS - MachAbsNS)| > 1ms across samples
	ClockDiscontinuityNS int64 // largest signed Δ(MachContNS - MachAbsNS) relative to the first sample
}

// GPUToCPUNS maps a raw GPU timestamp (ns) onto the CPU monotonic clock (ns).
func (c Calibration) GPUToCPUNS(gpuNS uint64) uint64 {
	dx := float64(int64(gpuNS) - int64(c.RefGPUNS))
	dy := c.Slope*dx + c.InterceptNS
	return uint64(int64(c.RefCPUNS) + int64(math.Round(dy)))
}

// FitCalibration fits an ordinary least squares line from GPU timestamps to
// CPU timestamps and computes monotonicity and residual statistics.
func FitCalibration(samples []ClockSample) (Calibration, error) {
	if len(samples) < 2 {
		return Calibration{}, fmt.Errorf("unifiedtrace: need at least 2 calibration samples, got %d", len(samples))
	}
	copied := make([]ClockSample, len(samples))
	copy(copied, samples)

	cal := Calibration{
		Samples:      copied,
		RefGPUNS:     copied[0].GPUNS,
		RefCPUNS:     copied[0].CPUNS,
		MonotonicCPU: true,
		MonotonicGPU: true,
	}
	for i := 1; i < len(copied); i++ {
		if copied[i].CPUNS < copied[i-1].CPUNS {
			cal.MonotonicCPU = false
		}
		if copied[i].GPUNS < copied[i-1].GPUNS {
			cal.MonotonicGPU = false
		}
	}

	cal.SleepDiscontinuity, cal.ClockDiscontinuityNS = detectSleepDiscontinuity(copied)

	// Center around the first sample so float64 retains full nanosecond precision.
	n := float64(len(copied))
	var sumX, sumY float64
	for _, s := range copied {
		x := float64(int64(s.GPUNS) - int64(cal.RefGPUNS))
		y := float64(int64(s.CPUNS) - int64(cal.RefCPUNS))
		sumX += x
		sumY += y
	}
	meanX := sumX / n
	meanY := sumY / n

	var sxx, sxy float64
	for _, s := range copied {
		x := float64(int64(s.GPUNS)-int64(cal.RefGPUNS)) - meanX
		y := float64(int64(s.CPUNS)-int64(cal.RefCPUNS)) - meanY
		sxx += x * x
		sxy += x * y
	}
	if sxx > 0 {
		cal.Slope = sxy / sxx
	} else {
		cal.Slope = 1.0
	}
	cal.InterceptNS = meanY - cal.Slope*meanX
	cal.DriftPPM = (cal.Slope - 1.0) * 1e6

	var sumSq float64
	for _, s := range copied {
		pred := cal.GPUToCPUNS(s.GPUNS)
		res := math.Abs(float64(int64(s.CPUNS) - int64(pred)))
		if res > cal.MaxResidualNS {
			cal.MaxResidualNS = res
		}
		sumSq += res * res
	}
	cal.RMSResidualNS = math.Sqrt(sumSq / n)
	return cal, nil
}

// Calibrator collects paired CPU/GPU clock samples from a Metal device and
// fits a monotonic [Calibration]. It is safe for concurrent use.
type Calibrator struct {
	device  metal.MTLDeviceObject
	clk     *MachClock
	mu      sync.Mutex
	samples []ClockSample
}

// NewCalibrator returns a Calibrator for device using a Mach monotonic clock.
func NewCalibrator(device metal.MTLDeviceObject) (*Calibrator, error) {
	if device.GetID() == 0 {
		return nil, errors.New("unifiedtrace: nil Metal device")
	}
	clk, err := NewMachClock()
	if err != nil {
		return nil, err
	}
	return &Calibrator{
		device: device,
		clk:    clk,
	}, nil
}

// Clock returns the underlying monotonic Mach clock.
func (c *Calibrator) Clock() *MachClock {
	return c.clk
}

// Sample collects a single paired CPU/GPU timestamp sample via
// MTLDevice.SampleTimestampsGpuTimestamp bracketed by Mach clock reads.
func (c *Calibrator) Sample() ClockSample {
	var cpuTS, gpuTS metal.MTLTimestamp
	a0 := c.clk.AbsoluteNowNS()
	c0 := c.clk.ContinuousNowNS()
	c.device.SampleTimestampsGpuTimestamp(&cpuTS, &gpuTS)
	a1 := c.clk.AbsoluteNowNS()
	c1 := c.clk.ContinuousNowNS()
	s := ClockSample{
		CPUNS:      uint64(cpuTS),
		GPUNS:      uint64(gpuTS),
		MachAbsNS:  a0 + (a1-a0)/2,
		MachContNS: c0 + (c1-c0)/2,
	}
	c.mu.Lock()
	c.samples = append(c.samples, s)
	c.mu.Unlock()
	return s
}

// SampleN collects n paired clock samples separated by interval.
func (c *Calibrator) SampleN(n int, interval time.Duration) []ClockSample {
	if n <= 0 {
		return nil
	}
	out := make([]ClockSample, 0, n)
	for i := range n {
		out = append(out, c.Sample())
		if interval > 0 && i+1 < n {
			time.Sleep(interval)
		}
	}
	return out
}

// Samples returns a snapshot of all collected clock samples.
func (c *Calibrator) Samples() []ClockSample {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]ClockSample, len(c.samples))
	copy(out, c.samples)
	return out
}

// Fit computes the linear [Calibration] over all samples collected so far.
func (c *Calibrator) Fit() (Calibration, error) {
	return FitCalibration(c.Samples())
}

// detectSleepDiscontinuity inspects (MachContNS - MachAbsNS) across samples.
// Because mach_continuous_time advances across system sleep while
// mach_absolute_time pauses, a jump with |Δ| > 1ms indicates sleep occurred.
func detectSleepDiscontinuity(samples []ClockSample) (bool, int64) {
	var (
		hasBase   bool
		baseOff   int64
		maxSigned int64
		maxAbs    uint64
	)
	for _, s := range samples {
		if s.MachAbsNS == 0 && s.MachContNS == 0 {
			continue
		}
		off := int64(s.MachContNS) - int64(s.MachAbsNS)
		if !hasBase {
			baseOff = off
			hasBase = true
			continue
		}
		delta := off - baseOff
		absDelta := uint64(delta)
		if delta < 0 {
			absDelta = uint64(-delta)
		}
		if absDelta > maxAbs {
			maxAbs = absDelta
			maxSigned = delta
		}
	}
	return maxAbs > sleepDiscontinuityThresholdNS, maxSigned
}
