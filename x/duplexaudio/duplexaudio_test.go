//go:build darwin

package duplexaudio_test

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sync"
	"testing"
	"time"

	"github.com/tmc/apple/x/duplexaudio"
)

func TestRingBufferBasicAndWrapAround(t *testing.T) {
	rb := duplexaudio.NewRingBuffer(6) // rounds up to 8
	if got := rb.Capacity(); got != 8 {
		t.Fatalf("Capacity() = %d, want 8", got)
	}

	in := []float32{1, 2, 3, 4, 5}
	if n := rb.Write(in); n != 5 {
		t.Fatalf("Write() = %d, want 5", n)
	}
	if got := rb.Available(); got != 5 {
		t.Fatalf("Available() = %d, want 5", got)
	}

	out := make([]float32, 3)
	if n := rb.Read(out); n != 3 {
		t.Fatalf("Read() = %d, want 3", n)
	}
	for i, want := range []float32{1, 2, 3} {
		if out[i] != want {
			t.Fatalf("out[%d] = %v, want %v", i, out[i], want)
		}
	}

	// Wrap around the end of the 8-element backing slice.
	in2 := []float32{6, 7, 8, 9, 10, 11}
	if n := rb.Write(in2); n != 6 {
		t.Fatalf("Write wrap = %d, want 6", n)
	}
	if rb.Overruns() != 0 {
		t.Fatalf("Overruns() = %d, want 0", rb.Overruns())
	}

	all := make([]float32, 8)
	if n := rb.Read(all); n != 8 {
		t.Fatalf("Read wrap = %d, want 8", n)
	}
	for i, want := range []float32{4, 5, 6, 7, 8, 9, 10, 11} {
		if all[i] != want {
			t.Fatalf("all[%d] = %v, want %v", i, all[i], want)
		}
	}
}

func TestRingBufferOverrunUnderrunAndFlush(t *testing.T) {
	rb := duplexaudio.NewRingBuffer(4)
	if n := rb.Write([]float32{1, 2, 3, 4, 5, 6}); n != 4 {
		t.Fatalf("Write overflow = %d, want 4", n)
	}
	if rb.Overruns() != 1 {
		t.Fatalf("Overruns() = %d, want 1", rb.Overruns())
	}

	dropped := rb.Flush()
	if dropped != 4 {
		t.Fatalf("Flush() = %d, want 4", dropped)
	}
	if rb.Available() != 0 {
		t.Fatalf("Available() after Flush = %d, want 0", rb.Available())
	}
	if rb.Flushes() != 1 {
		t.Fatalf("Flushes() = %d, want 1", rb.Flushes())
	}

	dst := []float32{9, 9, 9, 9}
	if n := rb.Read(dst); n != 0 {
		t.Fatalf("Read after Flush = %d, want 0", n)
	}
	for i, v := range dst {
		if v != 0 {
			t.Fatalf("dst[%d] = %v after Flush, want 0", i, v)
		}
	}
	// Intentional flush does not count as an underrun.
	if rb.Underruns() != 0 {
		t.Fatalf("Underruns() after Flush = %d, want 0", rb.Underruns())
	}

	// Subsequent empty read does count as an underrun.
	if n := rb.Read(dst); n != 0 {
		t.Fatalf("Read empty = %d, want 0", n)
	}
	if rb.Underruns() != 1 {
		t.Fatalf("Underruns() = %d, want 1", rb.Underruns())
	}
}

func TestRingBufferZeroAllocs(t *testing.T) {
	rb := duplexaudio.NewRingBuffer(1024)
	src := make([]float32, 128)
	dst := make([]float32, 128)
	for i := range src {
		src[i] = float32(i) * 0.001
	}

	if allocs := testing.AllocsPerRun(1000, func() {
		rb.Write(src)
		rb.Read(dst)
	}); allocs != 0 {
		t.Fatalf("Write+Read allocs = %.1f, want 0", allocs)
	}

	if allocs := testing.AllocsPerRun(1000, func() {
		rb.Write(src)
		rb.Flush()
		rb.Read(dst)
	}); allocs != 0 {
		t.Fatalf("Write+Flush+Read allocs = %.1f, want 0", allocs)
	}
}

func TestRingBufferConcurrentSPSC(t *testing.T) {
	const total = 100000
	rb := duplexaudio.NewRingBuffer(2048)

	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		chunk := make([]float32, 64)
		sent := 0
		for sent < total {
			n := len(chunk)
			if sent+n > total {
				n = total - sent
			}
			for i := 0; i < n; i++ {
				chunk[i] = float32(sent + i)
			}
			for off := 0; off < n; {
				w := rb.Write(chunk[off:n])
				off += w
				if w == 0 {
					time.Sleep(10 * time.Microsecond)
				}
			}
			sent += n
		}
	}()

	go func() {
		defer wg.Done()
		buf := make([]float32, 64)
		got := 0
		for got < total {
			n := rb.Read(buf)
			for i := 0; i < n; i++ {
				want := float32(got + i)
				if buf[i] != want {
					t.Errorf("sample %d = %v, want %v", got+i, buf[i], want)
					return
				}
			}
			got += n
			if n == 0 {
				time.Sleep(10 * time.Microsecond)
			}
		}
	}()

	wg.Wait()
}

func TestProbe(t *testing.T) {
	caps := duplexaudio.Probe()
	t.Logf("devices=%d defaultIn=%d defaultOut=%d mic=%s vpio=%v avio=%v systap=%v activeTaps=%d devWG=%v wg=%v maxThreads=%d",
		len(caps.Devices), caps.DefaultInputID, caps.DefaultOutputID,
		caps.MicPermission, caps.VoiceProcessingIOAvailable, caps.AVAudioVoiceProcessingAvailable,
		caps.SystemTapAvailable, caps.ActiveSystemTaps, caps.DeviceWorkgroupAvailable,
		caps.WorkgroupAvailable, caps.MaxParallelThreads)

	if !caps.VoiceProcessingIOAvailable {
		t.Error("expected VoiceProcessingIO AudioUnit to be available on macOS")
	}
	if !caps.WorkgroupAvailable {
		t.Error("expected x/workgroup to be available on macOS")
	}
}

func TestEngineLoopbackSampleRatesAndBargeIn(t *testing.T) {
	for _, rate := range []int{16000, 24000, 48000} {
		t.Run(fmt.Sprintf("%dHz", rate), func(t *testing.T) {
			eng, err := duplexaudio.NewEngine(duplexaudio.Config{
				SampleRate:   rate,
				Channels:     1,
				FrameSize:    128,
				Workgroup:    true,
				Mode:         duplexaudio.ModeLoopback,
				LoopbackEcho: true,
			})
			if err != nil {
				t.Fatalf("NewEngine(%d): %v", rate, err)
			}
			defer eng.Close()

			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			if err := eng.Start(ctx); err != nil {
				t.Fatalf("Start: %v", err)
			}

			// Feed a 440 Hz tone for ~40 ms.
			tone := make([]float32, 128)
			for i := range tone {
				tone[i] = float32(math.Sin(2 * math.Pi * 440 * float64(i) / float64(rate)))
			}
			for i := 0; i < 6; i++ {
				eng.WritePlayback(tone)
			}

			// Wait for at least one non-zero loopback capture frame.
			capBuf := make([]float32, 128)
			deadline := time.Now().Add(250 * time.Millisecond)
			gotEnergy := false
			for time.Now().Before(deadline) {
				if n := eng.ReadCapture(capBuf); n > 0 {
					for _, s := range capBuf[:n] {
						if s != 0 {
							gotEnergy = true
							break
						}
					}
					if gotEnergy {
						break
					}
				}
				time.Sleep(2 * time.Millisecond)
			}
			if !gotEnergy {
				t.Fatalf("expected non-zero loopback capture audio at %d Hz", rate)
			}

			// Queue more playback audio and trigger barge-in.
			for i := 0; i < 4; i++ {
				eng.WritePlayback(tone)
			}
			lat := eng.BargeIn()
			if lat <= 0 || lat > 250*time.Millisecond {
				t.Fatalf("BargeIn latency = %v, want (0, 250ms]", lat)
			}
			if eng.PlaybackRing().Available() != 0 {
				t.Fatalf("playback ring not empty after BargeIn: %d", eng.PlaybackRing().Available())
			}

			stats := eng.Stats()
			if stats.Mode != duplexaudio.ModeLoopback {
				t.Fatalf("Mode = %v, want loopback", stats.Mode)
			}
			if !stats.WorkgroupActive {
				t.Fatalf("expected WorkgroupActive = true")
			}
			if stats.BargeInCount != 1 {
				t.Fatalf("BargeInCount = %d, want 1", stats.BargeInCount)
			}
			t.Logf("rate=%dHz callbacks=%d bargeIn=%v underruns=%d",
				rate, stats.RenderCallbacks, lat, stats.PlaybackUnderruns)
		})
	}
}

func TestEngineInvalidConfig(t *testing.T) {
	if _, err := duplexaudio.NewEngine(duplexaudio.Config{SampleRate: 11025}); !errors.Is(err, duplexaudio.ErrInvalidConfig) {
		t.Fatalf("expected ErrInvalidConfig for 11025 Hz, got %v", err)
	}
	if _, err := duplexaudio.NewEngine(duplexaudio.Config{Channels: 4}); !errors.Is(err, duplexaudio.ErrInvalidConfig) {
		t.Fatalf("expected ErrInvalidConfig for 4 channels, got %v", err)
	}
}

func BenchmarkRingBufferWriteRead(b *testing.B) {
	rb := duplexaudio.NewRingBuffer(4096)
	src := make([]float32, 256)
	dst := make([]float32, 256)
	for i := range src {
		src[i] = float32(i) * 0.001
	}
	b.ReportAllocs()
	b.SetBytes(int64(len(src) * 4))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		rb.Write(src)
		rb.Read(dst)
	}
}

func BenchmarkRingBufferFlush(b *testing.B) {
	rb := duplexaudio.NewRingBuffer(4096)
	src := make([]float32, 256)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		rb.Write(src)
		rb.Flush()
		rb.Read(nil)
	}
}
