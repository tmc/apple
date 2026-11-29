# coremidi-dls-synth

Polyphonic General MIDI synthesizer built with pure-Go CoreMIDI and AVFAudio (`AVAudioEngine`, `AVAudioUnitSampler`, `AVAudioUnitReverb`) using macOS's built-in `gs_instruments.dls` SoundBank.

## Usage

```sh
# Play a short 4-chord progression (Cmaj7 -> Am7 -> Fmaj7 -> G7)
go run ./examples/coremidi/coremidi-dls-synth

# Choose a General MIDI instrument (e.g. 4 = Electric Piano, 48 = Strings) and reverb mix
go run ./examples/coremidi/coremidi-dls-synth -program 4 -reverb 45

# Expose a virtual CoreMIDI destination ("coremidi-dls-synth") for DAWs or controllers
go run ./examples/coremidi/coremidi-dls-synth -listen

# Render offline (headless, no audio device required) and print peak/RMS stats
go run ./examples/coremidi/coremidi-dls-synth -offline
go run ./examples/coremidi/coremidi-dls-synth -offline -out /tmp/chords.wav
```

## Notes

- Zero CGo, zero TCC permissions required.
- Loads `/System/Library/Components/CoreAudio.component/Contents/Resources/gs_instruments.dls` directly.
