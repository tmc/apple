# voice-agent-pipeline

Zero-cgo (`CGO_ENABLED=0`) end-to-end local macOS voice-agent audio front-end
demo composing three pure-Go Apple framework packages with zero TCC permission
prompts:

- [`x/duplexaudio`](../../../x/duplexaudio): `x/workgroup`-pinned lock-free SPSC
  full-duplex float32 ring buffer and instant barge-in flush-to-silence.
- [`x/audiocodec`](../../../x/audiocodec): native macOS `AudioToolbox`
  `AudioConverter` Opus and AAC encode -> packetize -> decode streaming at
  24 kHz.
- [`x/ondeviceasr`](../../../x/ondeviceasr): read-only `SFSpeechRecognizer`
  capability probe (`Probe`), `AVAudioPCMBuffer` bridge
  (`PCMBufferFromFloat32` / `Float32FromPCMBuffer`), and `BargeInController`
  (energy VAD + partial transcript keyword triggers).

## Pipeline Architecture

1. **Stage 1 — Read-Only Host Probe**: calls `duplexaudio.Probe()` and
   `ondeviceasr.Probe("en-US")` to inspect CoreAudio devices, microphone and
   Speech TCC status, `VoiceProcessingIO`, `CATapDescription`, `x/workgroup`,
   and on-device speech availability without triggering interactive macOS
   permission modals.
2. **Stage 2 — Speech Synthesis & PCM Bridge**: synthesizes an assistant TTS
   response and an overlapping user barge-in utterance at 24 kHz mono float32
   via macOS `say` (`--data-format=LEI16@24000`, read with
   `ondeviceasr.ReadPCM16WAV`) with automatic fallback to deterministic
   speech-band formant synthesis (`-synth-only`), then verifies an exact
   `ondeviceasr.PCMBufferFromFloat32` -> `Float32FromPCMBuffer` round-trip.
3. **Stage 3 — AudioToolbox 24 kHz Codec Streaming**: streams the assistant TTS
   response in 20 ms chunks through both **Opus** (480-sample frames) and
   **AAC** (1024-sample frames with magic cookie) at 64 kbps, measuring
   compression ratio, aligned waveform SNR (dB), and per-frame encode/decode
   latency (µs).
4. **Stage 4 — Full-Duplex Playback & Barge-In Flush-to-Silence**: streams the
   decoded assistant audio into an `x/workgroup`-pinned `duplexaudio.Engine`
   (`ModeLoopback`, 128-frame = 5.33 ms slices, `LoopbackEcho: true`), injects
   both an energy-based VAD user interruption (`BargeInController.HandleAudio`)
   and a streaming partial keyword transcript (`"stop hold on"`,
   `BargeInController.HandleTranscript`), and verifies 0 playback underruns,
   0 overruns, and immediate silence (`post_flush_rms = 0.000`).

## Usage

```sh
CGO_ENABLED=0 go run ./examples/media/voice-agent-pipeline
CGO_ENABLED=0 go run ./examples/media/voice-agent-pipeline -synth-only
CGO_ENABLED=0 go run ./examples/media/voice-agent-pipeline -codec aac -bitrate 48000
```

Flags:

- `-rate` (default `24000`): pipeline sample rate in Hz (`16000`, `24000`, `48000`)
- `-frame` (default `128`): duplex render slice size in frames
- `-bitrate` (default `64000`): target codec bitrate in bps
- `-codec` (default `opus`): primary decoded stream fed to duplex playback (`opus` or `aac`)
- `-workgroup` (default `true`): pin duplex audio worker via `x/workgroup`
- `-synth-only` (default `false`): skip macOS `say` and use deterministic speech-band synthesis
- `-assistant-text`: assistant TTS response text
- `-user-text`: overlapping user barge-in utterance text
- `-locale` (default `en-US`): locale for read-only `ondeviceasr.Probe`

## Verification

```sh
CGO_ENABLED=0 go vet ./examples/media/voice-agent-pipeline
CGO_ENABLED=0 go test -v -count=1 -timeout 60s ./examples/media/voice-agent-pipeline
CGO_ENABLED=0 go run ./examples/media/voice-agent-pipeline
```

## Measured Results

Measured on **Apple M4 Max** (macOS 26.6.2, `CGO_ENABLED=0`, 24 kHz mono
float32, 64 kbps codecs, 128-frame = 5.33 ms duplex slices, `x/workgroup`
enabled):

### Host Probe (Read-Only, Zero TCC Prompts)

- CoreAudio devices: `6` (`defaultIn=104`, `defaultOut=98`)
- Microphone TCC: `authorized`; `VoiceProcessingIO`: `true`; `AVAudioIONode`: `true`; `CATapDescription`: `true`
- `x/workgroup`: `true` (`max_parallel_threads=16`, `device_wg=true`)
- `ondeviceasr.Probe("en-US")`: `auth=denied`, `available=true`, `on_device=true`, `native_rate=16000 Hz`, `locales=63`
- `AVAudioPCMBuffer` bridge (`21,600` samples @ 24 kHz): `max_err = 0.0e+00`, `221–365 µs`

### AudioToolbox 24 kHz Codec Streaming (64 kbps Mono)

| Input Source | Codec | Frame | Packets | Compression | Aligned SNR (dB) | Frame Latency p50 (enc / dec) | Frame Latency p95 |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: |
| `macos-say` (4.81 s) | **Opus** | 480 (20 ms) | 241 | **10.00x** | 9.34 dB* | **138.4 µs** (106.4 / 32.0 µs) | 327.5 µs |
| `macos-say` (4.81 s) | **AAC** | 1024 (42.7 ms) | 115 | **11.25x** | **25.61 dB** | **101.9 µs** (87.4 / 14.6 µs) | 4022.6 µs |
| `synthetic-speech-band` (1.80 s) | **Opus** | 480 (20 ms) | 91 | **10.05x** | 5.93 dB* | **136.0 µs** (102.1 / 33.9 µs) | 207.0 µs |
| `synthetic-speech-band` (1.80 s) | **AAC** | 1024 (42.7 ms) | 45 | **22.57x** | **42.22 dB** | **73.5 µs** (63.7 / 11.5 µs) | 94.5 µs |

*\*Note: Opus at 24 kHz uses SILK/hybrid LPC speech coding on low-pitch speech,
which preserves perceptual fidelity while introducing phase shift relative to
the raw waveform; AAC-LC uses MDCT waveform coding and therefore reports higher
sample-aligned time-domain SNR.*

### Full-Duplex Playback & Barge-In Flush-to-Silence (`x/workgroup`-Pinned)

| Scenario | Trigger | Flush-to-Silence Latency | Underruns | Overruns | Pre-Barge-In RMS | Post-Flush RMS |
| --- | --- | ---: | ---: | ---: | ---: | ---: |
| `energy-vad` (`macos-say`) | `HandleAudio` (`rms=0.179`) | **11.39 ms** | **0** | **0** | `0.194` | `0.000` |
| `keyword-partial` (`macos-say`) | `HandleTranscript` (`"stop"`) | **18.59 ms** | **0** | **0** | `0.194` | `0.000` |
| `energy-vad` (`synth-only`) | `HandleAudio` (`rms=0.179`) | **4.35 ms** | **0** | **0** | `0.188` | `0.000` |
| `keyword-partial` (`synth-only`) | `HandleTranscript` (`"stop"`) | **22.60 ms** | **0** | **0** | `0.135` | `0.000` |
