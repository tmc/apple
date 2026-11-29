//go:build darwin

package main

import (
	"bytes"
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tmc/apple/x/ondeviceasr"
)

func TestDemoRun(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	var buf bytes.Buffer
	cfg := config{
		locale:   "en-US",
		demo:     true,
		phrase:   "Testing on device speech recognition. Please stop now.",
		keywords: []string{"stop", "cancel", "hold on"},
		timeout:  20 * time.Second,
	}
	if err := run(ctx, cfg, &buf); err != nil {
		t.Fatalf("run(demo): %v\noutput:\n%s", err, buf.String())
	}

	out := buf.String()
	t.Logf("demo output:\n%s", out)

	for _, want := range []string{
		"== Host Probe ==",
		"speech.locale",
		"speech.supports_on_device",
		"speech.auth_status",
		"== Audio Fixture ==",
		"== Duplex Engine Stats ==",
		"barge_ins=",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("demo output missing %q", want)
		}
	}
}

func TestSynthesizeSpeechWAV(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	wavPath := filepath.Join(t.TempDir(), "test.wav")
	source, err := synthesizeSpeechWAV(ctx, wavPath, "Hello from Go", 16000)
	if err != nil {
		t.Fatalf("synthesizeSpeechWAV: %v", err)
	}
	samples, rate, err := ondeviceasr.ReadPCM16WAV(wavPath)
	if err != nil {
		t.Fatalf("ReadPCM16WAV: %v", err)
	}
	if rate != 16000 {
		t.Fatalf("rate = %d, want 16000", rate)
	}
	if len(samples) == 0 {
		t.Fatal("expected non-empty synthesized audio")
	}
	t.Logf("synthesized via %s: %d samples, rms=%.4f", source, len(samples), ondeviceasr.RMS(samples))
}
