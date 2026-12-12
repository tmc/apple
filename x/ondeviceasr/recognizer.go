//go:build darwin

package ondeviceasr

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	"github.com/tmc/apple/avfaudio"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/speech"
)

var (
	// ErrUnsupportedLocale is returned when SFSpeechRecognizer cannot be
	// initialized for the requested locale.
	ErrUnsupportedLocale = errors.New("ondeviceasr: unsupported locale")
	// ErrNotAuthorized is returned when Speech Recognition TCC authorization
	// is not AuthAuthorized.
	ErrNotAuthorized = errors.New("ondeviceasr: speech recognition not authorized")
	// ErrUnavailable is returned when SFSpeechRecognizer.isAvailable is false.
	ErrUnavailable = errors.New("ondeviceasr: speech recognizer unavailable")
	// ErrOnDeviceUnsupported is returned when RequiresOnDevice is true but the
	// recognizer reports supportsOnDeviceRecognition == false.
	ErrOnDeviceUnsupported = errors.New("ondeviceasr: on-device recognition unsupported for locale")
	// ErrClosed is returned when an operation is attempted on a closed
	// Recognizer or Session.
	ErrClosed = errors.New("ondeviceasr: closed")
	// ErrEmptyAudio is returned when an empty audio slice or buffer is passed.
	ErrEmptyAudio = errors.New("ondeviceasr: empty audio")
)

// TaskHint hints to Apple's Speech recognizer what kind of speech is expected.
type TaskHint int

const (
	TaskHintUnspecified TaskHint = iota
	TaskHintDictation
	TaskHintSearch
	TaskHintConfirmation
)

func (h TaskHint) toSF() speech.SFSpeechRecognitionTaskHint {
	switch h {
	case TaskHintDictation:
		return speech.SFSpeechRecognitionTaskHintDictation
	case TaskHintSearch:
		return speech.SFSpeechRecognitionTaskHintSearch
	case TaskHintConfirmation:
		return speech.SFSpeechRecognitionTaskHintConfirmation
	default:
		return speech.SFSpeechRecognitionTaskHintUnspecified
	}
}

// Options configures a [Recognizer].
type Options struct {
	// RequiresOnDevice forces recognition to stay completely on-device without
	// sending audio over the network.
	RequiresOnDevice bool
	// PartialResults enables intermediate hypothesis callbacks during streaming.
	PartialResults bool
	// AddsPunctuation asks Speech to insert punctuation in recognized text.
	AddsPunctuation bool
	// TaskHint guides the language model (for example TaskHintDictation).
	TaskHint TaskHint
	// ContextualStrings biases recognition toward domain-specific words or
	// commands (Apple recommends <= 100 short phrases).
	ContextualStrings []string
}

// DefaultOptions returns recommended defaults for low-latency on-device
// dictation and voice control.
func DefaultOptions() Options {
	return Options{
		RequiresOnDevice: true,
		PartialResults:   true,
		AddsPunctuation:  true,
		TaskHint:         TaskHintDictation,
	}
}

// Segment is a single timed utterance segment from [speech.SFTranscriptionSegment].
type Segment struct {
	Text         string
	Confidence   float32
	Timestamp    time.Duration
	Duration     time.Duration
	Alternatives []string
}

// TranscriptEvent carries a partial or final transcription update from
// [Recognizer.TranscribeFile] or [Session.Events].
type TranscriptEvent struct {
	Text     string
	Final    bool
	Segments []Segment
	Latency  time.Duration
	Err      error
}

// Recognizer wraps Apple's [speech.SFSpeechRecognizer] on a background
// [foundation.OperationQueue] for zero-cgo file and streaming speech
// recognition.
//
// The zero value is not usable; create one with [NewRecognizer].
type Recognizer struct {
	mu     sync.Mutex
	rec    speech.SFSpeechRecognizer
	queue  foundation.OperationQueue
	locale string
	opts   Options
	closed bool
}

// NewRecognizer creates a [Recognizer] for locale (for example "en-US"; empty
// selects the system default locale). If opts is nil, [DefaultOptions] is used.
//
// NewRecognizer does not prompt for TCC authorization; authorization is checked
// when [Recognizer.TranscribeFile] or [Recognizer.StartStream] is called.
func NewRecognizer(locale string, opts *Options) (*Recognizer, error) {
	cfg := DefaultOptions()
	if opts != nil {
		cfg = *opts
		if len(opts.ContextualStrings) > 0 {
			cfg.ContextualStrings = append([]string(nil), opts.ContextualStrings...)
		}
	}

	var (
		rec      speech.SFSpeechRecognizer
		queue    foundation.OperationQueue
		resolved = locale
		initErr  error
	)
	withAutoreleasePool(func() {
		if locale == "" {
			rec = speech.NewSFSpeechRecognizer()
		} else {
			nsLoc := foundation.NewLocaleWithLocaleIdentifier(locale)
			if nsLoc.ID == 0 {
				initErr = fmt.Errorf("%w: %q", ErrUnsupportedLocale, locale)
				return
			}
			rec = speech.NewSpeechRecognizerWithLocale(nsLoc)
			nsLoc.Release()
		}
		if rec.ID == 0 {
			initErr = fmt.Errorf("%w: %q", ErrUnsupportedLocale, locale)
			return
		}

		// Deliver recognition callbacks on a background NSOperationQueue so headless
		// Go CLI processes do not need an AppKit main run loop.
		queue = foundation.NewOperationQueue()
		if queue.ID != 0 {
			rec.SetQueue(queue)
		}
		rec.SetDefaultTaskHint(cfg.TaskHint.toSF())

		if loc := rec.Locale(); loc.ID != 0 {
			if id := loc.LocaleIdentifier(); id != "" {
				resolved = id
			}
		}
	})
	if initErr != nil {
		return nil, initErr
	}

	return &Recognizer{
		rec:    rec,
		queue:  queue,
		locale: resolved,
		opts:   cfg,
	}, nil
}

// Locale returns the resolved locale identifier of r.
func (r *Recognizer) Locale() string {
	if r == nil {
		return ""
	}
	return r.locale
}

// Options returns a copy of the recognizer's configuration.
func (r *Recognizer) Options() Options {
	if r == nil {
		return Options{}
	}
	out := r.opts
	if len(r.opts.ContextualStrings) > 0 {
		out.ContextualStrings = append([]string(nil), r.opts.ContextualStrings...)
	}
	return out
}

// Capabilities reports the current availability, on-device support, and TCC
// authorization status of r without prompting.
func (r *Recognizer) Capabilities() Capabilities {
	if r == nil {
		return Capabilities{}
	}
	r.mu.Lock()
	defer r.mu.Unlock()

	caps := Capabilities{
		Locale:           r.locale,
		AuthStatus:       AuthorizationStatus(),
		SupportedLocales: SupportedLocales(),
	}
	if !r.closed && r.rec.ID != 0 {
		caps.Available = r.rec.IsAvailable()
		caps.SupportsOnDevice = r.rec.SupportsOnDeviceRecognition()
	}
	return caps
}

// Keep the recognizer alive if Close races with task creation.
func (r *Recognizer) retainRecognizer() (speech.SFSpeechRecognizer, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.checkReadyLocked(); err != nil {
		return speech.SFSpeechRecognizer{}, err
	}
	r.rec.Retain()
	return r.rec, nil
}

func (r *Recognizer) checkReadyLocked() error {
	if r.closed || r.rec.ID == 0 {
		return ErrClosed
	}
	if status := AuthorizationStatus(); status != AuthAuthorized {
		return fmt.Errorf("%w: status=%s", ErrNotAuthorized, status)
	}
	if !r.rec.IsAvailable() {
		return fmt.Errorf("%w: locale=%s", ErrUnavailable, r.locale)
	}
	if r.opts.RequiresOnDevice && !r.rec.SupportsOnDeviceRecognition() {
		return fmt.Errorf("%w: locale=%s", ErrOnDeviceUnsupported, r.locale)
	}
	return nil
}

func (r *Recognizer) configureRequest(req speech.ISFSpeechRecognitionRequest) {
	req.SetRequiresOnDeviceRecognition(r.opts.RequiresOnDevice)
	req.SetShouldReportPartialResults(r.opts.PartialResults)
	req.SetAddsPunctuation(r.opts.AddsPunctuation)
	req.SetTaskHint(r.opts.TaskHint.toSF())
	if len(r.opts.ContextualStrings) > 0 {
		req.SetContextualStrings(r.opts.ContextualStrings)
	}
}

// TranscribeFile transcribes an audio file (WAV, AIFF, CAF, M4A) using
// [speech.SFSpeechURLRecognitionRequest] and returns the final
// [TranscriptEvent].
func (r *Recognizer) TranscribeFile(ctx context.Context, audioPath string) (TranscriptEvent, error) {
	if r == nil {
		return TranscriptEvent{}, ErrClosed
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if audioPath == "" {
		return TranscriptEvent{}, fmt.Errorf("ondeviceasr: empty audio path")
	}
	absPath, err := filepath.Abs(audioPath)
	if err != nil {
		return TranscriptEvent{}, fmt.Errorf("ondeviceasr: resolve path %q: %w", audioPath, err)
	}
	if _, err := os.Stat(absPath); err != nil {
		return TranscriptEvent{}, fmt.Errorf("ondeviceasr: stat audio file: %w", err)
	}

	rec, err := r.retainRecognizer()
	if err != nil {
		return TranscriptEvent{}, err
	}
	defer rec.Release()

	start := time.Now()
	done := make(chan TranscriptEvent, 1)
	var finished atomic.Bool
	var (
		task     speech.SFSpeechRecognitionTask
		setupErr error
	)

	withAutoreleasePool(func() {
		fileURL := foundation.NewURLFileURLWithPath(absPath)
		if fileURL.ID == 0 {
			setupErr = fmt.Errorf("ondeviceasr: invalid file URL for %q", absPath)
			return
		}
		defer fileURL.Release()

		req := speech.NewSpeechURLRecognitionRequestWithURL(fileURL)
		if req.ID == 0 {
			setupErr = fmt.Errorf("ondeviceasr: failed to create SFSpeechURLRecognitionRequest")
			return
		}
		defer req.Release()

		r.configureRequest(req)
		req.SetShouldReportPartialResults(false)

		t := rec.RecognitionTaskWithRequestResultHandler(req, func(res *speech.SFSpeechRecognitionResult, err error) {
			if res != nil && res.ID != 0 {
				defer res.Release()
			}
			if err != nil {
				if finished.CompareAndSwap(false, true) {
					done <- TranscriptEvent{Latency: time.Since(start), Err: err}
				}
				return
			}
			if res == nil || res.ID == 0 {
				return
			}
			ev := eventFromResult(res, time.Since(start))
			if ev.Final && finished.CompareAndSwap(false, true) {
				done <- ev
			}
		})
		if t == nil || t.GetID() == 0 {
			setupErr = fmt.Errorf("ondeviceasr: failed to start file recognition task")
			return
		}
		task = speech.SFSpeechRecognitionTaskFromID(t.GetID())
		task.Retain()
	})
	if setupErr != nil {
		return TranscriptEvent{}, setupErr
	}
	defer task.Release()

	select {
	case ev := <-done:
		if ev.Err != nil {
			return TranscriptEvent{}, fmt.Errorf("ondeviceasr: transcribe file: %w", ev.Err)
		}
		return ev, nil
	case <-ctx.Done():
		task.Cancel()
		return TranscriptEvent{}, ctx.Err()
	}
}

type audioRequest interface {
	AppendAudioPCMBuffer(avfaudio.AVAudioPCMBuffer)
	EndAudio()
	Release()
}

type recognitionTask interface {
	Retain()
	Cancel()
	Release()
}

// Session represents an active streaming speech recognition task backed by
// [speech.SFSpeechAudioBufferRecognitionRequest].
//
// Call [Session.WriteFloat32] or [Session.WritePCMBuffer] to append audio, read
// partial and final results from [Session.Events], call [Session.EndAudio] when
// input finishes, and always call [Session.Close] to release resources.
type Session struct {
	sampleRate float64
	events     chan TranscriptEvent
	cancel     context.CancelFunc

	// input serializes native calls, which may trigger callbacks that take mu.
	input      sync.Mutex
	req        audioRequest
	task       recognitionTask
	audioEnded bool
	closed     bool

	mu           sync.Mutex
	firstAudioAt time.Time
	eventsClosed bool
}

// StartStream begins a live streaming recognition [Session] expecting mono
// float32 PCM audio at sampleRate Hz (for example 16000, 24000, or 48000).
func (r *Recognizer) StartStream(ctx context.Context, sampleRate float64) (*Session, error) {
	if r == nil {
		return nil, ErrClosed
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if sampleRate <= 0 {
		return nil, fmt.Errorf("ondeviceasr: invalid stream sample rate %g", sampleRate)
	}

	rec, err := r.retainRecognizer()
	if err != nil {
		return nil, err
	}
	defer rec.Release()

	req := speech.NewSFSpeechAudioBufferRecognitionRequest()
	if req.ID == 0 {
		return nil, fmt.Errorf("ondeviceasr: failed to create SFSpeechAudioBufferRecognitionRequest")
	}
	r.configureRequest(req)

	streamCtx, cancel := context.WithCancel(ctx)
	s := &Session{
		sampleRate: sampleRate,
		req:        req,
		events:     make(chan TranscriptEvent, 32),
		cancel:     cancel,
	}

	task := rec.RecognitionTaskWithRequestResultHandler(req, func(res *speech.SFSpeechRecognitionResult, err error) {
		if res != nil && res.ID != 0 {
			defer res.Release()
		}
		s.handleCallback(res, err)
	})
	if task == nil || task.GetID() == 0 {
		cancel()
		req.Release()
		return nil, fmt.Errorf("ondeviceasr: failed to start streaming recognition task")
	}
	s.setTask(speech.SFSpeechRecognitionTaskFromID(task.GetID()))

	go func() {
		<-streamCtx.Done()
		_ = s.Close()
	}()

	return s, nil
}

// setTask takes ownership of a borrowed task before publishing the session.
func (s *Session) setTask(task recognitionTask) {
	task.Retain()
	s.task = task
}

func (s *Session) handleCallback(res *speech.SFSpeechRecognitionResult, err error) {
	s.mu.Lock()
	if s.eventsClosed {
		s.mu.Unlock()
		return
	}
	var lat time.Duration
	if !s.firstAudioAt.IsZero() {
		lat = time.Since(s.firstAudioAt)
	}
	s.mu.Unlock()

	if err != nil {
		s.emit(TranscriptEvent{Latency: lat, Err: err}, true)
		return
	}
	if res == nil || res.ID == 0 {
		return
	}
	ev := eventFromResult(res, lat)
	s.emit(ev, ev.Final)
}

func (s *Session) emit(ev TranscriptEvent, closeAfter bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.eventsClosed {
		return
	}
	select {
	case s.events <- ev:
	default:
		// Drop oldest unconsumed partial event so callbacks never block GCD.
		select {
		case <-s.events:
		default:
		}
		select {
		case s.events <- ev:
		default:
		}
	}
	if closeAfter {
		s.eventsClosed = true
		close(s.events)
	}
}

// WriteFloat32 converts mono float32 PCM samples to an [avfaudio.AVAudioPCMBuffer]
// at the session's sample rate and appends it to the recognition request.
func (s *Session) WriteFloat32(samples []float32) error {
	if s == nil {
		return ErrClosed
	}
	buf, err := PCMBufferFromFloat32(samples, s.sampleRate)
	if err != nil {
		return err
	}
	defer buf.Release()
	return s.WritePCMBuffer(buf)
}

// WritePCMBuffer appends a pre-built [avfaudio.AVAudioPCMBuffer] directly to
// the underlying [speech.SFSpeechAudioBufferRecognitionRequest].
func (s *Session) WritePCMBuffer(buf avfaudio.AVAudioPCMBuffer) error {
	if s == nil {
		return ErrClosed
	}
	if buf.ID == 0 {
		return fmt.Errorf("ondeviceasr: nil AVAudioPCMBuffer")
	}

	s.input.Lock()
	defer s.input.Unlock()
	if s.closed || s.audioEnded {
		return ErrClosed
	}
	s.mu.Lock()
	if s.firstAudioAt.IsZero() {
		s.firstAudioAt = time.Now()
	}
	s.mu.Unlock()

	s.req.AppendAudioPCMBuffer(buf)
	return nil
}

// EndAudio signals that no more audio will be written to the session so the
// recognizer can emit a final [TranscriptEvent]. EndAudio is idempotent.
func (s *Session) EndAudio() error {
	if s == nil {
		return ErrClosed
	}
	s.input.Lock()
	defer s.input.Unlock()
	if s.closed || s.audioEnded {
		return nil
	}
	s.audioEnded = true
	if s.req != nil {
		s.req.EndAudio()
	}
	return nil
}

// Events returns the channel of partial and final [TranscriptEvent] updates.
// The channel closes once a final result, error, or [Session.Close] completes.
func (s *Session) Events() <-chan TranscriptEvent {
	if s == nil {
		ch := make(chan TranscriptEvent)
		close(ch)
		return ch
	}
	return s.events
}

// Close ends audio input, cancels the recognition task if still active, and
// releases Objective-C resources. Close is idempotent.
func (s *Session) Close() error {
	if s == nil {
		return nil
	}
	s.input.Lock()
	defer s.input.Unlock()
	if s.closed {
		return nil
	}
	s.closed = true
	s.mu.Lock()
	if !s.eventsClosed {
		s.eventsClosed = true
		close(s.events)
	}
	s.mu.Unlock()

	if s.cancel != nil {
		s.cancel()
	}
	if !s.audioEnded && s.req != nil {
		s.req.EndAudio()
	}
	if s.task != nil {
		s.task.Cancel()
		s.task.Release()
	}
	if s.req != nil {
		s.req.Release()
	}
	return nil
}

// Close releases the underlying [speech.SFSpeechRecognizer] and queue.
func (r *Recognizer) Close() error {
	if r == nil {
		return nil
	}
	r.mu.Lock()
	if r.closed {
		r.mu.Unlock()
		return nil
	}
	r.closed = true
	rec := r.rec
	queue := r.queue
	r.rec = speech.SFSpeechRecognizer{}
	r.queue = foundation.OperationQueue{}
	r.mu.Unlock()

	if rec.ID != 0 {
		rec.Release()
	}
	if queue.ID != 0 {
		queue.Release()
	}
	return nil
}

func eventFromResult(res *speech.SFSpeechRecognitionResult, latency time.Duration) TranscriptEvent {
	ev := TranscriptEvent{
		Final:   res.IsFinal(),
		Latency: latency,
	}
	best := res.BestTranscription()
	if best == nil || best.GetID() == 0 {
		return ev
	}
	ev.Text = best.FormattedString()
	sfSegs := best.Segments()
	if len(sfSegs) > 0 {
		ev.Segments = make([]Segment, 0, len(sfSegs))
		for _, seg := range sfSegs {
			if seg.ID == 0 {
				continue
			}
			ev.Segments = append(ev.Segments, Segment{
				Text:         seg.Substring(),
				Confidence:   seg.Confidence(),
				Timestamp:    time.Duration(float64(seg.Timestamp()) * float64(time.Second)),
				Duration:     time.Duration(float64(seg.Duration()) * float64(time.Second)),
				Alternatives: seg.AlternativeSubstrings(),
			})
		}
	}
	return ev
}
