//go:build darwin

package ondeviceasr

import (
	"context"
	"errors"
	"math"
	"testing"

	"github.com/tmc/apple/x/duplexaudio"
)

func TestFeedCaptureCancellation(t *testing.T) {
	eng, err := duplexaudio.NewEngine(duplexaudio.Config{Mode: duplexaudio.ModeLoopback})
	if err != nil {
		t.Fatal(err)
	}
	defer eng.Close()
	ctrl := NewBargeInController(eng, BargeInConfig{})
	eng.RenderSlice(nil, []float32{1, 2, 3})
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	var calls int
	err = ctrl.FeedCapture(ctx, 1, nil, func([]float32) error {
		calls++
		cancel()
		return nil
	})
	if !errors.Is(err, context.Canceled) || calls != 1 || eng.CaptureRing().Available() != 2 {
		t.Fatalf("calls = %d, queued = %d, err = %v", calls, eng.CaptureRing().Available(), err)
	}
}

func TestKeywordBoundaries(t *testing.T) {
	for _, tc := range []struct {
		text, word string
		want       bool
	}{
		{"arrêter", "arrêt", false},
		{"préstop", "stop", false},
		{"stopé", "stop", false},
		{"stop\u0301", "stop", false},
		{"постой", "стой", false},
		{"постой, стой!", "стой", true},
		{"«arrêt»", "arrêt", true},
	} {
		if got := containsWordOrPhrase(tc.text, tc.word); got != tc.want {
			t.Errorf("%q in %q = %v", tc.word, tc.text, got)
		}
	}
}

func TestInvalidEnergy(t *testing.T) {
	eng, err := duplexaudio.NewEngine(duplexaudio.Config{Mode: duplexaudio.ModeLoopback})
	if err != nil {
		t.Fatal(err)
	}
	defer eng.Close()
	for _, sample := range []float32{float32(math.NaN()), float32(math.Inf(1))} {
		ctrl := NewBargeInController(eng, BargeInConfig{EnergyThreshold: 0.5})
		if _, ok := ctrl.HandleAudio([]float32{sample}); ok {
			t.Errorf("%v interrupted playback", sample)
		}
	}
}
