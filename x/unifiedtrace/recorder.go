//go:build darwin

package unifiedtrace

import (
	"bytes"
	"errors"
	"fmt"
	"maps"
	"runtime/trace"
	"sync"
	"time"

	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/x/signpost"
)

const (
	defaultSubsystem          = "com.github.tmc.apple.unifiedtrace"
	defaultCalibrationSamples = 4
	defaultCalibrationStep    = 500 * time.Microsecond
)

// SignpostEvent records one x/signpost interval on the monotonic Mach clock.
type SignpostEvent struct {
	Name    string
	ID      signpost.ID
	StartNS uint64
	EndNS   uint64
	Args    map[string]any
}

// GPUEvent records Metal command buffer timestamps on the monotonic Mach clock.
type GPUEvent struct {
	Name          string
	CommitNS      uint64
	KernelStartNS uint64
	KernelEndNS   uint64
	GPUStartNS    uint64
	GPUEndNS      uint64
	CompleteNS    uint64
	Args          map[string]any
}

// SignpostSpan represents an in-flight signpost interval started by
// [Recorder.BeginSignpost]. Call [SignpostSpan.End] when the interval completes.
type SignpostSpan struct {
	rec     *Recorder
	name    string
	id      signpost.ID
	startNS uint64
	args    map[string]any
	ended   bool
}

// StartNS returns the monotonic start timestamp of the span in nanoseconds.
func (s *SignpostSpan) StartNS() uint64 {
	return s.startNS
}

// End emits the matching signpost interval end and records the completed
// [SignpostEvent] onto the recorder's timeline. Calling End more than once is
// a no-op and returns the previously recorded event.
func (s *SignpostSpan) End() SignpostEvent {
	endNS := s.rec.clk.AbsoluteNowNS()
	if !s.ended {
		s.ended = true
		s.rec.sp.IntervalEnd(s.id, s.name)
		ev := SignpostEvent{
			Name:    s.name,
			ID:      s.id,
			StartNS: s.startNS,
			EndNS:   endNS,
			Args:    cloneArgs(s.args),
		}
		s.rec.RecordSignpost(ev)
		return ev
	}
	return SignpostEvent{
		Name:    s.name,
		ID:      s.id,
		StartNS: s.startNS,
		EndNS:   endNS,
		Args:    cloneArgs(s.args),
	}
}

// Recorder captures Go runtime/trace, x/signpost intervals, and Metal GPU
// command buffer timestamps onto a unified monotonic timeline.
//
// A Recorder is safe for concurrent use between [Recorder.Start] and
// [Recorder.Stop].
type Recorder struct {
	device     metal.MTLDeviceObject
	deviceName string
	clk        *MachClock
	cal        *Calibrator
	sp         *signpost.Logger

	mu                 sync.Mutex
	started            bool
	stopped            bool
	startNS            uint64
	endNS              uint64
	continuousOffsetNS int64
	traceBuf           bytes.Buffer
	signposts          []SignpostEvent
	gpuEvents          []GPUEvent
}

// NewRecorder creates a Recorder for an optional Metal device and optional
// [signpost.Logger]. If device has a zero ID, GPU clock calibration is skipped
// and the recorder captures CPU runtime/trace and signpost events only. If sp
// is nil, a default PointsOfInterest logger is created.
func NewRecorder(device metal.MTLDeviceObject, sp *signpost.Logger) (*Recorder, error) {
	clk, err := NewMachClock()
	if err != nil {
		return nil, err
	}
	var (
		cal        *Calibrator
		deviceName string
	)
	if device.GetID() != 0 {
		cal = &Calibrator{
			device: device,
			clk:    clk,
		}
		deviceName = device.Name()
	}
	if sp == nil {
		sp = signpost.New(defaultSubsystem, signpost.PointsOfInterest)
	}
	return &Recorder{
		device:     device,
		deviceName: deviceName,
		clk:        clk,
		cal:        cal,
		sp:         sp,
	}, nil
}

// Clock returns the monotonic Mach clock used by the recorder.
func (r *Recorder) Clock() *MachClock {
	return r.clk
}

// Calibrator returns the CPU/GPU clock calibrator, or nil if no Metal device
// was provided.
func (r *Recorder) Calibrator() *Calibrator {
	return r.cal
}

// Start begins recording runtime/trace events and takes initial CPU/GPU clock
// calibration samples when a Metal device is configured.
func (r *Recorder) Start() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.started {
		return errors.New("unifiedtrace: recorder already started")
	}
	if err := trace.Start(&r.traceBuf); err != nil {
		return fmt.Errorf("unifiedtrace: start runtime/trace: %w", err)
	}
	if r.cal != nil {
		r.cal.SampleN(defaultCalibrationSamples, defaultCalibrationStep)
	}
	r.startNS = r.clk.AbsoluteNowNS()
	r.continuousOffsetNS = r.clk.ContinuousOffsetNS()
	r.started = true
	return nil
}

// SampleClock records an additional paired CPU/GPU timestamp sample during a run.
func (r *Recorder) SampleClock() (ClockSample, error) {
	if r.cal == nil {
		return ClockSample{}, errors.New("unifiedtrace: no Metal device for clock calibration")
	}
	return r.cal.Sample(), nil
}

// BeginSignpost emits an x/signpost interval begin and returns a [SignpostSpan]
// whose End method closes the interval and records it on the timeline.
func (r *Recorder) BeginSignpost(name string, args map[string]any) *SignpostSpan {
	id := r.sp.NewID()
	r.sp.IntervalBegin(id, name)
	startNS := r.clk.AbsoluteNowNS()
	return &SignpostSpan{
		rec:     r,
		name:    name,
		id:      id,
		startNS: startNS,
		args:    cloneArgs(args),
	}
}

// RecordSignpost appends a completed signpost event to the timeline.
func (r *Recorder) RecordSignpost(ev SignpostEvent) {
	r.mu.Lock()
	r.signposts = append(r.signposts, ev)
	r.mu.Unlock()
}

// RecordCommandBuffer extracts Metal kernel and GPU timestamps from a completed
// command buffer, associates them with commitNS, and appends a [GPUEvent].
func (r *Recorder) RecordCommandBuffer(name string, commitNS uint64, cb metal.MTLCommandBuffer, args map[string]any) GPUEvent {
	ev := GPUEvent{
		Name:          name,
		CommitNS:      commitNS,
		KernelStartNS: CFTimeToAbsNS(float64(cb.KernelStartTime())),
		KernelEndNS:   CFTimeToAbsNS(float64(cb.KernelEndTime())),
		GPUStartNS:    CFTimeToAbsNS(float64(cb.GPUStartTime())),
		GPUEndNS:      CFTimeToAbsNS(float64(cb.GPUEndTime())),
		CompleteNS:    r.clk.AbsoluteNowNS(),
		Args:          cloneArgs(args),
	}
	r.RecordGPUEvent(ev)
	return ev
}

// RecordGPUEvent appends a pre-populated GPU event to the timeline.
func (r *Recorder) RecordGPUEvent(ev GPUEvent) {
	r.mu.Lock()
	r.gpuEvents = append(r.gpuEvents, ev)
	r.mu.Unlock()
}

// Stop ends recording, collects post-run calibration samples, parses the
// captured Go execution trace, and returns the correlated [Timeline].
func (r *Recorder) Stop() (*Timeline, error) {
	r.mu.Lock()
	if !r.started {
		r.mu.Unlock()
		return nil, errors.New("unifiedtrace: recorder not started")
	}
	if r.stopped {
		r.mu.Unlock()
		return nil, errors.New("unifiedtrace: recorder already stopped")
	}
	r.stopped = true
	r.endNS = r.clk.AbsoluteNowNS()
	r.mu.Unlock()

	if r.cal != nil {
		r.cal.SampleN(defaultCalibrationSamples, defaultCalibrationStep)
	}
	trace.Stop()

	rawTrace := append([]byte(nil), r.traceBuf.Bytes()...)
	goTrace, err := ParseGoTrace(rawTrace)
	if err != nil {
		return nil, err
	}

	var cal Calibration
	if r.cal != nil {
		cal, err = r.cal.Fit()
		if err != nil {
			return nil, err
		}
	}

	r.mu.Lock()
	signposts := append([]SignpostEvent(nil), r.signposts...)
	gpuEvents := append([]GPUEvent(nil), r.gpuEvents...)
	tl := &Timeline{
		DeviceName:         r.deviceName,
		StartNS:            r.startNS,
		EndNS:              r.endNS,
		ContinuousOffsetNS: r.continuousOffsetNS,
		Calibration:        cal,
		GoTrace:            goTrace,
		RawGoTrace:         rawTrace,
		Signposts:          signposts,
		GPUEvents:          gpuEvents,
	}
	r.mu.Unlock()
	return tl, nil
}

func cloneArgs(src map[string]any) map[string]any {
	if len(src) == 0 {
		return nil
	}
	dst := make(map[string]any, len(src))
	maps.Copy(dst, src)
	return dst
}
