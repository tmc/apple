//go:build darwin

package ondeviceasr

import (
	"context"
	"errors"
	"math"
	"path/filepath"
	"testing"
	"time"

	"github.com/tmc/apple/speech"
	"github.com/tmc/apple/x/duplexaudio"
)

func TestProbeNoHang(t *testing.T) {
	done := make(chan Capabilities, 1)
	go func() {
		done <- Probe("en-US")
	}()

	select {
	case caps := <-done:
		t.Logf("Probe(en-US): locale=%q available=%v supports_on_device=%v auth=%s native_rate=%.0f supported_locales=%d",
			caps.Locale, caps.Available, caps.SupportsOnDevice, caps.AuthStatus, caps.NativeSampleRate, len(caps.SupportedLocales))
		if caps.Locale == "" {
			t.Fatal("expected non-empty resolved locale")
		}
		if len(caps.SupportedLocales) == 0 {
			t.Fatal("expected non-empty SupportedLocales on macOS")
		}
		switch caps.AuthStatus {
		case AuthNotDetermined, AuthDenied, AuthRestricted, AuthAuthorized:
		default:
			t.Fatalf("unexpected AuthStatus: %v", caps.AuthStatus)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Probe hung (possible TCC modal prompt)")
	}
}

func TestPCMBufferRoundTripAndAppend(t *testing.T) {
	const rate = 16000.0
	samples := make([]float32, 320)
	for i := range samples {
		samples[i] = float32(0.5 * math.Sin(2*math.Pi*440*float64(i)/rate))
	}

	buf, err := PCMBufferFromFloat32(samples, rate)
	if err != nil {
		t.Fatalf("PCMBufferFromFloat32: %v", err)
	}
	defer buf.Release()

	got, gotRate, err := Float32FromPCMBuffer(buf)
	if err != nil {
		t.Fatalf("Float32FromPCMBuffer: %v", err)
	}
	if gotRate != rate {
		t.Fatalf("sampleRate = %v, want %v", gotRate, rate)
	}
	if len(got) != len(samples) {
		t.Fatalf("len = %d, want %d", len(got), len(samples))
	}
	for i := range samples {
		if diff := math.Abs(float64(got[i] - samples[i])); diff > 1e-6 {
			t.Fatalf("sample[%d] = %v, want %v", i, got[i], samples[i])
		}
	}

	// Verify appending the AVAudioPCMBuffer to SFSpeechAudioBufferRecognitionRequest
	// works cleanly without requiring TCC authorization.
	req := speech.NewSFSpeechAudioBufferRecognitionRequest()
	if req.ID == 0 {
		t.Fatal("NewSFSpeechAudioBufferRecognitionRequest returned nil")
	}
	defer req.Release()
	req.SetRequiresOnDeviceRecognition(true)
	req.AppendAudioPCMBuffer(buf)
	req.EndAudio()
}

func TestPCMBufferErrors(t *testing.T) {
	if _, err := PCMBufferFromFloat32(nil, 16000); !errors.Is(err, ErrEmptyAudio) {
		t.Fatalf("empty samples err = %v, want ErrEmptyAudio", err)
	}
	if _, err := PCMBufferFromFloat32([]float32{0.1}, 0); err == nil {
		t.Fatal("expected error for zero sample rate")
	}
}

func TestWAVRoundTrip(t *testing.T) {
	tests := []struct {
		name    string
		rate    int
		samples []float32
	}{
		{
			name:    "ramp",
			rate:    16000,
			samples: []float32{-1.0, -0.5, 0.0, 0.25, 0.5, 0.99},
		},
		{
			name:    "clamping",
			rate:    24000,
			samples: []float32{-2.0, 2.0, 0.125, -0.125},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), tc.name+".wav")
			if err := WritePCM16WAV(path, tc.rate, tc.samples); err != nil {
				t.Fatalf("WritePCM16WAV: %v", err)
			}
			got, gotRate, err := ReadPCM16WAV(path)
			if err != nil {
				t.Fatalf("ReadPCM16WAV: %v", err)
			}
			if gotRate != tc.rate {
				t.Fatalf("rate = %d, want %d", gotRate, tc.rate)
			}
			if len(got) != len(tc.samples) {
				t.Fatalf("len = %d, want %d", len(got), len(tc.samples))
			}
			for i, want := range tc.samples {
				if want > 1 {
					want = 1
				} else if want < -1 {
					want = -1
				}
				if diff := math.Abs(float64(got[i] - want)); diff > 1e-3 {
					t.Fatalf("sample[%d] = %v, want ~%v (diff=%v)", i, got[i], want, diff)
				}
			}
		})
	}
}

func TestResampleLinear(t *testing.T) {
	// 24 kHz -> 16 kHz (240 samples -> 160 samples)
	in := make([]float32, 240)
	for i := range in {
		in[i] = float32(math.Sin(2 * math.Pi * 200 * float64(i) / 24000))
	}
	out := ResampleLinear(in, 24000, 16000)
	if len(out) != 160 {
		t.Fatalf("len(out) = %d, want 160", len(out))
	}
	if RMS(out) < 0.5 {
		t.Fatalf("unexpectedly low RMS after resample: %v", RMS(out))
	}
}

func TestRecognizerLifecycleAndAuthGate(t *testing.T) {
	opts := DefaultOptions()
	opts.ContextualStrings = []string{"stop", "cancel", "Antigravity"}
	rec, err := NewRecognizer("en-US", &opts)
	if err != nil {
		t.Fatalf("NewRecognizer(en-US): %v", err)
	}
	defer rec.Close()

	if rec.Locale() == "" {
		t.Fatal("expected non-empty locale")
	}
	caps := rec.Capabilities()
	t.Logf("Recognizer capabilities: locale=%s available=%v on_device=%v auth=%s",
		caps.Locale, caps.Available, caps.SupportsOnDevice, caps.AuthStatus)

	wavPath := filepath.Join(t.TempDir(), "tone.wav")
	tone := make([]float32, 1600)
	for i := range tone {
		tone[i] = float32(0.2 * math.Sin(2*math.Pi*440*float64(i)/16000))
	}
	if err := WritePCM16WAV(wavPath, 16000, tone); err != nil {
		t.Fatalf("WritePCM16WAV: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	if caps.AuthStatus != AuthAuthorized {
		// Must fail fast with ErrNotAuthorized and never hang on a TCC prompt.
		if _, err := rec.TranscribeFile(ctx, wavPath); !errors.Is(err, ErrNotAuthorized) {
			t.Fatalf("TranscribeFile err = %v, want ErrNotAuthorized", err)
		}
		if _, err := rec.StartStream(ctx, 16000); !errors.Is(err, ErrNotAuthorized) {
			t.Fatalf("StartStream err = %v, want ErrNotAuthorized", err)
		}
	} else {
		// Authorized host: verify StartStream opens and closes cleanly.
		sess, err := rec.StartStream(ctx, 16000)
		if err != nil {
			t.Fatalf("StartStream: %v", err)
		}
		if err := sess.WriteFloat32(tone); err != nil {
			t.Fatalf("WriteFloat32: %v", err)
		}
		if err := sess.EndAudio(); err != nil {
			t.Fatalf("EndAudio: %v", err)
		}
		if err := sess.Close(); err != nil {
			t.Fatalf("Session.Close: %v", err)
		}
	}
}

func TestBargeInControllerKeywordAndEnergy(t *testing.T) {
	eng, err := duplexaudio.NewEngine(duplexaudio.Config{
		SampleRate:   16000,
		Channels:     1,
		FrameSize:    128,
		Mode:         duplexaudio.ModeLoopback,
		LoopbackEcho: true,
	})
	if err != nil {
		t.Fatalf("duplexaudio.NewEngine: %v", err)
	}
	defer eng.Close()

	ctrl := NewBargeInController(eng, BargeInConfig{
		Keywords:        []string{"stop", "hold on"},
		EnergyThreshold: 0.25,
		Cooldown:        5 * time.Millisecond,
	})

	// Non-matching word ("stopwatch" should not match "stop" due to word boundary).
	eng.WritePlayback([]float32{0.5, 0.5, 0.5, 0.5})
	if _, ok := ctrl.HandleTranscript(TranscriptEvent{Text: "check the stopwatch"}); ok {
		t.Fatal("expected word-boundary non-match for stopwatch")
	}
	if eng.PlaybackRing().Available() != 4 {
		t.Fatalf("playback should remain queued, got %d", eng.PlaybackRing().Available())
	}

	// Matching keyword flushes playback immediately.
	ev, ok := ctrl.HandleTranscript(TranscriptEvent{Text: "hey, HOLD ON please"})
	if !ok {
		t.Fatal("expected keyword match for 'hold on'")
	}
	if ev.Reason != "keyword" || ev.Keyword != "hold on" {
		t.Fatalf("unexpected BargeInEvent: %+v", ev)
	}
	if eng.PlaybackRing().Available() != 0 {
		t.Fatalf("expected 0 queued samples after barge-in, got %d", eng.PlaybackRing().Available())
	}

	// Wait past cooldown, then test energy barge-in.
	time.Sleep(10 * time.Millisecond)
	eng.WritePlayback([]float32{0.5, 0.5, 0.5, 0.5})
	loud := []float32{0.4, -0.4, 0.4, -0.4}
	ev, ok = ctrl.HandleAudio(loud)
	if !ok {
		t.Fatal("expected energy barge-in trigger")
	}
	if ev.Reason != "energy" || ev.RMS < 0.25 {
		t.Fatalf("unexpected energy event: %+v", ev)
	}
	if ctrl.TriggerCount() != 2 {
		t.Fatalf("TriggerCount = %d, want 2", ctrl.TriggerCount())
	}
}
