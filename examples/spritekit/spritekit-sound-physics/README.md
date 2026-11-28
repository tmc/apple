# spritekit-sound-physics

60fps Metal-backed SpriteKit physics and particle visualizer driven by real-time Accelerate vDSP FFT frequency bands from an internal AVFAudio synthesized groove.

## Usage

```sh
# Launch the interactive 60fps AppKit + SpriteKit window (no mic permissions required)
go run ./examples/spritekit/spritekit-sound-physics

# Render offscreen via Metal SKRenderer + offline AVAudioEngine and print FFT/frame stats
go run ./examples/spritekit/spritekit-sound-physics -headless
go run ./examples/spritekit/spritekit-sound-physics -headless -frames 45 -out /tmp/frame.png
```

## Notes

- Zero CGo, zero TCC permissions required (uses an internal synthesized groove instead of microphone capture).
- Computes 8 logarithmic frequency bands per frame with `accelerate.VDSP_hann_window`, `VDSP_fft_zrip`, and `VDSP_zvabs`.
- Drives 8 glowing `SKShapeNode` physics orbs and a `SKEmitterNode` spark fountain.
