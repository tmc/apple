//go:build darwin

// Package duplexaudio provides lock-free full-duplex float32 audio streaming,
// instant barge-in flush-to-silence, hardware VoiceProcessingIO AEC/AGC
// integration, and [x/workgroup] real-time thread pinning on macOS without cgo.
//
// The package is built around three pieces:
//
//   - [RingBuffer]: a lock-free, zero-allocation single-producer/single-consumer
//     float32 ring buffer with an atomic [RingBuffer.Flush] watermark for
//     sub-microsecond barge-in cancellation.
//   - [Engine]: a full-duplex audio engine supporting 16 kHz, 24 kHz, and 48 kHz
//     float32 streams with [Engine.WritePlayback], [Engine.ReadCapture], and
//     [Engine.BargeIn]. It supports live macOS AudioUnit hardware
//     (kAudioUnitSubType_VoiceProcessingIO or HAL output) as well as a
//     deterministic loopback mode pinned via [workgroup.RunPinned] for headless
//     tests and benchmarks.
//   - [Probe]: a non-blocking host capability probe that inspects CoreAudio
//     devices, microphone TCC authorization status, VoiceProcessingIO and
//     AVAudioIONode availability, CATapDescription system audio tap support,
//     and os_workgroup availability without triggering macOS permission prompts.
//
// Zero values of [RingBuffer] and [Engine] are not usable; construct them with
// [NewRingBuffer] and [NewEngine].
//
// Basic usage:
//
//	eng, err := duplexaudio.NewEngine(duplexaudio.Config{
//		SampleRate:      24000,
//		Channels:        1,
//		VoiceProcessing: true,
//		Workgroup:       true,
//		Mode:            duplexaudio.ModeLoopback,
//		LoopbackEcho:    true,
//	})
//	if err != nil {
//		log.Fatal(err)
//	}
//	defer eng.Close()
//
//	if err := eng.Start(ctx); err != nil {
//		log.Fatal(err)
//	}
//	eng.WritePlayback(samples)
//	latency := eng.BargeIn()
package duplexaudio
