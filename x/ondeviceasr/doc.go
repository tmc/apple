//go:build darwin

// Package ondeviceasr provides zero-cgo on-device speech recognition on macOS
// using Apple's Speech framework ([speech.SFSpeechRecognizer]), [avfaudio]
// PCM buffers, and [x/duplexaudio] barge-in voice control.
//
// The package is organized around four pieces:
//
//   - [Probe]: a strictly read-only host capability probe that inspects
//     speech recognizer availability, on-device model support, TCC
//     authorization status, native sample rate, and supported locales without
//     triggering an interactive permission modal.
//   - [Recognizer]: wraps [speech.SFSpeechRecognizer] on a background
//     [foundation.OperationQueue] so recognition callbacks work in headless CLI
//     programs without an AppKit run loop. It supports file transcription via
//     [Recognizer.TranscribeFile] and streaming PCM recognition via
//     [Recognizer.StartStream].
//   - PCM and WAV helpers: [PCMBufferFromFloat32], [Float32FromPCMBuffer],
//     [WritePCM16WAV], [ReadPCM16WAV], and [ResampleLinear] bridge float32
//     audio streams from [x/duplexaudio] into [avfaudio.AVAudioPCMBuffer] and
//     standard 16-bit PCM WAV files.
//   - [BargeInController]: connects streaming partial/final [TranscriptEvent]
//     results and optional voice-activity RMS energy triggers to
//     [duplexaudio.Engine.BargeIn] for instant playback flush-to-silence.
//
// Zero values of [Recognizer], [Session], and [BargeInController] are not
// usable; construct them with [NewRecognizer], [Recognizer.StartStream], and
// [NewBargeInController].
//
// Basic usage:
//
//	caps := ondeviceasr.Probe("en-US")
//	if caps.AuthStatus != ondeviceasr.AuthAuthorized || !caps.SupportsOnDevice {
//		log.Printf("speech unavailable: auth=%s on_device=%v", caps.AuthStatus, caps.SupportsOnDevice)
//		return
//	}
//	rec, err := ondeviceasr.NewRecognizer("en-US", nil)
//	if err != nil {
//		log.Fatal(err)
//	}
//	defer rec.Close()
//
//	ev, err := rec.TranscribeFile(ctx, "utterance.wav")
//	if err != nil {
//		log.Fatal(err)
//	}
//	fmt.Println(ev.Text)
package ondeviceasr
