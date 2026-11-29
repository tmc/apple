//go:build darwin

package audiocodec

import (
	"errors"
	"math"
	"testing"
)

func synthMultiTone(sampleRate, channels, frames int) []float32 {
	out := make([]float32, frames*channels)
	for i := range frames {
		t := float64(i) / float64(sampleRate)
		// Two-tone formant signal with gentle syllable-rate envelope modulation.
		env := 0.65 + 0.25*math.Sin(2*math.Pi*2.5*t)
		v := 0.60*math.Sin(2*math.Pi*1200.0*t) +
			0.40*math.Sin(2*math.Pi*2400.0*t)
		s := float32(0.5 * env * v)
		for ch := range channels {
			if ch == 1 {
				v2 := 0.60*math.Sin(2*math.Pi*1500.0*t+0.3) +
					0.40*math.Sin(2*math.Pi*3000.0*t)
				out[i*channels+ch] = float32(0.5 * env * v2)
			} else {
				out[i*channels+ch] = s
			}
		}
	}
	return out
}

func snrAtFracLag(ref, dec []float32, channels int, lag float64) float64 {
	refFrames := len(ref) / channels
	decFrames := len(dec) / channels
	start := 4096
	end := min(refFrames, decFrames) - 4096
	li := int(math.Floor(lag))
	frac := lag - float64(li)
	if start >= end || start+li < 0 || end+li+1 >= decFrames {
		return math.Inf(-1)
	}
	var sigPow, errPow float64
	for i := start; i < end; i++ {
		j := i + li
		for ch := range channels {
			r := float64(ref[i*channels+ch])
			d := (1-frac)*float64(dec[j*channels+ch]) + frac*float64(dec[(j+1)*channels+ch])
			diff := r - d
			sigPow += r * r
			errPow += diff * diff
		}
	}
	if errPow == 0 {
		return 100
	}
	return 10 * math.Log10(sigPow/errPow)
}

// alignedSNR finds the sample lag (in frames, refined to 0.05-frame sub-sample
// accuracy) minimizing MSE between ref and dec, then returns SNR (dB).
func alignedSNR(ref, dec []float32, channels, maxLagFrames int) (snrDB float64, bestLag int) {
	refFrames := len(ref) / channels
	decFrames := len(dec) / channels
	margin := maxLagFrames + 512
	if refFrames <= 2*margin || decFrames <= 2*margin {
		return math.Inf(-1), 0
	}

	start := margin
	end := min(refFrames, decFrames) - margin
	// Search all lags across all channels so stereo aligns both channels cleanly.
	bestErr := math.Inf(1)
	for lag := 0; lag <= maxLagFrames; lag++ {
		var errSum float64
		for i := start; i < end; i += 4 {
			for ch := range channels {
				d := float64(ref[i*channels+ch]) - float64(dec[(i+lag)*channels+ch])
				errSum += d * d
			}
		}
		if errSum < bestErr {
			bestErr = errSum
			bestLag = lag
		}
	}

	// Refine to 0.05-frame sub-sample alignment around bestLag.
	bestFrac := float64(bestLag)
	bestSNR := math.Inf(-1)
	for step := -10; step <= 10; step++ {
		lag := float64(bestLag) + float64(step)*0.05
		if lag < 0 {
			continue
		}
		if s := snrAtFracLag(ref, dec, channels, lag); s > bestSNR {
			bestSNR = s
			bestFrac = lag
		}
	}
	return bestSNR, int(math.Round(bestFrac))
}

func TestRoundTrip(t *testing.T) {
	tests := []struct {
		name       string
		codec      Codec
		sampleRate int
		channels   int
		bitRate    int
		minSNRDB   float64
		minRatio   float64
	}{
		{
			name:       "Opus_24k_mono_64kbps",
			codec:      Opus,
			sampleRate: 24000,
			channels:   1,
			bitRate:    64000,
			minSNRDB:   25.0,
			minRatio:   8.0,
		},
		{
			name:       "Opus_48k_mono_48kbps",
			codec:      Opus,
			sampleRate: 48000,
			channels:   1,
			bitRate:    48000,
			minSNRDB:   25.0,
			minRatio:   8.0,
		},
		{
			name:       "Opus_48k_mono_64kbps",
			codec:      Opus,
			sampleRate: 48000,
			channels:   1,
			bitRate:    64000,
			minSNRDB:   25.0,
			minRatio:   8.0,
		},
		{
			name:       "Opus_48k_stereo_64kbps",
			codec:      Opus,
			sampleRate: 48000,
			channels:   2,
			bitRate:    64000,
			minSNRDB:   25.0,
			minRatio:   8.0,
		},
		{
			name:       "AAC_24k_mono_48kbps",
			codec:      AAC,
			sampleRate: 24000,
			channels:   1,
			bitRate:    48000,
			minSNRDB:   25.0,
			minRatio:   8.0,
		},
		{
			name:       "AAC_48k_mono_64kbps",
			codec:      AAC,
			sampleRate: 48000,
			channels:   1,
			bitRate:    64000,
			minSNRDB:   25.0,
			minRatio:   8.0,
		},
		{
			name:       "AAC_48k_stereo_64kbps",
			codec:      AAC,
			sampleRate: 48000,
			channels:   2,
			bitRate:    64000,
			minSNRDB:   25.0,
			minRatio:   8.0,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cfg := Config{
				Codec:      tc.codec,
				SampleRate: tc.sampleRate,
				Channels:   tc.channels,
				BitRate:    tc.bitRate,
			}
			enc, err := NewEncoder(cfg)
			if err != nil {
				t.Fatalf("NewEncoder: %v", err)
			}
			defer enc.Close()

			decCfg := cfg
			decCfg.MagicCookie = enc.MagicCookie()
			dec, err := NewDecoder(decCfg)
			if err != nil {
				t.Fatalf("NewDecoder: %v", err)
			}
			defer dec.Close()

			// 1 second of audio streamed in 20 ms chunks.
			totalFrames := tc.sampleRate
			chunkFrames := tc.sampleRate / 50
			pcm := synthMultiTone(tc.sampleRate, tc.channels, totalFrames)

			var (
				packets      []Packet
				encodedBytes int
				decoded      []float32
			)

			for off := 0; off < len(pcm); off += chunkFrames * tc.channels {
				end := min(off+chunkFrames*tc.channels, len(pcm))
				pkts, err := enc.Encode(pcm[off:end])
				if err != nil {
					t.Fatalf("Encode at offset %d: %v", off, err)
				}
				for _, pkt := range pkts {
					encodedBytes += len(pkt.Data)
					packets = append(packets, pkt)
					out, err := dec.Decode(pkt)
					if err != nil {
						t.Fatalf("Decode packet %d: %v", len(packets), err)
					}
					decoded = append(decoded, out...)
				}
			}

			flushed, err := enc.Flush()
			if err != nil {
				t.Fatalf("Flush: %v", err)
			}
			for _, pkt := range flushed {
				encodedBytes += len(pkt.Data)
				packets = append(packets, pkt)
				out, err := dec.Decode(pkt)
				if err != nil {
					t.Fatalf("Decode flushed packet: %v", err)
				}
				decoded = append(decoded, out...)
			}

			if len(packets) == 0 {
				t.Fatalf("expected encoded packets, got 0")
			}
			if len(decoded) == 0 {
				t.Fatalf("expected decoded samples, got 0")
			}

			pcmBytes := len(pcm) * 4
			ratio := float64(pcmBytes) / float64(encodedBytes)
			snr, lag := alignedSNR(pcm, decoded, tc.channels, 4096)

			t.Logf("%s: frameSize=%d bitRate=%d priming=%d packets=%d encodedBytes=%d ratio=%.2fx snr=%.2fdB lag=%d",
				tc.name, enc.FrameSize(), enc.BitRate(), enc.PrimingFrames(),
				len(packets), encodedBytes, ratio, snr, lag)

			if ratio < tc.minRatio {
				t.Errorf("compression ratio %.2fx < %.2fx", ratio, tc.minRatio)
			}
			if snr < tc.minSNRDB {
				t.Errorf("aligned SNR %.2f dB < %.2f dB (lag=%d)", snr, tc.minSNRDB, lag)
			}
		})
	}
}

func TestResetAndClose(t *testing.T) {
	for _, codec := range []Codec{Opus, AAC} {
		t.Run(codec.String(), func(t *testing.T) {
			cfg := Config{
				Codec:      codec,
				SampleRate: 48000,
				Channels:   1,
				BitRate:    48000,
			}
			enc, err := NewEncoder(cfg)
			if err != nil {
				t.Fatalf("NewEncoder: %v", err)
			}
			decCfg := cfg
			decCfg.MagicCookie = enc.MagicCookie()
			dec, err := NewDecoder(decCfg)
			if err != nil {
				enc.Close()
				t.Fatalf("NewDecoder: %v", err)
			}

			pcm := synthMultiTone(48000, 1, 4800)
			pkts1, err := enc.Encode(pcm)
			if err != nil {
				t.Fatalf("Encode 1: %v", err)
			}
			if len(pkts1) == 0 {
				t.Fatalf("Encode 1 produced 0 packets")
			}
			if _, err := dec.Decode(pkts1[0]); err != nil {
				t.Fatalf("Decode 1: %v", err)
			}

			if err := enc.Reset(); err != nil {
				t.Fatalf("Encoder.Reset: %v", err)
			}
			if err := dec.Reset(); err != nil {
				t.Fatalf("Decoder.Reset: %v", err)
			}

			pkts2, err := enc.Encode(pcm)
			if err != nil {
				t.Fatalf("Encode 2 after reset: %v", err)
			}
			if len(pkts2) == 0 {
				t.Fatalf("Encode 2 after reset produced 0 packets")
			}
			out, err := dec.Decode(pkts2[0])
			if err != nil {
				t.Fatalf("Decode 2 after reset: %v", err)
			}
			if len(out) == 0 {
				t.Fatalf("Decode 2 after reset produced 0 samples")
			}

			// Close must be idempotent.
			if err := enc.Close(); err != nil {
				t.Fatalf("Encoder.Close 1: %v", err)
			}
			if err := enc.Close(); err != nil {
				t.Fatalf("Encoder.Close 2: %v", err)
			}
			if err := dec.Close(); err != nil {
				t.Fatalf("Decoder.Close 1: %v", err)
			}
			if err := dec.Close(); err != nil {
				t.Fatalf("Decoder.Close 2: %v", err)
			}

			// Operations after Close must return ErrClosed.
			if _, err := enc.Encode(pcm); !errors.Is(err, ErrClosed) {
				t.Errorf("Encode after Close = %v, want ErrClosed", err)
			}
			if err := enc.Reset(); !errors.Is(err, ErrClosed) {
				t.Errorf("Encoder.Reset after Close = %v, want ErrClosed", err)
			}
			if _, err := dec.Decode(pkts2[0]); !errors.Is(err, ErrClosed) {
				t.Errorf("Decode after Close = %v, want ErrClosed", err)
			}
			if err := dec.Reset(); !errors.Is(err, ErrClosed) {
				t.Errorf("Decoder.Reset after Close = %v, want ErrClosed", err)
			}
		})
	}
}

func TestConfigValidation(t *testing.T) {
	bad := []Config{
		{Codec: Codec(0x12345678)},
		{Codec: Opus, SampleRate: -1},
		{Codec: Opus, Channels: 3},
		{Codec: Opus, BitRate: -100},
	}
	for _, cfg := range bad {
		if _, err := NewEncoder(cfg); !errors.Is(err, ErrInvalidConfig) {
			t.Errorf("NewEncoder(%+v) = %v, want ErrInvalidConfig", cfg, err)
		}
		if _, err := NewDecoder(cfg); !errors.Is(err, ErrInvalidConfig) {
			t.Errorf("NewDecoder(%+v) = %v, want ErrInvalidConfig", cfg, err)
		}
	}

	enc, err := NewEncoder(Config{Codec: Opus, SampleRate: 48000, Channels: 2})
	if err != nil {
		t.Fatalf("NewEncoder stereo: %v", err)
	}
	defer enc.Close()
	if _, err := enc.Encode([]float32{0.1, 0.2, 0.3}); err == nil {
		t.Errorf("Encode with odd stereo slice succeeded, want error")
	}
}

func BenchmarkOpusEncodeDecode(b *testing.B) {
	cfg := Config{Codec: Opus, SampleRate: 48000, Channels: 1, BitRate: 48000}
	enc, err := NewEncoder(cfg)
	if err != nil {
		b.Fatal(err)
	}
	defer enc.Close()
	dec, err := NewDecoder(cfg)
	if err != nil {
		b.Fatal(err)
	}
	defer dec.Close()

	frame := synthMultiTone(48000, 1, 960) // 20 ms
	b.ResetTimer()
	for range b.N {
		pkts, err := enc.Encode(frame)
		if err != nil {
			b.Fatal(err)
		}
		for _, pkt := range pkts {
			if _, err := dec.Decode(pkt); err != nil {
				b.Fatal(err)
			}
		}
	}
}

func BenchmarkAACEncodeDecode(b *testing.B) {
	cfg := Config{Codec: AAC, SampleRate: 48000, Channels: 1, BitRate: 64000}
	enc, err := NewEncoder(cfg)
	if err != nil {
		b.Fatal(err)
	}
	defer enc.Close()
	cfg.MagicCookie = enc.MagicCookie()
	dec, err := NewDecoder(cfg)
	if err != nil {
		b.Fatal(err)
	}
	defer dec.Close()

	frame := synthMultiTone(48000, 1, 1024)
	b.ResetTimer()
	for range b.N {
		pkts, err := enc.Encode(frame)
		if err != nil {
			b.Fatal(err)
		}
		for _, pkt := range pkts {
			if _, err := dec.Decode(pkt); err != nil {
				b.Fatal(err)
			}
		}
	}
}
