//go:build darwin

// Command voice-agent-pipeline demonstrates an end-to-end local macOS
// voice-agent audio front-end with zero cgo (CGO_ENABLED=0) and zero TCC
// permission prompts, composing:
//
//   - x/duplexaudio: x/workgroup-pinned lock-free SPSC full-duplex ring buffer
//     and instant barge-in flush-to-silence.
//   - x/audiocodec: AudioToolbox Opus and AAC 24 kHz encode -> packetize ->
//     decode round-trip streaming.
//   - x/ondeviceasr: read-only Speech capability probe, AVAudioPCMBuffer
//     bridge, and BargeInController (energy VAD + partial keyword triggers).
package main

import (
	"context"
	"flag"
	"fmt"
	"math"
	"os"
	"os/exec"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/tmc/apple/x/audiocodec"
	"github.com/tmc/apple/x/duplexaudio"
	"github.com/tmc/apple/x/ondeviceasr"
)

const (
	defaultAssistantText = "The deployment is healthy across all three regions and latency remains under twelve milliseconds."
	defaultUserText      = "Stop, hold on, show me the error rate instead."
)

type pipelineConfig struct {
	SampleRate    int
	FrameSize     int
	BitRate       int
	PrimaryCodec  string
	Workgroup     bool
	SynthOnly     bool
	AssistantText string
	UserText      string
	Locale        string
}

type pcmBridgeMetrics struct {
	SampleCount int
	SampleRate  float64
	MaxAbsError float32
	Elapsed     time.Duration
}

type codecMetrics struct {
	Codec          audiocodec.Codec
	SampleRate     int
	FrameSize      int
	ActualBitRate  int
	PrimingFrames  int
	Packets        int
	RawPCMBytes    int
	EncodedBytes   int
	CompressionX   float64
	SNRDB          float64
	AlignLagFrames int
	AvgEncodeUs    float64
	P50EncodeUs    float64
	P95EncodeUs    float64
	AvgDecodeUs    float64
	P50DecodeUs    float64
	P95DecodeUs    float64
	AvgFrameUs     float64
	P50FrameUs     float64
	P95FrameUs     float64
}

type bargeInRun struct {
	Label              string
	Event              ondeviceasr.BargeInEvent
	Stats              duplexaudio.EngineStats
	PreBargeInRMS      float32
	PostFlushRMS       float32
	AssistantStreamed  int
	CapturedSamples    uint64
	QueuedBeforeFlush  int
	QueuedAfterFlush   int
}

type pipelineReport struct {
	AudioHost         duplexaudio.HostCapabilities
	ASRHost           ondeviceasr.Capabilities
	AssistantSource   string
	UserSource        string
	AssistantSamples  int
	UserSamples       int
	PCMBridge         pcmBridgeMetrics
	Codecs            []codecMetrics
	PrimaryCodec      audiocodec.Codec
	EnergyBargeIn     bargeInRun
	KeywordBargeIn    bargeInRun
}

func main() {
	cfg := pipelineConfig{}
	flag.IntVar(&cfg.SampleRate, "rate", 24000, "pipeline sample rate in Hz (16000, 24000, 48000)")
	flag.IntVar(&cfg.FrameSize, "frame", 128, "duplex render slice size in frames")
	flag.IntVar(&cfg.BitRate, "bitrate", 64000, "target codec bitrate in bps")
	flag.StringVar(&cfg.PrimaryCodec, "codec", "opus", "primary playback codec for duplex stage (opus or aac)")
	flag.BoolVar(&cfg.Workgroup, "workgroup", true, "pin duplex audio worker via x/workgroup")
	flag.BoolVar(&cfg.SynthOnly, "synth-only", false, "use deterministic synthetic speech-band audio instead of macOS say")
	flag.StringVar(&cfg.AssistantText, "assistant-text", defaultAssistantText, "assistant TTS response text")
	flag.StringVar(&cfg.UserText, "user-text", defaultUserText, "overlapping user barge-in utterance text")
	flag.StringVar(&cfg.Locale, "locale", "en-US", "locale for read-only ondeviceasr.Probe")
	flag.Parse()

	rep, err := runPipeline(context.Background(), cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "voice-agent-pipeline: %v\n", err)
		os.Exit(1)
	}
	printReport(rep, cfg)
}

func runPipeline(ctx context.Context, cfg pipelineConfig) (pipelineReport, error) {
	if cfg.SampleRate == 0 {
		cfg.SampleRate = 24000
	}
	if cfg.FrameSize == 0 {
		cfg.FrameSize = 128
	}
	if cfg.BitRate == 0 {
		cfg.BitRate = 64000
	}
	if cfg.Locale == "" {
		cfg.Locale = "en-US"
	}
	if cfg.AssistantText == "" {
		cfg.AssistantText = defaultAssistantText
	}
	if cfg.UserText == "" {
		cfg.UserText = defaultUserText
	}

	primaryCodec := audiocodec.Opus
	switch strings.ToLower(strings.TrimSpace(cfg.PrimaryCodec)) {
	case "", "opus":
		primaryCodec = audiocodec.Opus
	case "aac":
		primaryCodec = audiocodec.AAC
	default:
		return pipelineReport{}, fmt.Errorf("unsupported -codec %q (want opus or aac)", cfg.PrimaryCodec)
	}

	var rep pipelineReport
	rep.PrimaryCodec = primaryCodec

	// Stage 1: Strictly read-only host probes (never trigger TCC modals).
	rep.AudioHost = duplexaudio.Probe()
	rep.ASRHost = ondeviceasr.Probe(cfg.Locale)

	// Stage 2: Synthesize assistant TTS response and overlapping user barge-in audio.
	assistantPCM, assistantSrc := synthesizeUtterance(ctx, cfg.AssistantText, cfg.SampleRate, 1.8, 175.0, cfg.SynthOnly)
	userPCM, userSrc := synthesizeUtterance(ctx, cfg.UserText, cfg.SampleRate, 0.9, 235.0, cfg.SynthOnly)
	rep.AssistantSource = assistantSrc
	rep.UserSource = userSrc
	rep.AssistantSamples = len(assistantPCM)
	rep.UserSamples = len(userPCM)

	// Exercise the x/ondeviceasr AVAudioPCMBuffer bridge on the user utterance.
	bridge, err := verifyPCMBridge(userPCM, float64(cfg.SampleRate))
	if err != nil {
		return rep, fmt.Errorf("pcm bridge: %w", err)
	}
	rep.PCMBridge = bridge

	// Stage 3: Stream assistant audio through AudioToolbox Opus and AAC at 24 kHz.
	var primaryDecoded []float32
	for _, codec := range []audiocodec.Codec{audiocodec.Opus, audiocodec.AAC} {
		decoded, cm, err := runCodecRoundTrip(codec, cfg.SampleRate, cfg.BitRate, assistantPCM)
		if err != nil {
			return rep, fmt.Errorf("%s round-trip: %w", codec, err)
		}
		rep.Codecs = append(rep.Codecs, cm)
		if codec == primaryCodec {
			primaryDecoded = decoded
		}
	}

	// Stage 4: Stream decoded assistant audio into x/duplexaudio (x/workgroup-pinned)
	// and trigger both energy-based VAD barge-in and keyword-based ASR barge-in.
	energyRun, err := runEnergyBargeIn(ctx, cfg, primaryDecoded, userPCM)
	if err != nil {
		return rep, fmt.Errorf("energy barge-in: %w", err)
	}
	rep.EnergyBargeIn = energyRun

	keywordRun, err := runKeywordBargeIn(ctx, cfg, primaryDecoded)
	if err != nil {
		return rep, fmt.Errorf("keyword barge-in: %w", err)
	}
	rep.KeywordBargeIn = keywordRun

	return rep, nil
}

// synthesizeUtterance generates mono float32 speech audio at sampleRate Hz using
// macOS `say` when available (and synthOnly is false), falling back to
// deterministic speech-band formant synthesis.
func synthesizeUtterance(ctx context.Context, text string, sampleRate int, fallbackDurSec, baseF0 float64, synthOnly bool) ([]float32, string) {
	if !synthOnly {
		if samples, err := synthWithSay(ctx, text, sampleRate); err == nil && len(samples) >= sampleRate/4 {
			return samples, "macos-say"
		}
	}
	return synthSpeechBand(sampleRate, fallbackDurSec, baseF0), "synthetic-speech-band"
}

func synthWithSay(ctx context.Context, text string, sampleRate int) ([]float32, error) {
	sayPath, err := exec.LookPath("say")
	if err != nil {
		return nil, err
	}
	f, err := os.CreateTemp("", "voice-agent-say-*.wav")
	if err != nil {
		return nil, err
	}
	tmpPath := f.Name()
	_ = f.Close()
	defer os.Remove(tmpPath)

	sayCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	dataFmt := fmt.Sprintf("LEI16@%d", sampleRate)
	cmd := exec.CommandContext(sayCtx, sayPath, "-o", tmpPath, "--data-format="+dataFmt, text)
	if out, err := cmd.CombinedOutput(); err != nil {
		return nil, fmt.Errorf("say: %w (%s)", err, strings.TrimSpace(string(out)))
	}

	samples, gotRate, err := ondeviceasr.ReadPCM16WAV(tmpPath)
	if err != nil {
		return nil, err
	}
	if gotRate != sampleRate {
		samples = ondeviceasr.ResampleLinear(samples, gotRate, sampleRate)
	}
	return trimSilence(samples, sampleRate, 0.01), nil
}

// trimSilence trims leading and trailing silence while retaining a 20 ms pad.
func trimSilence(samples []float32, sampleRate int, threshold float32) []float32 {
	if len(samples) == 0 {
		return samples
	}
	start := 0
	for start < len(samples) && abs32(samples[start]) < threshold {
		start++
	}
	end := len(samples) - 1
	for end > start && abs32(samples[end]) < threshold {
		end--
	}
	if start >= end {
		return samples
	}
	pad := sampleRate / 50 // 20 ms
	start = max(0, start-pad)
	end = min(len(samples), end+pad)
	out := make([]float32, end-start)
	copy(out, samples[start:end])
	return out
}

func abs32(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

// synthSpeechBand generates deterministic mono speech-band audio (300–3400 Hz
// formants with syllable-rate envelope modulation) at sampleRate Hz.
func synthSpeechBand(sampleRate int, durationSec, baseF0 float64) []float32 {
	n := int(math.Round(float64(sampleRate) * durationSec))
	out := make([]float32, n)
	for i := range n {
		t := float64(i) / float64(sampleRate)
		// Syllable-rate modulation (~4 Hz) with smooth fade-in/out.
		syllable := 0.55 + 0.45*math.Sin(2*math.Pi*3.8*t)
		// Slight pitch contour.
		f0 := baseF0 * (1.0 + 0.08*math.Sin(2*math.Pi*1.3*t))
		// Speech formants F1 (~550 Hz), F2 (~1450 Hz), F3 (~2600 Hz).
		s := 0.45*math.Sin(2*math.Pi*f0*t) +
			0.35*math.Sin(2*math.Pi*(f0*3.1)*t+0.4) +
			0.20*math.Sin(2*math.Pi*(f0*7.5)*t+1.1) +
			0.10*math.Sin(2*math.Pi*(f0*13.2)*t+0.7)
		out[i] = float32(0.42 * syllable * s)
	}
	return out
}

func verifyPCMBridge(samples []float32, sampleRate float64) (pcmBridgeMetrics, error) {
	start := time.Now()
	buf, err := ondeviceasr.PCMBufferFromFloat32(samples, sampleRate)
	if err != nil {
		return pcmBridgeMetrics{}, err
	}
	defer buf.Release()

	rt, gotRate, err := ondeviceasr.Float32FromPCMBuffer(buf)
	if err != nil {
		return pcmBridgeMetrics{}, err
	}
	elapsed := time.Since(start)

	if len(rt) != len(samples) {
		return pcmBridgeMetrics{}, fmt.Errorf("PCM bridge length mismatch: got %d, want %d", len(rt), len(samples))
	}
	var maxErr float32
	for i := range samples {
		d := abs32(samples[i] - rt[i])
		if d > maxErr {
			maxErr = d
		}
	}
	return pcmBridgeMetrics{
		SampleCount: len(rt),
		SampleRate:  gotRate,
		MaxAbsError: maxErr,
		Elapsed:     elapsed,
	}, nil
}

func runCodecRoundTrip(codec audiocodec.Codec, sampleRate, bitRate int, pcm []float32) ([]float32, codecMetrics, error) {
	cfg := audiocodec.Config{
		Codec:      codec,
		SampleRate: sampleRate,
		Channels:   1,
		BitRate:    bitRate,
	}
	enc, err := audiocodec.NewEncoder(cfg)
	if err != nil {
		return nil, codecMetrics{}, fmt.Errorf("NewEncoder: %w", err)
	}
	defer enc.Close()

	decCfg := cfg
	decCfg.MagicCookie = enc.MagicCookie()
	dec, err := audiocodec.NewDecoder(decCfg)
	if err != nil {
		return nil, codecMetrics{}, fmt.Errorf("NewDecoder: %w", err)
	}
	defer dec.Close()

	// Stream in 20 ms chunks (480 samples at 24 kHz).
	chunkFrames := sampleRate / 50
	if chunkFrames < 1 {
		chunkFrames = 480
	}

	var (
		decoded      = make([]float32, 0, len(pcm)+4096)
		encodedBytes int
		packetCount  int
		encLatUs     []float64
		decLatUs     []float64
		frameLatUs   []float64
	)

	for off := 0; off < len(pcm); off += chunkFrames {
		end := min(off+chunkFrames, len(pcm))
		t0 := time.Now()
		pkts, err := enc.Encode(pcm[off:end])
		encDur := time.Since(t0)
		if err != nil {
			return nil, codecMetrics{}, fmt.Errorf("Encode at %d: %w", off, err)
		}
		if len(pkts) == 0 {
			continue
		}
		perPktEncUs := float64(encDur.Nanoseconds()) / 1000.0 / float64(len(pkts))
		for _, pkt := range pkts {
			encodedBytes += len(pkt.Data)
			packetCount++
			t1 := time.Now()
			out, err := dec.Decode(pkt)
			decDur := time.Since(t1)
			if err != nil {
				return nil, codecMetrics{}, fmt.Errorf("Decode packet %d: %w", packetCount, err)
			}
			decoded = append(decoded, out...)
			dUs := float64(decDur.Nanoseconds()) / 1000.0
			encLatUs = append(encLatUs, perPktEncUs)
			decLatUs = append(decLatUs, dUs)
			frameLatUs = append(frameLatUs, perPktEncUs+dUs)
		}
	}

	flushed, err := enc.Flush()
	if err != nil {
		return nil, codecMetrics{}, fmt.Errorf("Flush: %w", err)
	}
	for _, pkt := range flushed {
		encodedBytes += len(pkt.Data)
		packetCount++
		out, err := dec.Decode(pkt)
		if err != nil {
			return nil, codecMetrics{}, fmt.Errorf("Decode flushed packet: %w", err)
		}
		decoded = append(decoded, out...)
	}

	if packetCount == 0 || encodedBytes == 0 {
		return nil, codecMetrics{}, fmt.Errorf("no encoded packets produced")
	}

	rawPCMBytes := len(pcm) * 4
	ratio := float64(rawPCMBytes) / float64(encodedBytes)
	snr, lag := alignedSNR(pcm, decoded, 4096)

	m := codecMetrics{
		Codec:          codec,
		SampleRate:     sampleRate,
		FrameSize:      enc.FrameSize(),
		ActualBitRate:  enc.BitRate(),
		PrimingFrames:  enc.PrimingFrames(),
		Packets:        packetCount,
		RawPCMBytes:    rawPCMBytes,
		EncodedBytes:   encodedBytes,
		CompressionX:   ratio,
		SNRDB:          snr,
		AlignLagFrames: lag,
		AvgEncodeUs:    meanFloat64(encLatUs),
		P50EncodeUs:    percentileFloat64(encLatUs, 50),
		P95EncodeUs:    percentileFloat64(encLatUs, 95),
		AvgDecodeUs:    meanFloat64(decLatUs),
		P50DecodeUs:    percentileFloat64(decLatUs, 50),
		P95DecodeUs:    percentileFloat64(decLatUs, 95),
		AvgFrameUs:     meanFloat64(frameLatUs),
		P50FrameUs:     percentileFloat64(frameLatUs, 50),
		P95FrameUs:     percentileFloat64(frameLatUs, 95),
	}
	return decoded, m, nil
}

// runEnergyBargeIn streams decoded assistant audio into a workgroup-pinned
// duplexaudio.Engine and injects an overlapping user speech chunk mid-playback
// to trigger an energy-based VAD barge-in flush-to-silence.
func runEnergyBargeIn(ctx context.Context, cfg pipelineConfig, assistantPCM, userPCM []float32) (bargeInRun, error) {
	eng, err := duplexaudio.NewEngine(duplexaudio.Config{
		SampleRate:      cfg.SampleRate,
		Channels:        1,
		FrameSize:       cfg.FrameSize,
		RingCapacity:    max(cfg.FrameSize*128, 16384),
		VoiceProcessing: true,
		AGC:             true,
		Workgroup:       cfg.Workgroup,
		Mode:            duplexaudio.ModeLoopback,
		LoopbackEcho:    true,
	})
	if err != nil {
		return bargeInRun{}, err
	}
	defer eng.Close()

	// Pick an active 40 ms slice of the user utterance for VAD barge-in.
	userChunk := loudestWindow(userPCM, cfg.SampleRate/25)
	userRMS := ondeviceasr.RMS(userChunk)
	thresh := userRMS * 0.4
	if thresh < 0.02 {
		thresh = 0.02
	}

	ctrl := ondeviceasr.NewBargeInController(eng, ondeviceasr.BargeInConfig{
		Keywords:        []string{"stop", "cancel", "hold on", "wait"},
		EnergyThreshold: thresh,
		Cooldown:        200 * time.Millisecond,
	})

	// Pre-fill ~170 ms (32 slices) into the playback ring before Start so
	// startup and active playback sustain 0 underruns even under CPU load.
	prefill := min(cfg.FrameSize*32, len(assistantPCM))
	if prefill < cfg.FrameSize*4 {
		return bargeInRun{}, fmt.Errorf("assistant audio too short (%d samples)", len(assistantPCM))
	}
	eng.WritePlayback(assistantPCM[:prefill])
	streamed := prefill

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	if err := eng.Start(runCtx); err != nil {
		return bargeInRun{}, err
	}

	var (
		bargedIn        atomic.Bool
		capturedSamples atomic.Uint64
		preRMSBits      atomic.Uint32
		wg              sync.WaitGroup
	)

	// Producer: keeps playback ring topped up with assistant TTS audio until
	// barge-in, then writes silence frames so the ring never underruns while
	// stopping cleanly.
	wg.Add(1)
	go func() {
		defer wg.Done()
		chunk := make([]float32, cfg.FrameSize)
		zeros := make([]float32, cfg.FrameSize)
		sliceDur := time.Duration(int64(cfg.FrameSize)*int64(time.Second)) / time.Duration(cfg.SampleRate)
		pos := prefill
		for runCtx.Err() == nil {
			if bargedIn.Load() {
				// Emit explicit silence after barge-in acknowledgement so
				// no unintended underruns accumulate before Stop.
				if eng.PlaybackRing().Available() < cfg.FrameSize*8 {
					eng.WritePlayback(zeros)
					continue
				}
				time.Sleep(sliceDur / 4)
				continue
			}
			if eng.PlaybackRing().Available() < cfg.FrameSize*32 {
				for i := range chunk {
					chunk[i] = assistantPCM[pos%len(assistantPCM)]
					pos++
				}
				n := eng.WritePlayback(chunk)
				streamed += n
				continue
			}
			time.Sleep(sliceDur / 4)
		}
	}()

	// Capture consumer: drains loopback echo and measures active pre-barge-in RMS.
	wg.Add(1)
	go func() {
		defer wg.Done()
		buf := make([]float32, cfg.FrameSize)
		for runCtx.Err() == nil {
			n := eng.ReadCapture(buf)
			if n > 0 {
				capturedSamples.Add(uint64(n))
				if !bargedIn.Load() {
					if r := ondeviceasr.RMS(buf[:n]); r > math.Float32frombits(preRMSBits.Load()) {
						preRMSBits.Store(math.Float32bits(r))
					}
				}
			} else {
				time.Sleep(time.Millisecond)
			}
		}
	}()

	// Let assistant audio stream actively for ~120 ms before injecting user barge-in.
	time.Sleep(120 * time.Millisecond)

	// Snapshot active-playback counters before flushing the ring so intentional
	// post-flush empty-ring renders are not miscounted as playback underruns.
	preStats := eng.Stats()
	queuedBefore := eng.PlaybackRing().Available()
	// Signal producer to stop writing assistant TTS at the moment of interruption.
	bargedIn.Store(true)
	ev, ok := ctrl.HandleAudio(userChunk)
	queuedAfter := eng.PlaybackRing().Available()
	if !ok {
		cancel()
		wg.Wait()
		_ = eng.Stop()
		return bargeInRun{}, fmt.Errorf("expected energy barge-in to trigger (userRMS=%.4f thresh=%.4f)", userRMS, thresh)
	}

	// Capture final engine stats (preserving pre-flush active-playback underruns)
	// and stop cleanly.
	stats := eng.Stats()
	stats.PlaybackUnderruns = preStats.PlaybackUnderruns
	stats.PlaybackOverruns = preStats.PlaybackOverruns
	cancel()
	wg.Wait()
	_ = eng.Stop()

	// Verify synchronously that a flushed ring immediately outputs exact silence.
	eng.WritePlayback(assistantPCM[:cfg.FrameSize*2])
	eng.PlaybackRing().Flush()
	postSlice := make([]float32, cfg.FrameSize)
	eng.RenderSlice(postSlice, nil)

	return bargeInRun{
		Label:             "energy-vad",
		Event:             ev,
		Stats:             stats,
		PreBargeInRMS:     math.Float32frombits(preRMSBits.Load()),
		PostFlushRMS:      ondeviceasr.RMS(postSlice),
		AssistantStreamed: streamed,
		CapturedSamples:   capturedSamples.Load(),
		QueuedBeforeFlush: queuedBefore,
		QueuedAfterFlush:  queuedAfter,
	}, nil
}

// runKeywordBargeIn streams decoded assistant audio into a workgroup-pinned
// duplexaudio.Engine and injects a streaming partial ASR TranscriptEvent
// ("stop hold on") into BargeInController.HandleTranscript.
func runKeywordBargeIn(ctx context.Context, cfg pipelineConfig, assistantPCM []float32) (bargeInRun, error) {
	eng, err := duplexaudio.NewEngine(duplexaudio.Config{
		SampleRate:      cfg.SampleRate,
		Channels:        1,
		FrameSize:       cfg.FrameSize,
		RingCapacity:    max(cfg.FrameSize*128, 16384),
		VoiceProcessing: true,
		AGC:             true,
		Workgroup:       cfg.Workgroup,
		Mode:            duplexaudio.ModeLoopback,
		LoopbackEcho:    true,
	})
	if err != nil {
		return bargeInRun{}, err
	}
	defer eng.Close()

	ctrl := ondeviceasr.NewBargeInController(eng, ondeviceasr.BargeInConfig{
		Keywords: []string{"stop", "cancel", "hold on", "wait"},
		Cooldown: 200 * time.Millisecond,
	})

	prefill := min(cfg.FrameSize*32, len(assistantPCM))
	eng.WritePlayback(assistantPCM[:prefill])
	streamed := prefill

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	if err := eng.Start(runCtx); err != nil {
		return bargeInRun{}, err
	}

	var (
		bargedIn        atomic.Bool
		capturedSamples atomic.Uint64
		preRMSBits      atomic.Uint32
		wg              sync.WaitGroup
	)

	wg.Add(1)
	go func() {
		defer wg.Done()
		chunk := make([]float32, cfg.FrameSize)
		zeros := make([]float32, cfg.FrameSize)
		sliceDur := time.Duration(int64(cfg.FrameSize)*int64(time.Second)) / time.Duration(cfg.SampleRate)
		pos := prefill
		for runCtx.Err() == nil {
			if bargedIn.Load() {
				if eng.PlaybackRing().Available() < cfg.FrameSize*8 {
					eng.WritePlayback(zeros)
					continue
				}
				time.Sleep(sliceDur / 4)
				continue
			}
			if eng.PlaybackRing().Available() < cfg.FrameSize*32 {
				for i := range chunk {
					chunk[i] = assistantPCM[pos%len(assistantPCM)]
					pos++
				}
				n := eng.WritePlayback(chunk)
				streamed += n
				continue
			}
			time.Sleep(sliceDur / 4)
		}
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		buf := make([]float32, cfg.FrameSize)
		for runCtx.Err() == nil {
			n := eng.ReadCapture(buf)
			if n > 0 {
				capturedSamples.Add(uint64(n))
				if !bargedIn.Load() {
					if r := ondeviceasr.RMS(buf[:n]); r > math.Float32frombits(preRMSBits.Load()) {
						preRMSBits.Store(math.Float32bits(r))
					}
				}
			} else {
				time.Sleep(time.Millisecond)
			}
		}
	}()

	time.Sleep(100 * time.Millisecond)

	preStats := eng.Stats()
	queuedBefore := eng.PlaybackRing().Available()
	bargedIn.Store(true)
	ev, ok := ctrl.HandleTranscript(ondeviceasr.TranscriptEvent{
		Text:  "stop hold on",
		Final: false,
	})
	queuedAfter := eng.PlaybackRing().Available()
	if !ok {
		cancel()
		wg.Wait()
		_ = eng.Stop()
		return bargeInRun{}, fmt.Errorf("expected keyword barge-in to trigger")
	}

	stats := eng.Stats()
	stats.PlaybackUnderruns = preStats.PlaybackUnderruns
	stats.PlaybackOverruns = preStats.PlaybackOverruns
	cancel()
	wg.Wait()
	_ = eng.Stop()

	eng.WritePlayback(assistantPCM[:cfg.FrameSize*2])
	eng.PlaybackRing().Flush()
	postSlice := make([]float32, cfg.FrameSize)
	eng.RenderSlice(postSlice, nil)

	return bargeInRun{
		Label:             "keyword-partial",
		Event:             ev,
		Stats:             stats,
		PreBargeInRMS:     math.Float32frombits(preRMSBits.Load()),
		PostFlushRMS:      ondeviceasr.RMS(postSlice),
		AssistantStreamed: streamed,
		CapturedSamples:   capturedSamples.Load(),
		QueuedBeforeFlush: queuedBefore,
		QueuedAfterFlush:  queuedAfter,
	}, nil
}

// loudestWindow returns the contiguous window of size winLen with maximum RMS.
func loudestWindow(samples []float32, winLen int) []float32 {
	if len(samples) <= winLen || winLen <= 0 {
		return samples
	}
	step := max(winLen/4, 1)
	bestOff := 0
	var bestRMS float32
	for off := 0; off+winLen <= len(samples); off += step {
		if r := ondeviceasr.RMS(samples[off : off+winLen]); r > bestRMS {
			bestRMS = r
			bestOff = off
		}
	}
	return samples[bestOff : bestOff+winLen]
}

// alignedSNR finds the sample lag (refined to 0.05-sample accuracy) minimizing
// MSE between ref and dec, returning SNR in dB and the integer lag.
func alignedSNR(ref, dec []float32, maxLag int) (snrDB float64, bestLag int) {
	n := min(len(ref), len(dec))
	if n < 2048 {
		return math.Inf(-1), 0
	}
	if maxLag > n/4 {
		maxLag = n / 4
	}
	start := maxLag + 256
	end := n - maxLag - 256
	if start >= end {
		start = 256
		end = n - maxLag - 1
	}
	if start >= end {
		return math.Inf(-1), 0
	}

	bestErr := math.Inf(1)
	for lag := 0; lag <= maxLag; lag++ {
		var errSum float64
		for i := start; i < end; i += 4 {
			d := float64(ref[i]) - float64(dec[i+lag])
			errSum += d * d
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
		if s := snrAtFracLag(ref, dec, start, end, lag); s > bestSNR {
			bestSNR = s
			bestFrac = lag
		}
	}
	return bestSNR, int(math.Round(bestFrac))
}

func snrAtFracLag(ref, dec []float32, start, end int, lag float64) float64 {
	li := int(math.Floor(lag))
	frac := lag - float64(li)
	if start >= end || start+li < 0 || end+li+1 >= len(dec) {
		return math.Inf(-1)
	}
	var sigPow, errPow float64
	for i := start; i < end; i++ {
		j := i + li
		r := float64(ref[i])
		d := (1-frac)*float64(dec[j]) + frac*float64(dec[j+1])
		diff := r - d
		sigPow += r * r
		errPow += diff * diff
	}
	if sigPow == 0 {
		return 0
	}
	if errPow == 0 {
		return 100
	}
	return 10 * math.Log10(sigPow/errPow)
}

func meanFloat64(xs []float64) float64 {
	if len(xs) == 0 {
		return 0
	}
	var sum float64
	for _, x := range xs {
		sum += x
	}
	return sum / float64(len(xs))
}

func percentileFloat64(xs []float64, p int) float64 {
	if len(xs) == 0 {
		return 0
	}
	cp := slices.Clone(xs)
	slices.Sort(cp)
	idx := (len(cp) * p) / 100
	if idx >= len(cp) {
		idx = len(cp) - 1
	}
	return cp[idx]
}

func printReport(rep pipelineReport, cfg pipelineConfig) {
	fmt.Printf("=== Stage 1: Host Audio & Speech Probe (Read-Only, Zero TCC Prompts) ===\n")
	fmt.Printf("CoreAudio devices:      %d (defaultIn=%d defaultOut=%d)\n",
		len(rep.AudioHost.Devices), rep.AudioHost.DefaultInputID, rep.AudioHost.DefaultOutputID)
	fmt.Printf("Mic TCC permission:     %s\n", rep.AudioHost.MicPermission)
	fmt.Printf("VoiceProcessingIO AU:   %v (AVAudioIONode=%v, CATap=%v)\n",
		rep.AudioHost.VoiceProcessingIOAvailable,
		rep.AudioHost.AVAudioVoiceProcessingAvailable,
		rep.AudioHost.SystemTapAvailable)
	fmt.Printf("x/workgroup available:  %v (max_parallel_threads=%d, device_wg=%v)\n",
		rep.AudioHost.WorkgroupAvailable, rep.AudioHost.MaxParallelThreads, rep.AudioHost.DeviceWorkgroupAvailable)
	fmt.Printf("Speech ASR (%s):     auth=%s available=%v on_device=%v native_rate=%.0fHz locales=%d\n",
		rep.ASRHost.Locale, rep.ASRHost.AuthStatus, rep.ASRHost.Available,
		rep.ASRHost.SupportsOnDevice, rep.ASRHost.NativeSampleRate, len(rep.ASRHost.SupportedLocales))

	fmt.Printf("\n=== Stage 2: Speech Synthesis & x/ondeviceasr PCM Bridge ===\n")
	fmt.Printf("Assistant TTS:          %d samples (%.2fs @ %d Hz, source=%s)\n",
		rep.AssistantSamples, float64(rep.AssistantSamples)/float64(cfg.SampleRate), cfg.SampleRate, rep.AssistantSource)
	fmt.Printf("User barge-in:          %d samples (%.2fs @ %d Hz, source=%s)\n",
		rep.UserSamples, float64(rep.UserSamples)/float64(cfg.SampleRate), cfg.SampleRate, rep.UserSource)
	fmt.Printf("AVAudioPCMBuffer bridge:%d samples @ %.0f Hz, max_err=%.1e, elapsed=%v\n",
		rep.PCMBridge.SampleCount, rep.PCMBridge.SampleRate, rep.PCMBridge.MaxAbsError,
		rep.PCMBridge.Elapsed.Round(time.Microsecond))

	fmt.Printf("\n=== Stage 3: AudioToolbox 24 kHz Codec Streaming (x/audiocodec) ===\n")
	for _, c := range rep.Codecs {
		fmt.Printf("%-4s  frame=%-4d  bitrate=%-5d bps  pkts=%-3d  ratio=%5.2fx  snr=%5.2f dB (lag=%d)  frame_lat: p50=%5.1f µs p95=%5.1f µs (enc=%.1f µs dec=%.1f µs)\n",
			c.Codec, c.FrameSize, c.ActualBitRate, c.Packets, c.CompressionX,
			c.SNRDB, c.AlignLagFrames, c.P50FrameUs, c.P95FrameUs, c.P50EncodeUs, c.P50DecodeUs)
	}

	fmt.Printf("\n=== Stage 4: Full-Duplex Playback & Barge-In Flush-to-Silence (x/duplexaudio + x/ondeviceasr) ===\n")
	fmt.Printf("Playback source:        %s-decoded assistant TTS @ %d Hz mono, frame=%d (%.2f ms/slice), workgroup=%v\n",
		rep.PrimaryCodec, cfg.SampleRate, cfg.FrameSize, float64(cfg.FrameSize)*1000/float64(cfg.SampleRate), cfg.Workgroup)
	for _, r := range []bargeInRun{rep.EnergyBargeIn, rep.KeywordBargeIn} {
		detail := fmt.Sprintf("rms=%.3f", r.Event.RMS)
		if r.Event.Reason == "keyword" {
			detail = fmt.Sprintf("keyword=%q transcript=%q", r.Event.Keyword, r.Event.Transcript)
		}
		fmt.Printf("[%s] reason=%-7s (%s)  flush_latency=%6.3f ms (%v)  underruns=%d  overruns=%d  workgroup=%v  callbacks=%d  pre_rms=%.3f -> post_flush_rms=%.3f\n",
			r.Label, r.Event.Reason, detail,
			float64(r.Event.FlushLatency.Microseconds())/1000.0,
			r.Event.FlushLatency.Round(time.Microsecond),
			r.Stats.PlaybackUnderruns, r.Stats.PlaybackOverruns,
			r.Stats.WorkgroupActive, r.Stats.RenderCallbacks,
			r.PreBargeInRMS, r.PostFlushRMS)
	}
}
