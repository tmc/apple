//go:build darwin

package ondeviceasr_test

import (
	"fmt"
	"path/filepath"
	"os"

	"github.com/tmc/apple/x/duplexaudio"
	"github.com/tmc/apple/x/ondeviceasr"
)

func Example() {
	caps := ondeviceasr.Probe("en-US")
	fmt.Printf("locale=%s supported_locales=%v\n", caps.Locale, len(caps.SupportedLocales) > 0)
	// Output:
	// locale=en-US supported_locales=true
}

func ExamplePCMBufferFromFloat32() {
	samples := []float32{0.0, 0.25, 0.5, -0.5}
	buf, err := ondeviceasr.PCMBufferFromFloat32(samples, 16000)
	if err != nil {
		panic(err)
	}
	defer buf.Release()

	got, rate, err := ondeviceasr.Float32FromPCMBuffer(buf)
	if err != nil {
		panic(err)
	}
	fmt.Printf("frames=%d rate=%.0f first=%.2f last=%.2f\n", len(got), rate, got[0], got[len(got)-1])
	// Output:
	// frames=4 rate=16000 first=0.00 last=-0.50
}

func ExampleWritePCM16WAV() {
	dir, err := os.MkdirTemp("", "ondeviceasr-example-*")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)

	wavPath := filepath.Join(dir, "clip.wav")
	in := []float32{0.0, 0.5, -0.5, 0.25}
	if err := ondeviceasr.WritePCM16WAV(wavPath, 16000, in); err != nil {
		panic(err)
	}
	out, rate, err := ondeviceasr.ReadPCM16WAV(wavPath)
	if err != nil {
		panic(err)
	}
	fmt.Printf("rate=%d frames=%d sample1=%.2f\n", rate, len(out), out[1])
	// Output:
	// rate=16000 frames=4 sample1=0.50
}

func ExampleBargeInController() {
	eng, err := duplexaudio.NewEngine(duplexaudio.Config{
		SampleRate: 16000,
		Channels:   1,
		FrameSize:  128,
		Mode:       duplexaudio.ModeLoopback,
	})
	if err != nil {
		panic(err)
	}
	defer eng.Close()

	eng.WritePlayback([]float32{0.5, 0.5, 0.5, 0.5})
	ctrl := ondeviceasr.NewBargeInController(eng, ondeviceasr.BargeInConfig{
		Keywords: []string{"stop", "cancel"},
	})

	ev, triggered := ctrl.HandleTranscript(ondeviceasr.TranscriptEvent{
		Text:  "please stop talking now",
		Final: false,
	})
	fmt.Printf("triggered=%v reason=%s keyword=%s queued_after=%d\n",
		triggered, ev.Reason, ev.Keyword, eng.PlaybackRing().Available())
	// Output:
	// triggered=true reason=keyword keyword=stop queued_after=0
}
