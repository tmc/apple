//go:build darwin

package ondeviceasr

import (
	"math"
	"path/filepath"
	"testing"
)

func fuzzPCM(data []byte) []float32 {
	samples := make([]float32, min(len(data), 512))
	for i := range samples {
		samples[i] = float32(int8(data[i])) / 128
	}
	return samples
}

func FuzzPCM16WAVRoundTrip(f *testing.F) {
	f.Add([]byte{128, 255, 0, 1, 127}, uint16(16000))
	f.Add([]byte{0}, uint16(44100))
	f.Fuzz(func(t *testing.T, data []byte, rate uint16) {
		if len(data) == 0 || rate == 0 {
			return
		}
		samples := fuzzPCM(data)
		path := filepath.Join(t.TempDir(), "audio.wav")
		if err := WritePCM16WAV(path, int(rate), samples); err != nil {
			t.Fatal(err)
		}
		got, hz, err := ReadPCM16WAV(path)
		if err != nil {
			t.Fatal(err)
		}
		if hz != int(rate) || len(got) != len(samples) {
			t.Fatalf("got %d frames at %d Hz, want %d at %d Hz", len(got), hz, len(samples), rate)
		}
		for i, v := range got {
			// Allow half a step for rounding and one for the asymmetric PCM range.
			if !(math.Abs(float64(v-samples[i])) <= 1.5/32768) {
				t.Fatalf("sample %d = %g, want approximately %g", i, v, samples[i])
			}
		}
	})
}

func FuzzResampleLinear(f *testing.F) {
	f.Add([]byte{128, 0, 127}, byte(0), byte(5))
	f.Add([]byte{127}, byte(4), byte(1))
	f.Add([]byte{0, 127, 255, 0}, byte(3), byte(3))
	rates := [...]int{8000, 16000, 22050, 24000, 44100, 48000}
	f.Fuzz(func(t *testing.T, data []byte, from, to byte) {
		src, dst := rates[int(from)%len(rates)], rates[int(to)%len(rates)]
		in := fuzzPCM(data)
		got := ResampleLinear(in, src, dst)
		if want := (len(in)*dst + src/2) / src; len(got) != want {
			t.Fatalf("got %d frames, want %d", len(got), want)
		}
		for i, v := range got {
			// Use integer positions to avoid rounding at sample boundaries.
			j, rem := i*src/dst, i*src%dst
			next := min(j+1, len(in)-1)
			want := (float64(in[j])*float64(dst-rem) + float64(in[next])*float64(rem)) / float64(dst)
			if !(math.Abs(float64(v)-want) <= 2e-7) {
				t.Fatalf("sample %d = %g, want approximately %g", i, v, want)
			}
		}
	})
}
