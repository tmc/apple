//go:build darwin

package ondeviceasr

import (
	"context"
	"math"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/tmc/apple/x/duplexaudio"
)

// BargeInConfig configures voice-driven barge-in cancellation on a
// [duplexaudio.Engine].
type BargeInConfig struct {
	// Keywords are case-insensitive command phrases (for example "stop",
	// "cancel", "wait") that immediately flush playback when matched in a
	// partial or final TranscriptEvent.
	Keywords []string
	// EnergyThreshold is an optional RMS amplitude threshold in [0, 1] for
	// immediate voice-activity barge-in before ASR produces a partial word.
	// A zero or negative value disables energy-based barge-in.
	EnergyThreshold float32
	// Cooldown is the minimum time between consecutive barge-in triggers.
	// Defaults to 250ms when <= 0.
	Cooldown time.Duration
}

// BargeInEvent describes a triggered playback flush-to-silence event.
type BargeInEvent struct {
	// Reason is "keyword" or "energy".
	Reason       string
	Keyword      string
	Transcript   string
	FlushLatency time.Duration
	RMS          float32
}

// BargeInController connects streaming [TranscriptEvent] updates and captured
// float32 audio chunks to [duplexaudio.Engine.BargeIn].
//
// The zero value is not usable; create one with [NewBargeInController].
type BargeInController struct {
	eng      *duplexaudio.Engine
	keywords []string
	energy   float32
	cooldown time.Duration

	mu          sync.Mutex
	lastTrigger time.Time
	triggers    uint64
}

// NewBargeInController constructs a [BargeInController] wired to eng.
func NewBargeInController(eng *duplexaudio.Engine, cfg BargeInConfig) *BargeInController {
	cd := cfg.Cooldown
	if cd <= 0 {
		cd = 250 * time.Millisecond
	}
	kws := make([]string, 0, len(cfg.Keywords))
	for _, kw := range cfg.Keywords {
		kw = strings.ToLower(strings.TrimSpace(kw))
		if kw != "" {
			kws = append(kws, kw)
		}
	}
	return &BargeInController{
		eng:      eng,
		keywords: kws,
		energy:   cfg.EnergyThreshold,
		cooldown: cd,
	}
}

// HandleTranscript inspects ev.Text for any configured barge-in keyword. When a
// keyword matches (and the cooldown has elapsed), it invokes
// [duplexaudio.Engine.BargeIn] and returns the resulting [BargeInEvent].
func (c *BargeInController) HandleTranscript(ev TranscriptEvent) (BargeInEvent, bool) {
	if c == nil || c.eng == nil || ev.Text == "" || len(c.keywords) == 0 {
		return BargeInEvent{}, false
	}
	lower := strings.ToLower(ev.Text)
	matched := ""
	for _, kw := range c.keywords {
		if containsWordOrPhrase(lower, kw) {
			matched = kw
			break
		}
	}
	if matched == "" {
		return BargeInEvent{}, false
	}

	if !c.allowTrigger() {
		return BargeInEvent{}, false
	}
	lat := c.eng.BargeIn()
	return BargeInEvent{
		Reason:       "keyword",
		Keyword:      matched,
		Transcript:   ev.Text,
		FlushLatency: lat,
	}, true
}

// HandleAudio evaluates the RMS energy of samples and triggers
// [duplexaudio.Engine.BargeIn] when [BargeInConfig.EnergyThreshold] is met.
func (c *BargeInController) HandleAudio(samples []float32) (BargeInEvent, bool) {
	if c == nil || c.eng == nil || c.energy <= 0 || len(samples) == 0 {
		return BargeInEvent{}, false
	}
	rms := RMS(samples)
	if !(rms >= c.energy) || math.IsInf(float64(rms), 0) {
		return BargeInEvent{}, false
	}
	if !c.allowTrigger() {
		return BargeInEvent{}, false
	}
	lat := c.eng.BargeIn()
	return BargeInEvent{
		Reason:       "energy",
		FlushLatency: lat,
		RMS:          rms,
	}, true
}

// TriggerCount returns the total number of barge-in flushes triggered by c.
func (c *BargeInController) TriggerCount() uint64 {
	if c == nil {
		return 0
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.triggers
}

// FeedCapture drains captured float32 chunks from the attached
// [duplexaudio.Engine] until ctx is cancelled, checking energy barge-in on each
// non-empty chunk and forwarding the chunk to dst (for example
// [Session.WriteFloat32]).
func (c *BargeInController) FeedCapture(ctx context.Context, chunkSize int, onBargeIn func(BargeInEvent), dst func([]float32) error) error {
	if c == nil || c.eng == nil {
		return ErrClosed
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if chunkSize <= 0 {
		chunkSize = 1024
	}
	buf := make([]float32, chunkSize)
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()

	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		n := c.eng.ReadCapture(buf)
		if n > 0 {
			chunk := buf[:n]
			if ev, ok := c.HandleAudio(chunk); ok && onBargeIn != nil {
				onBargeIn(ev)
			}
			if dst != nil {
				if err := dst(chunk); err != nil {
					return err
				}
			}
			continue
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}
}

func (c *BargeInController) allowTrigger() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	now := time.Now()
	if !c.lastTrigger.IsZero() && now.Sub(c.lastTrigger) < c.cooldown {
		return false
	}
	c.lastTrigger = now
	c.triggers++
	return true
}

// RMS returns the root-mean-square amplitude of samples.
func RMS(samples []float32) float32 {
	if len(samples) == 0 {
		return 0
	}
	var sum float64
	for _, s := range samples {
		v := float64(s)
		sum += v * v
	}
	return float32(math.Sqrt(sum / float64(len(samples))))
}

func containsWordOrPhrase(text, phrase string) bool {
	idx := 0
	for {
		pos := strings.Index(text[idx:], phrase)
		if pos < 0 {
			return false
		}
		start := idx + pos
		end := start + len(phrase)
		left, _ := utf8.DecodeLastRuneInString(text[:start])
		right, _ := utf8.DecodeRuneInString(text[end:])
		if !isWordRune(left) && !isWordRune(right) {
			return true
		}
		idx = start + 1
	}
}

func isWordRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsNumber(r) || unicode.IsMark(r)
}
