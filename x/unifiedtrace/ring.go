//go:build darwin

package unifiedtrace

import (
	"bytes"
	"fmt"
	"io"
	"math"
	"sync"
	"sync/atomic"
	"time"

	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/x/signpost"
)

const (
	defaultMaxSpans            = 4096
	defaultMaxGPUEvents        = 4096
	defaultMaxCounters         = 4096
	defaultMaxMarkers          = 1024
	defaultMaxSignposts        = 4096
	defaultMaxClockSamples     = 256
	defaultClockAnchorInterval = time.Second
)

// RingOptions configures the fixed capacities and lazy clock anchoring interval
// of a [Ring]. Zero values select sensible defaults.
type RingOptions struct {
	MaxSpans            int
	MaxCounters         int
	MaxMarkers          int
	MaxSignposts        int
	MaxClockSamples     int
	ClockAnchorInterval time.Duration
	Signpost            *signpost.Logger // optional; nil uses default PointsOfInterest logger
}

// Ring maintains bounded in-memory ring buffers of side-channel telemetry
// (signposts, GPU events, counters, markers, generic spans, and clock anchors)
// designed to pair with Go's [runtime/trace.FlightRecorder].
//
// Ring spawns no background goroutines. Clock samples are anchored lazily at
// most once per ClockAnchorInterval on Record calls and on [Ring.Snapshot].
// A Ring is safe for concurrent use.
type Ring struct {
	device           metal.MTLDeviceObject
	deviceName       string
	clk              *MachClock
	sp               *signpost.Logger
	anchorIntervalNS uint64
	lastAnchorNS     atomic.Uint64

	mu           sync.Mutex
	signposts    ringBuf[SignpostEvent]
	gpuEvents    ringBuf[GPUEvent]
	counters     ringBuf[CounterSample]
	markers      ringBuf[MarkerEvent]
	spans        ringBuf[SpanEvent]
	clockSamples ringBuf[ClockSample]
}

// NewRing creates a bounded [Ring] for an optional Metal device. If device has
// a zero ID, GPU timestamp sampling is skipped and Mach clock anchors are still
// collected for sleep-discontinuity detection.
func NewRing(device metal.MTLDeviceObject, opts RingOptions) (*Ring, error) {
	clk, err := NewMachClock()
	if err != nil {
		return nil, err
	}
	maxSpans := opts.MaxSpans
	if maxSpans <= 0 {
		maxSpans = defaultMaxSpans
	}
	maxCounters := opts.MaxCounters
	if maxCounters <= 0 {
		maxCounters = defaultMaxCounters
	}
	maxMarkers := opts.MaxMarkers
	if maxMarkers <= 0 {
		maxMarkers = defaultMaxMarkers
	}
	maxSignposts := opts.MaxSignposts
	if maxSignposts <= 0 {
		maxSignposts = defaultMaxSignposts
	}
	maxClockSamples := opts.MaxClockSamples
	if maxClockSamples <= 0 {
		maxClockSamples = defaultMaxClockSamples
	}
	interval := opts.ClockAnchorInterval
	if interval <= 0 {
		interval = defaultClockAnchorInterval
	}
	sp := opts.Signpost
	if sp == nil {
		sp = signpost.New(defaultSubsystem, signpost.PointsOfInterest)
	}

	var deviceName string
	if device.GetID() != 0 {
		deviceName = device.Name()
	}

	r := &Ring{
		device:           device,
		deviceName:       deviceName,
		clk:              clk,
		sp:               sp,
		anchorIntervalNS: uint64(interval),
		signposts:        newRingBuf[SignpostEvent](maxSignposts),
		gpuEvents:        newRingBuf[GPUEvent](max(maxSpans, defaultMaxGPUEvents)),
		counters:         newRingBuf[CounterSample](maxCounters),
		markers:          newRingBuf[MarkerEvent](maxMarkers),
		spans:            newRingBuf[SpanEvent](maxSpans),
		clockSamples:     newRingBuf[ClockSample](maxClockSamples),
	}
	r.SampleClock()
	return r, nil
}

// Clock returns the monotonic Mach clock used by the ring.
func (r *Ring) Clock() *MachClock {
	return r.clk
}

// SampleClock captures a paired CPU/GPU (when a Metal device is configured) and
// Mach absolute/continuous clock anchor and appends it to the bounded clock ring.
func (r *Ring) SampleClock() ClockSample {
	var s ClockSample
	if r.device.GetID() != 0 {
		var cpuTS, gpuTS metal.MTLTimestamp
		a0 := r.clk.AbsoluteNowNS()
		c0 := r.clk.ContinuousNowNS()
		r.device.SampleTimestampsGpuTimestamp(&cpuTS, &gpuTS)
		a1 := r.clk.AbsoluteNowNS()
		c1 := r.clk.ContinuousNowNS()
		s = ClockSample{
			CPUNS:      uint64(cpuTS),
			GPUNS:      uint64(gpuTS),
			MachAbsNS:  a0 + (a1-a0)/2,
			MachContNS: c0 + (c1-c0)/2,
		}
	} else {
		a0 := r.clk.AbsoluteNowNS()
		c0 := r.clk.ContinuousNowNS()
		a1 := r.clk.AbsoluteNowNS()
		absMid := a0 + (a1-a0)/2
		s = ClockSample{
			CPUNS:      absMid,
			MachAbsNS:  absMid,
			MachContNS: c0,
		}
	}
	r.lastAnchorNS.Store(s.MachAbsNS)
	r.mu.Lock()
	r.clockSamples.push(s)
	r.mu.Unlock()
	return s
}

func (r *Ring) maybeAnchorClock(nowNS uint64) {
	if r.anchorIntervalNS == 0 {
		return
	}
	if nowNS == 0 {
		nowNS = r.clk.AbsoluteNowNS()
	}
	last := r.lastAnchorNS.Load()
	if nowNS > last && nowNS-last >= r.anchorIntervalNS {
		if r.lastAnchorNS.CompareAndSwap(last, nowNS) {
			r.SampleClock()
		}
	}
}

// BeginSignpost emits an x/signpost interval begin and returns a [SignpostSpan]
// whose End method records the completed interval into the ring.
func (r *Ring) BeginSignpost(name string, args map[string]any) *SignpostSpan {
	id := r.sp.NewID()
	r.sp.IntervalBegin(id, name)
	startNS := r.clk.AbsoluteNowNS()
	r.maybeAnchorClock(startNS)
	return &SignpostSpan{
		clk:     r.clk,
		sp:      r.sp,
		record:  r.RecordSignpost,
		name:    name,
		id:      id,
		startNS: startNS,
		args:    cloneArgs(args),
	}
}

// RecordSignpost pushes a completed signpost event into the bounded ring.
func (r *Ring) RecordSignpost(ev SignpostEvent) {
	r.maybeAnchorClock(ev.EndNS)
	r.mu.Lock()
	r.signposts.push(ev)
	r.mu.Unlock()
}

// RecordCommandBuffer extracts Metal kernel and GPU timestamps from a completed
// command buffer and pushes a [GPUEvent] into the bounded ring.
func (r *Ring) RecordCommandBuffer(name string, commitNS uint64, cb metal.MTLCommandBuffer, args map[string]any) GPUEvent {
	nowNS := r.clk.AbsoluteNowNS()
	ev := GPUEvent{
		Name:          name,
		CommitNS:      commitNS,
		KernelStartNS: CFTimeToAbsNS(float64(cb.KernelStartTime())),
		KernelEndNS:   CFTimeToAbsNS(float64(cb.KernelEndTime())),
		GPUStartNS:    CFTimeToAbsNS(float64(cb.GPUStartTime())),
		GPUEndNS:      CFTimeToAbsNS(float64(cb.GPUEndTime())),
		CompleteNS:    nowNS,
		Args:          cloneArgs(args),
	}
	r.RecordGPUEvent(ev)
	return ev
}

// RecordGPUEvent pushes a pre-populated GPU event into the bounded ring.
func (r *Ring) RecordGPUEvent(ev GPUEvent) {
	r.maybeAnchorClock(ev.CompleteNS)
	r.mu.Lock()
	r.gpuEvents.push(ev)
	r.mu.Unlock()
}

// RecordCounter pushes a counter sample at tsNS (or current mach_absolute_time
// if tsNS is 0) into the bounded ring.
func (r *Ring) RecordCounter(name string, tsNS uint64, values map[string]float64) {
	if tsNS == 0 {
		tsNS = r.clk.AbsoluteNowNS()
	}
	r.maybeAnchorClock(tsNS)
	r.mu.Lock()
	r.counters.push(CounterSample{
		Name:   name,
		TSNS:   tsNS,
		Values: cloneFloatMap(values),
	})
	r.mu.Unlock()
}

// RecordMarker pushes a global instant marker at tsNS (or current
// mach_absolute_time if tsNS is 0) into the bounded ring.
func (r *Ring) RecordMarker(name string, tsNS uint64, args map[string]any) {
	if tsNS == 0 {
		tsNS = r.clk.AbsoluteNowNS()
	}
	r.maybeAnchorClock(tsNS)
	r.mu.Lock()
	r.markers.push(MarkerEvent{
		Name: name,
		TSNS: tsNS,
		Args: cloneArgs(args),
	})
	r.mu.Unlock()
}

// RecordSpan pushes a generic duration span on a named track into the bounded ring.
func (r *Ring) RecordSpan(track, name string, startNS, endNS uint64, args map[string]any) {
	r.maybeAnchorClock(endNS)
	r.mu.Lock()
	r.spans.push(SpanEvent{
		Track:   track,
		Name:    name,
		StartNS: startNS,
		EndNS:   endNS,
		Args:    cloneArgs(args),
	})
	r.mu.Unlock()
}

// Snapshot captures goTrace (typically a [*runtime/trace.FlightRecorder]) into
// RawGoTrace, parses it to determine the monotonic window [minMonoNS, maxMonoNS],
// slices all side-event rings to that window, and fits an OLS [Calibration] over
// only the clock samples bracketing the snapshot window.
//
// Snapshot is non-destructive and may be called repeatedly while recording continues.
func (r *Ring) Snapshot(goTrace io.WriterTo) (*Timeline, error) {
	r.SampleClock()

	var (
		rawTrace    []byte
		parsedTrace *GoTrace
		err         error
	)
	if goTrace != nil {
		var buf bytes.Buffer
		if _, err = goTrace.WriteTo(&buf); err != nil {
			return nil, fmt.Errorf("unifiedtrace: write go trace snapshot: %w", err)
		}
		rawTrace = buf.Bytes()
		parsedTrace, err = ParseGoTrace(rawTrace)
		if err != nil {
			return nil, err
		}
	}

	var (
		minMonoNS uint64
		maxMonoNS uint64 = math.MaxUint64
		hasWindow bool
	)
	if parsedTrace != nil && parsedTrace.MinMonoNS > 0 && parsedTrace.MaxMonoNS >= parsedTrace.MinMonoNS {
		minMonoNS = parsedTrace.MinMonoNS
		maxMonoNS = parsedTrace.MaxMonoNS
		hasWindow = true
	}

	r.mu.Lock()
	signposts := r.signposts.snapshot(func(ev SignpostEvent) bool {
		if !hasWindow {
			return true
		}
		end := ev.EndNS
		if end == 0 {
			end = ev.StartNS
		}
		return end >= minMonoNS && ev.StartNS <= maxMonoNS
	})
	gpuEvents := r.gpuEvents.snapshot(func(ev GPUEvent) bool {
		if !hasWindow {
			return true
		}
		lo, hi := gpuEventBounds(ev)
		return hi >= minMonoNS && lo <= maxMonoNS
	})
	counters := r.counters.snapshot(func(ev CounterSample) bool {
		if !hasWindow {
			return true
		}
		return ev.TSNS >= minMonoNS && ev.TSNS <= maxMonoNS
	})
	markers := r.markers.snapshot(func(ev MarkerEvent) bool {
		if !hasWindow {
			return true
		}
		return ev.TSNS >= minMonoNS && ev.TSNS <= maxMonoNS
	})
	spans := r.spans.snapshot(func(ev SpanEvent) bool {
		if !hasWindow {
			return true
		}
		end := ev.EndNS
		if end == 0 {
			end = ev.StartNS
		}
		return end >= minMonoNS && ev.StartNS <= maxMonoNS
	})
	allClockSamples := r.clockSamples.snapshot(nil)
	r.mu.Unlock()

	bracketing := bracketClockSamples(allClockSamples, minMonoNS, maxMonoNS)
	var cal Calibration
	if len(bracketing) >= 2 {
		cal, err = FitCalibration(bracketing)
		if err != nil {
			return nil, err
		}
	} else if len(bracketing) == 1 {
		cal.Samples = bracketing
	}

	startNS, endNS := minMonoNS, maxMonoNS
	if !hasWindow {
		startNS, endNS = 0, 0
		updateBounds := func(ts uint64) {
			if ts == 0 {
				return
			}
			if startNS == 0 || ts < startNS {
				startNS = ts
			}
			if ts > endNS {
				endNS = ts
			}
		}
		for _, sp := range signposts {
			updateBounds(sp.StartNS)
			updateBounds(sp.EndNS)
		}
		for _, ev := range gpuEvents {
			lo, hi := gpuEventBounds(ev)
			updateBounds(lo)
			updateBounds(hi)
		}
		for _, c := range counters {
			updateBounds(c.TSNS)
		}
		for _, m := range markers {
			updateBounds(m.TSNS)
		}
		for _, sp := range spans {
			updateBounds(sp.StartNS)
			updateBounds(sp.EndNS)
		}
		if endNS == 0 {
			now := r.clk.AbsoluteNowNS()
			startNS, endNS = now, now
		}
	}

	return &Timeline{
		DeviceName:         r.deviceName,
		StartNS:            startNS,
		EndNS:              endNS,
		ContinuousOffsetNS: r.clk.ContinuousOffsetNS(),
		Calibration:        cal,
		GoTrace:            parsedTrace,
		RawGoTrace:         rawTrace,
		Signposts:          signposts,
		GPUEvents:          gpuEvents,
		Counters:           counters,
		Markers:            markers,
		Spans:              spans,
	}, nil
}

func gpuEventBounds(ev GPUEvent) (lo, hi uint64) {
	for _, ts := range []uint64{ev.CommitNS, ev.KernelStartNS, ev.GPUStartNS, ev.KernelEndNS, ev.GPUEndNS, ev.CompleteNS} {
		if ts == 0 {
			continue
		}
		if lo == 0 || ts < lo {
			lo = ts
		}
		if ts > hi {
			hi = ts
		}
	}
	return lo, hi
}

func bracketClockSamples(samples []ClockSample, minNS, maxNS uint64) []ClockSample {
	if len(samples) == 0 {
		return nil
	}
	if minNS == 0 && maxNS == math.MaxUint64 {
		return samples
	}
	leftIdx := -1
	rightIdx := -1
	var inWindow []ClockSample
	for i, s := range samples {
		ts := s.MachAbsNS
		if ts == 0 {
			ts = s.CPUNS
		}
		if ts < minNS {
			leftIdx = i
		} else if ts <= maxNS {
			inWindow = append(inWindow, s)
		} else {
			rightIdx = i
			break
		}
	}
	out := make([]ClockSample, 0, len(inWindow)+2)
	if leftIdx >= 0 {
		out = append(out, samples[leftIdx])
	}
	out = append(out, inWindow...)
	if rightIdx >= 0 {
		out = append(out, samples[rightIdx])
	}
	if len(out) < 2 && len(samples) >= 2 {
		if leftIdx > 0 && len(inWindow) == 0 && rightIdx < 0 {
			out = []ClockSample{samples[leftIdx-1], samples[leftIdx]}
		} else if rightIdx >= 0 && rightIdx+1 < len(samples) && leftIdx < 0 && len(inWindow) == 0 {
			out = []ClockSample{samples[rightIdx], samples[rightIdx+1]}
		}
	}
	return out
}

type ringBuf[T any] struct {
	buf   []T
	head  int
	count int
}

func newRingBuf[T any](capacity int) ringBuf[T] {
	return ringBuf[T]{buf: make([]T, capacity)}
}

func (rb *ringBuf[T]) push(v T) {
	if len(rb.buf) == 0 {
		return
	}
	rb.buf[rb.head] = v
	rb.head = (rb.head + 1) % len(rb.buf)
	if rb.count < len(rb.buf) {
		rb.count++
	}
}

func (rb *ringBuf[T]) snapshot(keep func(T) bool) []T {
	if rb.count == 0 {
		return nil
	}
	start := (rb.head - rb.count + len(rb.buf)) % len(rb.buf)
	var out []T
	for i := range rb.count {
		v := rb.buf[(start+i)%len(rb.buf)]
		if keep == nil || keep(v) {
			out = append(out, v)
		}
	}
	return out
}
