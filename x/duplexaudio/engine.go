//go:build darwin

package duplexaudio

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
	"time"
	"unsafe"

	"github.com/tmc/apple/x/workgroup"
)

var (
	// ErrInvalidConfig is returned when Config contains unsupported parameters.
	ErrInvalidConfig = errors.New("duplexaudio: invalid config")
	// ErrClosed is returned when an operation is attempted on a closed Engine.
	ErrClosed = errors.New("duplexaudio: engine closed")
	// ErrAlreadyStarted is returned when Start is called on a running Engine.
	ErrAlreadyStarted = errors.New("duplexaudio: engine already started")
	// ErrPermissionDenied is returned in ModeLive when microphone TCC
	// authorization is not granted.
	ErrPermissionDenied = errors.New("duplexaudio: microphone permission not authorized")
	// ErrNoDevice is returned in ModeLive when no audio device is available.
	ErrNoDevice = errors.New("duplexaudio: no audio device available")
)

// Mode selects how [Engine] drives audio I/O.
type Mode int

const (
	// ModeAuto probes the host and uses ModeLive if audio devices and
	// microphone authorization are available; otherwise it falls back to
	// ModeLoopback without triggering TCC prompts.
	ModeAuto Mode = iota
	// ModeLoopback runs a deterministic in-process full-duplex render loop
	// (optionally pinned with x/workgroup) without touching hardware or TCC.
	ModeLoopback
	// ModeLive opens a macOS AudioUnit (VoiceProcessingIO or HALOutput).
	// It refuses to start if Probe reports missing devices or unauthorized mic.
	ModeLive
)

// String returns a human-readable name for m.
func (m Mode) String() string {
	switch m {
	case ModeAuto:
		return "auto"
	case ModeLoopback:
		return "loopback"
	case ModeLive:
		return "live"
	default:
		return fmt.Sprintf("Mode(%d)", int(m))
	}
}

// Config configures a full-duplex [Engine].
type Config struct {
	// SampleRate in Hz. Supported values are 16000, 24000, and 48000.
	// Defaults to 24000.
	SampleRate int
	// Channels per frame (1 for mono, 2 for stereo). Defaults to 1.
	Channels int
	// FrameSize is the number of frames processed per render slice.
	// Defaults to 256 (~10.67 ms at 24 kHz).
	FrameSize int
	// RingCapacity is the sample capacity of each lock-free ring buffer.
	// Defaults to 8 * FrameSize * Channels.
	RingCapacity int
	// VoiceProcessing enables hardware AEC/AGC via
	// kAudioUnitSubType_VoiceProcessingIO in live mode.
	VoiceProcessing bool
	// AGC enables automatic gain control when VoiceProcessing is true.
	AGC bool
	// Workgroup pins the loopback/audio worker thread to a macOS os_workgroup
	// at UserInteractive QoS using x/workgroup.
	Workgroup bool
	// Mode selects ModeAuto, ModeLoopback, or ModeLive.
	Mode Mode
	// LoopbackEcho copies rendered playback slices into the capture ring in
	// ModeLoopback so callers can verify full-duplex round-trip audio and
	// barge-in silence end-to-end.
	LoopbackEcho bool
}

func (c Config) withDefaults() (Config, error) {
	if c.SampleRate == 0 {
		c.SampleRate = 24000
	}
	switch c.SampleRate {
	case 16000, 24000, 48000:
	default:
		return c, fmt.Errorf("%w: unsupported sample rate %d (want 16000, 24000, or 48000)", ErrInvalidConfig, c.SampleRate)
	}
	if c.Channels == 0 {
		c.Channels = 1
	}
	if c.Channels < 1 || c.Channels > 2 {
		return c, fmt.Errorf("%w: unsupported channel count %d (want 1 or 2)", ErrInvalidConfig, c.Channels)
	}
	if c.FrameSize == 0 {
		c.FrameSize = 256
	}
	if c.FrameSize < 16 || c.FrameSize > 4096 {
		return c, fmt.Errorf("%w: frame size %d out of range [16, 4096]", ErrInvalidConfig, c.FrameSize)
	}
	if c.RingCapacity == 0 {
		c.RingCapacity = c.FrameSize * c.Channels * 8
	}
	if c.Mode < ModeAuto || c.Mode > ModeLive {
		return c, fmt.Errorf("%w: unknown mode %d", ErrInvalidConfig, c.Mode)
	}
	return c, nil
}

// EngineStats is a point-in-time snapshot of [Engine] counters and latency.
type EngineStats struct {
	Mode                  Mode
	SampleRate            int
	Channels              int
	FrameSize             int
	VoiceProcessingActive bool
	WorkgroupActive       bool
	RenderCallbacks       uint64
	PlaybackUnderruns     uint64
	PlaybackOverruns      uint64
	CaptureUnderruns      uint64
	CaptureOverruns       uint64
	BargeInCount          uint64
	LastBargeInLatency    time.Duration
	MaxBargeInLatency     time.Duration
}

// Engine manages lock-free full-duplex float32 playback and capture streams
// with instant barge-in flush-to-silence.
//
// The zero value is not usable; create one with [NewEngine].
type Engine struct {
	cfg      Config
	playback *RingBuffer
	capture  *RingBuffer

	mu                    sync.Mutex
	started               bool
	closed                bool
	activeMode            Mode
	voiceProcessingActive bool
	workgroupActive       bool
	wg                    *workgroup.Group
	cancel                context.CancelFunc
	loopDone              chan struct{}

	// Live AudioUnit state (used in ModeLive).
	unit             unsafe.Pointer
	liveHandle       uintptr
	liveInputScratch []float32

	// Atomic metrics & barge-in coordination (safe for RT callbacks).
	renderCallbacks  atomic.Uint64
	bargeInReqSeq    atomic.Uint64
	bargeInAckSeq    atomic.Uint64
	bargeInCount     atomic.Uint64
	lastBargeInNanos atomic.Int64
	maxBargeInNanos  atomic.Int64
	runningFlag      atomic.Bool
}

// NewEngine creates a full-duplex audio [Engine] with the given configuration.
func NewEngine(cfg Config) (*Engine, error) {
	cfg, err := cfg.withDefaults()
	if err != nil {
		return nil, err
	}
	return &Engine{
		cfg:      cfg,
		playback: NewRingBuffer(cfg.RingCapacity),
		capture:  NewRingBuffer(cfg.RingCapacity),
	}, nil
}

// Start begins audio processing. In [ModeAuto], Start probes the host and
// chooses live hardware only when audio devices exist and microphone permission
// is already authorized; otherwise it starts in [ModeLoopback].
func (e *Engine) Start(ctx context.Context) error {
	if ctx == nil {
		ctx = context.Background()
	}
	e.mu.Lock()
	defer e.mu.Unlock()

	if e.closed {
		return ErrClosed
	}
	if e.started {
		return ErrAlreadyStarted
	}

	mode := e.cfg.Mode
	var caps HostCapabilities
	if mode == ModeAuto || mode == ModeLive {
		caps = Probe()
	}
	if mode == ModeAuto {
		if (caps.HasOutputDevice || caps.HasInputDevice) && (!caps.HasInputDevice || caps.MicPermission == PermissionAuthorized) {
			mode = ModeLive
		} else {
			mode = ModeLoopback
		}
	}

	if e.cfg.Workgroup {
		if g, err := workgroup.New("duplexaudio"); err == nil {
			e.wg = g
			e.workgroupActive = true
		}
	}

	if mode == ModeLive {
		if err := e.startLiveAudioUnit(caps); err != nil {
			if e.wg != nil {
				_ = e.wg.Close()
				e.wg = nil
				e.workgroupActive = false
			}
			return err
		}
		e.activeMode = ModeLive
		e.started = true
		e.runningFlag.Store(true)
		return nil
	}

	// Start deterministic loopback render loop, pinned via x/workgroup if enabled.
	loopCtx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	e.cancel = cancel
	e.loopDone = done
	e.activeMode = ModeLoopback
	e.started = true
	e.runningFlag.Store(true)

	go e.runLoopback(loopCtx, done)
	return nil
}

func (e *Engine) runLoopback(ctx context.Context, done chan struct{}) {
	defer close(done)
	defer e.runningFlag.Store(false)

	loop := func(ctx context.Context) error {
		sliceSamples := e.cfg.FrameSize * e.cfg.Channels
		out := make([]float32, sliceSamples)
		sliceDur := time.Duration(int64(e.cfg.FrameSize)*int64(time.Second)) / time.Duration(e.cfg.SampleRate)
		if sliceDur < 500*time.Microsecond {
			sliceDur = 500 * time.Microsecond
		}

		next := time.Now().Add(sliceDur)
		for {
			if ctx.Err() != nil {
				return nil
			}
			now := time.Now()
			if wait := next.Sub(now); wait > 0 {
				timer := time.NewTimer(wait)
				select {
				case <-ctx.Done():
					timer.Stop()
					return nil
				case <-timer.C:
				}
			}
			next = next.Add(sliceDur)
			// Avoid unbounded catch-up burst if the host slept.
			if behind := time.Since(next); behind > 4*sliceDur {
				next = time.Now().Add(sliceDur)
			}

			e.RenderSlice(out, nil)
		}
	}

	if e.wg != nil {
		_ = workgroup.RunPinned(ctx, workgroup.UserInteractive, e.wg, loop)
		return
	}
	_ = loop(ctx)
}

// RenderSlice executes one synchronous full-duplex audio slice: it drains
// playback samples into playbackOut (zero-filling on underrun or barge-in),
// acknowledges any pending [Engine.BargeIn], and writes captureIn (or
// playbackOut when [Config.LoopbackEcho] is enabled and captureIn is nil) into
// the capture ring buffer.
//
// RenderSlice is safe to call directly in deterministic offline tests without
// calling [Engine.Start].
func (e *Engine) RenderSlice(playbackOut, captureIn []float32) {
	e.renderCallbacks.Add(1)
	if len(playbackOut) > 0 {
		e.playback.Read(playbackOut)
	}
	e.ackBargeIn()
	if len(captureIn) > 0 {
		e.capture.Write(captureIn)
	} else if e.cfg.LoopbackEcho && len(playbackOut) > 0 {
		e.capture.Write(playbackOut)
	}
}

func (e *Engine) ackBargeIn() {
	req := e.bargeInReqSeq.Load()
	if req != e.bargeInAckSeq.Load() {
		e.bargeInAckSeq.Store(req)
	}
}

// WritePlayback enqueues float32 playback samples into the lock-free playback
// ring buffer and returns the number of samples written.
func (e *Engine) WritePlayback(samples []float32) int {
	return e.playback.Write(samples)
}

// ReadCapture drains captured float32 samples into dst and returns the number
// of samples read. Remaining elements of dst are zero-filled.
func (e *Engine) ReadCapture(dst []float32) int {
	return e.capture.Read(dst)
}

// BargeIn immediately flushes all queued playback audio to silence.
//
// When the engine is running, BargeIn waits (up to 50 ms) for the active render
// loop or AudioUnit callback to observe the flush and emit a silent slice,
// returning the measured flush-to-silence latency. When the engine is stopped,
// BargeIn returns the immediate flush latency.
func (e *Engine) BargeIn() time.Duration {
	start := time.Now()
	e.playback.Flush()
	seq := e.bargeInReqSeq.Add(1)

	if e.runningFlag.Load() {
		deadline := start.Add(50 * time.Millisecond)
		for e.bargeInAckSeq.Load() < seq && e.runningFlag.Load() {
			if time.Now().After(deadline) {
				break
			}
			runtime.Gosched()
		}
	}

	lat := time.Since(start)
	e.bargeInCount.Add(1)
	ns := lat.Nanoseconds()
	e.lastBargeInNanos.Store(ns)
	for {
		cur := e.maxBargeInNanos.Load()
		if ns <= cur || e.maxBargeInNanos.CompareAndSwap(cur, ns) {
			break
		}
	}
	return lat
}

// PlaybackRing returns the underlying lock-free playback ring buffer.
func (e *Engine) PlaybackRing() *RingBuffer { return e.playback }

// CaptureRing returns the underlying lock-free capture ring buffer.
func (e *Engine) CaptureRing() *RingBuffer { return e.capture }

// Mode returns the active operating mode (after [Engine.Start]) or the
// configured mode before Start.
func (e *Engine) Mode() Mode {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.started {
		return e.activeMode
	}
	return e.cfg.Mode
}

// Stats returns a snapshot of the engine's counters and barge-in latencies.
func (e *Engine) Stats() EngineStats {
	e.mu.Lock()
	mode := e.activeMode
	if !e.started {
		mode = e.cfg.Mode
	}
	vpio := e.voiceProcessingActive
	wgActive := e.workgroupActive
	e.mu.Unlock()

	return EngineStats{
		Mode:                  mode,
		SampleRate:            e.cfg.SampleRate,
		Channels:              e.cfg.Channels,
		FrameSize:             e.cfg.FrameSize,
		VoiceProcessingActive: vpio,
		WorkgroupActive:       wgActive,
		RenderCallbacks:       e.renderCallbacks.Load(),
		PlaybackUnderruns:     e.playback.Underruns(),
		PlaybackOverruns:      e.playback.Overruns(),
		CaptureUnderruns:      e.capture.Underruns(),
		CaptureOverruns:       e.capture.Overruns(),
		BargeInCount:          e.bargeInCount.Load(),
		LastBargeInLatency:    time.Duration(e.lastBargeInNanos.Load()),
		MaxBargeInLatency:     time.Duration(e.maxBargeInNanos.Load()),
	}
}

// Stop halts audio processing without closing the engine. Stop is idempotent.
func (e *Engine) Stop() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.stopLocked()
	return nil
}

// Keep the lifecycle lock until the worker has stopped using the rings and
// workgroup. The render loop never acquires mu.
func (e *Engine) stopLocked() {
	if !e.started {
		return
	}
	e.started = false
	e.runningFlag.Store(false)
	if e.activeMode == ModeLive {
		e.stopLiveAudioUnit()
	} else {
		e.cancel()
		<-e.loopDone
		e.cancel = nil
		e.loopDone = nil
	}
	if e.wg != nil {
		_ = e.wg.Close()
		e.wg = nil
		e.workgroupActive = false
	}
}

// Close stops audio processing and marks the engine as closed. Close is
// idempotent.
func (e *Engine) Close() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.closed = true
	e.stopLocked()
	return nil
}
