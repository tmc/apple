//go:build darwin

package duplexaudio_test

import (
	"fmt"

	"github.com/tmc/apple/x/duplexaudio"
)

func Example() {
	eng, err := duplexaudio.NewEngine(duplexaudio.Config{
		SampleRate:   24000,
		Channels:     1,
		FrameSize:    128,
		Mode:         duplexaudio.ModeLoopback,
		LoopbackEcho: true,
	})
	if err != nil {
		panic(err)
	}
	defer eng.Close()

	// Write a 4-sample playback burst and render one slice.
	eng.WritePlayback([]float32{0.25, 0.5, -0.25, -0.5})
	out := make([]float32, 4)
	eng.RenderSlice(out, nil)

	capBuf := make([]float32, 4)
	n := eng.ReadCapture(capBuf)
	fmt.Printf("captured=%d first=%.2f\n", n, capBuf[0])

	// Queue more audio, then trigger instant barge-in flush.
	eng.WritePlayback([]float32{1.0, 1.0, 1.0, 1.0})
	_ = eng.BargeIn()
	eng.RenderSlice(out, nil)
	fmt.Printf("after barge-in: %.1f %.1f\n", out[0], out[1])
	// Output:
	// captured=4 first=0.25
	// after barge-in: 0.0 0.0
}

func ExampleRingBuffer() {
	rb := duplexaudio.NewRingBuffer(8)
	rb.Write([]float32{0.1, 0.2, 0.3, 0.4})
	fmt.Println("available:", rb.Available())

	dropped := rb.Flush()
	fmt.Println("dropped:", dropped, "available:", rb.Available())

	dst := make([]float32, 2)
	n := rb.Read(dst)
	fmt.Printf("read=%d silence=%.1f,%.1f\n", n, dst[0], dst[1])
	// Output:
	// available: 4
	// dropped: 4 available: 0
	// read=0 silence=0.0,0.0
}

func ExampleProbe() {
	caps := duplexaudio.Probe()
	fmt.Printf("voice_processing_io=%v workgroup=%v\n",
		caps.VoiceProcessingIOAvailable, caps.WorkgroupAvailable)
	// Output:
	// voice_processing_io=true workgroup=true
}
