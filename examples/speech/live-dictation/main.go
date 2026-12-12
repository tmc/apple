//go:build darwin

// Command live-dictation demonstrates zero-cgo on-device speech recognition
// with Apple's Speech framework (x/ondeviceasr), AVAudioPCMBuffer streaming,
// and full-duplex barge-in voice control (x/duplexaudio).
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/tmc/apple/speech"
	"github.com/tmc/apple/x/duplexaudio"
	"github.com/tmc/apple/x/ondeviceasr"
)

type config struct {
	locale   string
	demo     bool
	file     string
	phrase   string
	keywords []string
	timeout  time.Duration
}

func main() {
	locale := flag.String("locale", "en-US", "BCP-47 locale identifier for SFSpeechRecognizer")
	demo := flag.Bool("demo", true, "run self-contained on-device ASR + duplex barge-in demo")
	file := flag.String("file", "", "optional audio file (WAV/AIFF/M4A) to transcribe on-device")
	phrase := flag.String("phrase", "Testing on device speech recognition. Please stop now.", "phrase to synthesize in -demo mode")
	keywords := flag.String("keywords", "stop,cancel,hold on", "comma-separated barge-in keywords")
	timeout := flag.Duration("timeout", 15*time.Second, "recognition timeout")
	flag.Parse()

	var kws []string
	for _, kw := range strings.Split(*keywords, ",") {
		kw = strings.TrimSpace(kw)
		if kw != "" {
			kws = append(kws, kw)
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()

	cfg := config{
		locale:   *locale,
		demo:     *demo,
		file:     *file,
		phrase:   *phrase,
		keywords: kws,
		timeout:  *timeout,
	}
	if err := run(ctx, cfg, os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "live-dictation: %v\n", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, cfg config, w io.Writer) error {
	// 1. Probe Speech and DuplexAudio capabilities without triggering TCC prompts.
	asrCaps := ondeviceasr.Probe(cfg.locale)
	audioCaps := duplexaudio.Probe()

	fmt.Fprintf(w, "== Host Probe ==\n")
	fmt.Fprintf(w, "speech.locale            : %s\n", asrCaps.Locale)
	fmt.Fprintf(w, "speech.available         : %v\n", asrCaps.Available)
	fmt.Fprintf(w, "speech.supports_on_device: %v\n", asrCaps.SupportsOnDevice)
	fmt.Fprintf(w, "speech.auth_status       : %s\n", asrCaps.AuthStatus)
	fmt.Fprintf(w, "speech.native_sample_rate: %.0f Hz\n", asrCaps.NativeSampleRate)
	fmt.Fprintf(w, "speech.supported_locales : %d\n", len(asrCaps.SupportedLocales))
	fmt.Fprintf(w, "audio.devices            : %d (in=%v out=%v mic_auth=%s)\n",
		len(audioCaps.Devices), audioCaps.HasInputDevice, audioCaps.HasOutputDevice, audioCaps.MicPermission)
	fmt.Fprintf(w, "audio.voice_processing_io: %v (workgroup=%v)\n",
		audioCaps.VoiceProcessingIOAvailable, audioCaps.WorkgroupAvailable)

	opts := ondeviceasr.DefaultOptions()
	opts.ContextualStrings = cfg.keywords
	rec, err := ondeviceasr.NewRecognizer(cfg.locale, &opts)
	if err != nil {
		return fmt.Errorf("create recognizer: %w", err)
	}
	defer rec.Close()

	// Optional explicit file transcription mode.
	if cfg.file != "" {
		fmt.Fprintf(w, "\n== File Transcription (%s) ==\n", cfg.file)
		ev, err := rec.TranscribeFile(ctx, cfg.file)
		if err != nil {
			if errors.Is(err, ondeviceasr.ErrNotAuthorized) {
				fmt.Fprintf(w, "status: skipped (%v)\n", err)
				return nil
			}
			return err
		}
		printEvent(w, ev)
		return nil
	}

	if !cfg.demo {
		return nil
	}

	// 2. Synthesize a 16 kHz PCM16 speech fixture (via macOS `say`, with tone fallback).
	tmpDir, err := os.MkdirTemp("", "live-dictation-*")
	if err != nil {
		return fmt.Errorf("create temp dir: %w", err)
	}
	defer os.RemoveAll(tmpDir)

	wavPath := filepath.Join(tmpDir, "utterance.wav")
	source, err := synthesizeSpeechWAV(ctx, wavPath, cfg.phrase, 16000)
	if err != nil {
		return fmt.Errorf("synthesize fixture: %w", err)
	}

	samples, sampleRate, err := ondeviceasr.ReadPCM16WAV(wavPath)
	if err != nil {
		return fmt.Errorf("read synthesized WAV: %w", err)
	}
	dur := time.Duration(float64(len(samples)) / float64(sampleRate) * float64(time.Second))
	fmt.Fprintf(w, "\n== Audio Fixture ==\n")
	fmt.Fprintf(w, "source     : %s\n", source)
	fmt.Fprintf(w, "sample_rate: %d Hz\n", sampleRate)
	fmt.Fprintf(w, "samples    : %d (%v)\n", len(samples), dur.Round(time.Millisecond))
	fmt.Fprintf(w, "rms        : %.4f\n", ondeviceasr.RMS(samples))

	// 3. Exercise full-duplex engine + AVAudioPCMBuffer streaming + barge-in controller.
	eng, err := duplexaudio.NewEngine(duplexaudio.Config{
		SampleRate:   sampleRate,
		Channels:     1,
		FrameSize:    256,
		Workgroup:    audioCaps.WorkgroupAvailable,
		Mode:         duplexaudio.ModeLoopback,
		LoopbackEcho: true,
	})
	if err != nil {
		return fmt.Errorf("create duplex engine: %w", err)
	}
	defer eng.Close()

	if err := eng.Start(ctx); err != nil {
		return fmt.Errorf("start duplex engine: %w", err)
	}
	defer eng.Stop()

	ctrl := ondeviceasr.NewBargeInController(eng, ondeviceasr.BargeInConfig{
		Keywords:        cfg.keywords,
		EnergyThreshold: 0.05,
		Cooldown:        50 * time.Millisecond,
	})

	// Feed simulated TTS playback audio into the duplex engine so barge-in has
	// active queued audio to flush.
	ttsTone := makeTone(sampleRate, 440, 0.25, 200*time.Millisecond)
	queued := eng.WritePlayback(ttsTone)

	fmt.Fprintf(w, "\n== On-Device ASR & Barge-In Pipeline ==\n")
	if asrCaps.AuthStatus == ondeviceasr.AuthAuthorized && asrCaps.Available && asrCaps.SupportsOnDevice {
		// Real on-device file recognition.
		fileEv, err := rec.TranscribeFile(ctx, wavPath)
		if err != nil {
			fmt.Fprintf(w, "file_asr   : error (%v)\n", err)
		} else {
			fmt.Fprintf(w, "file_asr   : %q (final=%v latency=%v segments=%d)\n",
				fileEv.Text, fileEv.Final, fileEv.Latency.Round(time.Millisecond), len(fileEv.Segments))
		}

		// Real on-device streaming recognition with chunked AVAudioPCMBuffer input.
		sess, err := rec.StartStream(ctx, float64(sampleRate))
		if err != nil {
			return fmt.Errorf("start stream: %w", err)
		}
		defer sess.Close()

		var bargeTriggered bool
		err = streamAudio(ctx, sess, samples, func(ev ondeviceasr.TranscriptEvent) {
			printEvent(w, ev)
			if !bargeTriggered {
				if bi, ok := ctrl.HandleTranscript(ev); ok {
					bargeTriggered = true
					fmt.Fprintf(w, "barge_in   : reason=%s keyword=%q flush_latency=%v queued_before=%d queued_after=%d\n",
						bi.Reason, bi.Keyword, bi.FlushLatency, queued, eng.PlaybackRing().Available())
				}
			}
		})
		if err != nil {
			return fmt.Errorf("stream audio: %w", err)
		}
	} else {
		// Headless/unauthorized path: honestly report Speech TCC status while
		// still exercising AVAudioPCMBuffer -> SFSpeechAudioBufferRecognitionRequest
		// and x/duplexaudio barge-in flush-to-silence end-to-end.
		fmt.Fprintf(w, "asr_status : not_authorized (Speech TCC=%s); live recognition skipped without prompting\n", asrCaps.AuthStatus)
		fmt.Fprintf(w, "asr_hint   : grant Speech Recognition permission to run live SFSpeechRecognizer tasks\n")

		// Verify live AVAudioPCMBuffer creation and SFSpeechAudioBufferRecognitionRequest ingestion.
		req := speech.NewSFSpeechAudioBufferRecognitionRequest()
		if req.ID == 0 {
			return fmt.Errorf("failed to allocate SFSpeechAudioBufferRecognitionRequest")
		}
		req.SetRequiresOnDeviceRecognition(true)
		req.SetShouldReportPartialResults(true)
		req.SetAddsPunctuation(true)

		const chunkFrames = 1600
		chunksAppended := 0
		for off := 0; off < len(samples); off += chunkFrames {
			end := off + chunkFrames
			if end > len(samples) {
				end = len(samples)
			}
			pcmBuf, err := ondeviceasr.PCMBufferFromFloat32(samples[off:end], float64(sampleRate))
			if err != nil {
				req.Release()
				return fmt.Errorf("PCMBufferFromFloat32: %w", err)
			}
			req.AppendAudioPCMBuffer(pcmBuf)
			pcmBuf.Release()
			chunksAppended++
		}
		req.EndAudio()
		req.Release()
		fmt.Fprintf(w, "pcm_bridge : appended %d AVAudioPCMBuffer chunks (%d frames) to SFSpeechAudioBufferRecognitionRequest\n",
			chunksAppended, len(samples))

		// Exercise keyword barge-in on simulated partial transcript from the phrase.
		if bi, ok := ctrl.HandleTranscript(ondeviceasr.TranscriptEvent{
			Text:  cfg.phrase,
			Final: false,
		}); ok {
			fmt.Fprintf(w, "barge_in   : reason=%s keyword=%q flush_latency=%v queued_before=%d queued_after=%d\n",
				bi.Reason, bi.Keyword, bi.FlushLatency, queued, eng.PlaybackRing().Available())
		}

		// Re-queue playback and exercise RMS energy barge-in on the fixture audio.
		time.Sleep(60 * time.Millisecond)
		queued2 := eng.WritePlayback(ttsTone)
		if bi, ok := ctrl.HandleAudio(samples); ok {
			fmt.Fprintf(w, "barge_in   : reason=%s rms=%.4f flush_latency=%v queued_before=%d queued_after=%d\n",
				bi.Reason, bi.RMS, bi.FlushLatency, queued2, eng.PlaybackRing().Available())
		}
	}

	stats := eng.Stats()
	fmt.Fprintf(w, "\n== Duplex Engine Stats ==\n")
	fmt.Fprintf(w, "mode=%s workgroup=%v callbacks=%d barge_ins=%d last_flush=%v max_flush=%v\n",
		stats.Mode, stats.WorkgroupActive, stats.RenderCallbacks, stats.BargeInCount,
		stats.LastBargeInLatency, stats.MaxBargeInLatency)
	return nil
}

type audioStream interface {
	WriteFloat32([]float32) error
	EndAudio() error
	Events() <-chan ondeviceasr.TranscriptEvent
}

// Pace writes alongside callbacks so a terminal result stops input immediately.
func streamAudio(ctx context.Context, s audioStream, samples []float32, handle func(ondeviceasr.TranscriptEvent)) error {
	const chunkFrames = 1600 // 100 ms at 16 kHz
	timer := time.NewTimer(0)
	defer timer.Stop()
	next := timer.C
	events := s.Events()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case ev, ok := <-events:
			if !ok {
				if err := ctx.Err(); err != nil {
					return err
				}
				return errors.New("stream closed without a final transcript")
			}
			if ev.Err != nil {
				return ev.Err
			}
			handle(ev)
			if ev.Final {
				return nil
			}
		case <-next:
			if err := ctx.Err(); err != nil {
				return err
			}
			if len(samples) == 0 {
				if err := s.EndAudio(); err != nil {
					return fmt.Errorf("end audio: %w", err)
				}
				next = nil
				continue
			}
			n := min(len(samples), chunkFrames)
			if err := s.WriteFloat32(samples[:n]); err != nil {
				return fmt.Errorf("write audio: %w", err)
			}
			samples = samples[n:]
			timer.Reset(25 * time.Millisecond)
		}
	}
}

func printEvent(w io.Writer, ev ondeviceasr.TranscriptEvent) {
	kind := "partial"
	if ev.Final {
		kind = "final"
	}
	fmt.Fprintf(w, "transcript : [%s] %q (latency=%v segments=%d)\n",
		kind, ev.Text, ev.Latency.Round(time.Millisecond), len(ev.Segments))
}

func synthesizeSpeechWAV(ctx context.Context, wavPath, phrase string, sampleRate int) (string, error) {
	if sayBin, err := exec.LookPath("say"); err == nil {
		sayCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
		defer cancel()
		dataFmt := fmt.Sprintf("LEI16@%d", sampleRate)
		cmd := exec.CommandContext(sayCtx, sayBin, "-o", wavPath, "--file-format=WAVE", "--data-format="+dataFmt, phrase)
		if err := cmd.Run(); err == nil {
			if info, statErr := os.Stat(wavPath); statErr == nil && info.Size() > 44 {
				return fmt.Sprintf("macOS say (%s)", dataFmt), nil
			}
		}
	}
	// Deterministic fallback if `say` is unavailable or slow in the environment.
	tone := makeTone(sampleRate, 440, 0.25, 500*time.Millisecond)
	if err := ondeviceasr.WritePCM16WAV(wavPath, sampleRate, tone); err != nil {
		return "", err
	}
	return "synthetic 440 Hz tone fallback", nil
}

func makeTone(sampleRate int, freqHz float64, amp float32, dur time.Duration) []float32 {
	n := int(float64(sampleRate) * dur.Seconds())
	out := make([]float32, n)
	for i := range out {
		out[i] = amp * float32(math.Sin(2*math.Pi*freqHz*float64(i)/float64(sampleRate)))
	}
	return out
}
