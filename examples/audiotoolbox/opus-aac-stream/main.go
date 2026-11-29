//go:build darwin

// Command opus-aac-stream benchmarks and verifies offline Opus and AAC
// encode -> packetize -> decode round-trips using AudioToolbox AudioConverter
// via x/audiocodec. No microphone or audio hardware permissions are required.
package main

import (
	"flag"
	"fmt"
	"math"
	"os"
	"time"

	"github.com/tmc/apple/x/audiocodec"
)

type streamProfile struct {
	Name       string
	Codec      audiocodec.Codec
	SampleRate int
	Channels   int
	BitRate    int
}

type streamResult struct {
	Profile        streamProfile
	FrameSize      int
	ActualBitRate  int
	Packets        int
	PCMBytes       int
	EncodedBytes   int
	DecodedSamples int
	Ratio          float64
	SNRDB          float64
	LagFrames      int
	Per20msLatency time.Duration
	RTF            float64
}

func synthesizeSpeechLike(sampleRate, channels, frames int) []float32 {
	out := make([]float32, frames*channels)
	for i := range frames {
		t := float64(i) / float64(sampleRate)
		// Multi-tone speech-formant harmonic complex with syllable-rate modulation.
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
		return 100.0
	}
	return 10 * math.Log10(sigPow/errPow)
}

func delayAlignedSNR(ref, dec []float32, channels, maxLagFrames int) (snrDB float64, bestLag int) {
	refFrames := len(ref) / channels
	decFrames := len(dec) / channels
	margin := maxLagFrames + 512
	if refFrames <= 2*margin || decFrames <= 2*margin {
		return math.Inf(-1), 0
	}

	start := margin
	end := min(refFrames, decFrames) - margin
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

func runProfile(p streamProfile, dur time.Duration) (streamResult, error) {
	cfg := audiocodec.Config{
		Codec:      p.Codec,
		SampleRate: p.SampleRate,
		Channels:   p.Channels,
		BitRate:    p.BitRate,
	}
	enc, err := audiocodec.NewEncoder(cfg)
	if err != nil {
		return streamResult{}, fmt.Errorf("new encoder: %w", err)
	}
	defer enc.Close()

	decCfg := cfg
	decCfg.MagicCookie = enc.MagicCookie()
	dec, err := audiocodec.NewDecoder(decCfg)
	if err != nil {
		return streamResult{}, fmt.Errorf("new decoder: %w", err)
	}
	defer dec.Close()

	totalFrames := int(int64(p.SampleRate) * int64(dur) / int64(time.Second))
	chunkFrames := p.SampleRate / 50 // 20 ms chunks
	if totalFrames < chunkFrames*10 {
		totalFrames = chunkFrames * 10
	}
	pcm := synthesizeSpeechLike(p.SampleRate, p.Channels, totalFrames)

	// Warm up lazy AudioToolbox codec initialization before timing steady-state streaming.
	warmFrames := max(enc.FrameSize(), chunkFrames)
	if pkts, err := enc.Encode(pcm[:warmFrames*p.Channels]); err == nil {
		for _, pkt := range pkts {
			_, _ = dec.Decode(pkt)
		}
	}
	if err := enc.Reset(); err != nil {
		return streamResult{}, fmt.Errorf("encoder reset: %w", err)
	}
	if err := dec.Reset(); err != nil {
		return streamResult{}, fmt.Errorf("decoder reset: %w", err)
	}

	var (
		packetCount  int
		encodedBytes int
		decoded      = make([]float32, 0, len(pcm)+4096*p.Channels)
		chunkCount   int
	)

	start := time.Now()
	for off := 0; off < len(pcm); off += chunkFrames * p.Channels {
		end := min(off+chunkFrames*p.Channels, len(pcm))
		chunkCount++

		pkts, err := enc.Encode(pcm[off:end])
		if err != nil {
			return streamResult{}, fmt.Errorf("encode chunk %d: %w", chunkCount, err)
		}
		for _, pkt := range pkts {
			packetCount++
			encodedBytes += len(pkt.Data)
			out, err := dec.Decode(pkt)
			if err != nil {
				return streamResult{}, fmt.Errorf("decode packet %d: %w", packetCount, err)
			}
			decoded = append(decoded, out...)
		}
	}
	flushed, err := enc.Flush()
	if err != nil {
		return streamResult{}, fmt.Errorf("flush: %w", err)
	}
	for _, pkt := range flushed {
		packetCount++
		encodedBytes += len(pkt.Data)
		out, err := dec.Decode(pkt)
		if err != nil {
			return streamResult{}, fmt.Errorf("decode flushed packet %d: %w", packetCount, err)
		}
		decoded = append(decoded, out...)
	}
	elapsed := time.Since(start)

	pcmBytes := len(pcm) * 4
	ratio := float64(pcmBytes) / float64(encodedBytes)
	snrDB, lag := delayAlignedSNR(pcm, decoded, p.Channels, 4096)

	audioDurSec := float64(totalFrames) / float64(p.SampleRate)
	rtf := elapsed.Seconds() / audioDurSec
	frames20ms := float64(totalFrames) / float64(chunkFrames)
	per20ms := time.Duration(float64(elapsed) / frames20ms)

	return streamResult{
		Profile:        p,
		FrameSize:      enc.FrameSize(),
		ActualBitRate:  enc.BitRate(),
		Packets:        packetCount,
		PCMBytes:       pcmBytes,
		EncodedBytes:   encodedBytes,
		DecodedSamples: len(decoded),
		Ratio:          ratio,
		SNRDB:          snrDB,
		LagFrames:      lag,
		Per20msLatency: per20ms,
		RTF:            rtf,
	}, nil
}

func defaultProfiles() []streamProfile {
	return []streamProfile{
		{Name: "Opus 24kHz mono 64kbps", Codec: audiocodec.Opus, SampleRate: 24000, Channels: 1, BitRate: 64000},
		{Name: "Opus 48kHz mono 48kbps", Codec: audiocodec.Opus, SampleRate: 48000, Channels: 1, BitRate: 48000},
		{Name: "AAC  24kHz mono 48kbps", Codec: audiocodec.AAC, SampleRate: 24000, Channels: 1, BitRate: 48000},
		{Name: "AAC  48kHz mono 64kbps", Codec: audiocodec.AAC, SampleRate: 48000, Channels: 1, BitRate: 64000},
	}
}

func main() {
	dur := flag.Duration("dur", 2*time.Second, "duration of synthesized audio per profile")
	flag.Parse()

	profiles := defaultProfiles()
	fmt.Printf("%-24s %6s %8s %8s %9s %9s %10s %8s\n",
		"Profile", "Pkts", "PCM(KB)", "Enc(KB)", "Ratio", "SNR(dB)", "Lat/20ms", "RTF")
	fmt.Printf("%-24s %6s %8s %8s %9s %9s %10s %8s\n",
		"------------------------", "------", "--------", "--------", "---------", "---------", "----------", "--------")

	failed := false
	for _, p := range profiles {
		res, err := runProfile(p, *dur)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s: ERROR: %v\n", p.Name, err)
			failed = true
			continue
		}
		fmt.Printf("%-24s %6d %8.1f %8.1f %8.2fx %8.2f %10s %8.5f\n",
			res.Profile.Name,
			res.Packets,
			float64(res.PCMBytes)/1024.0,
			float64(res.EncodedBytes)/1024.0,
			res.Ratio,
			res.SNRDB,
			res.Per20msLatency.Round(time.Nanosecond),
			res.RTF,
		)
		if res.SNRDB <= 25.0 || res.Ratio < 8.0 || res.Per20msLatency >= time.Millisecond || res.RTF >= 0.05 {
			fmt.Fprintf(os.Stderr, "%s: FAILED gates (SNR=%.2fdB ratio=%.2fx lat=%v rtf=%.5f)\n",
				p.Name, res.SNRDB, res.Ratio, res.Per20msLatency, res.RTF)
			failed = true
		}
	}
	if failed {
		os.Exit(1)
	}
}
