//go:build darwin

package audiocodec

import (
	"testing"
	"time"
)

func FuzzStreamFormats(f *testing.F) {
	f.Add(false, byte(0), byte(0), byte(0))
	f.Add(false, byte(4), byte(2), byte(1))
	f.Add(true, byte(5), byte(1), byte(3))
	f.Fuzz(func(t *testing.T, aac bool, rate, channels, duration byte) {
		rates := []int{0, 8000, 12000, 16000, 24000, 48000}
		cfg := Config{SampleRate: rates[int(rate)%len(rates)], Channels: int(channels % 3)}
		if aac {
			cfg.Codec = AAC
			if rate%2 == 1 {
				cfg.SampleRate = 44100
			}
		}
		durations := []int{0, 2500, 5000, 10000, 20000, 40000, 60000}
		cfg.FrameDuration = time.Duration(durations[int(duration)%len(durations)]) * time.Microsecond
		c, err := cfg.normalized()
		if err != nil {
			t.Fatal(err)
		}
		hz := cfg.SampleRate
		if hz == 0 {
			hz = 48000
		}
		n := uint32(max(cfg.Channels, 1))
		pcm := pcmASBD(c.SampleRate, c.Channels)
		if pcm.MSampleRate != float64(hz) || pcm.MChannelsPerFrame != n || pcm.MBitsPerChannel != 32 ||
			pcm.MBytesPerFrame != 4*n || pcm.MBytesPerPacket != 4*n || pcm.MFramesPerPacket != 1 {
			t.Fatalf("unexpected float32 PCM format for %+v: %+v", cfg, pcm)
		}
		compressed := compressedASBD(c)
		if compressed.MSampleRate != pcm.MSampleRate || compressed.MChannelsPerFrame != n {
			t.Fatalf("stream format changed: %+v to %+v", pcm, compressed)
		}
		frames := compressed.MFramesPerPacket
		if aac {
			if Codec(compressed.MFormatID) != AAC || frames != 1024 {
				t.Fatalf("unexpected AAC format: %+v", compressed)
			}
			return
		}
		want := cfg.FrameDuration
		if want == 0 {
			want = 20 * time.Millisecond
		}
		if Codec(compressed.MFormatID) != Opus || time.Duration(frames)*time.Second != want*time.Duration(hz) {
			t.Fatalf("unexpected Opus format for %v: %+v", want, compressed)
		}
	})
}
