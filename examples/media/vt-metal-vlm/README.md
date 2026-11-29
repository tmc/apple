# vt-metal-vlm

Zero-cgo (`CGO_ENABLED=0`) hardware video decode to Metal VLM preprocessing
pipeline on macOS using `videotoolbox`, `coremedia`, `corevideo`, `iosurface`,
and `metal`.

## Pipeline

```
synthetic BGRA frames
  -> VTCompressionSession (hardware HEVC / H.264 encode)
  -> VTDecompressionSession (hardware decode -> IOSurface-backed BGRA CVPixelBuffer)
  -> NewTextureWithDescriptorIosurfacePlane (zero-copy IOSurface -> MTLTexture)
  -> Metal compute kernel (bilinear resize + CLIP RGB normalize -> [3, N, N] FP32 tensor)
```

For every decoded frame, the program also runs a CPU-copy control path
(`CVPixelBufferLockBaseAddress` -> row copy into Go slice ->
`ReplaceRegionMipmapLevelWithBytesBytesPerRow` -> same Metal compute kernel)
and checks element-wise numerical parity between both tensors.

## Usage

```sh
CGO_ENABLED=0 go run ./examples/media/vt-metal-vlm
CGO_ENABLED=0 go run ./examples/media/vt-metal-vlm -codec h264
CGO_ENABLED=0 go run ./examples/media/vt-metal-vlm -width 3840 -height 2160 -frames 15 -codec hevc
```

Flags:

- `-width` (default `1920`): video frame width
- `-height` (default `1080`): video frame height
- `-vlm-size` (default `384`): square VLM tensor size (`[3, N, N]` float32)
- `-frames` (default `30`): number of synthetic frames to encode, decode, and preprocess
- `-codec` (default `hevc`): `hevc` or `h264`

## Tests

```sh
CGO_ENABLED=0 go test -v -count=1 ./examples/media/vt-metal-vlm
```

Tests both HEVC and H.264 end-to-end, asserting:

- Non-zero `IOSurface` ID on decoded `CVPixelBuffer`s
- Bit-for-bit parity (`max_abs_diff <= 1e-6`, measured `0`) between the zero-copy
  `IOSurface -> MTLTexture` path and the CPU-readback + upload control
- Distinct normalized tensors across frames (`distinct_tensors`) and RGB quadrant
  dominance survival through hardware encode -> decode -> Metal normalization

## Measured Results

Measured on **Apple M4 Max** (macOS 26.6.2, `CGO_ENABLED=0`, VLM output `[3, 384, 384]` float32 = 1.69 MiB/frame, CLIP mean/std normalization):

| Workload | Codec | HW Decode | Encode (µs / FPS) | Decode (µs / FPS) | Zero-Copy + Metal (µs / FPS / GPU) | CPU-Copy + Metal (µs / FPS / GPU) | Speedup | Max Abs Diff |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| 1920x1080 x 30 | HEVC (`hvc1`) | true | 974.2 µs / 1026.5 | 2662.4 µs / 375.6 | 737.2 µs / 1356.5 (GPU 42.1 µs) | 1286.4 µs / 777.3 (GPU 62.6 µs) | **1.75x** | `0` |
| 1920x1080 x 30 | H.264 (`avc1`) | true | 627.0 µs / 1594.9 | 2623.9 µs / 381.1 | 734.1 µs / 1362.2 (GPU 36.3 µs) | 1270.1 µs / 787.3 (GPU 49.8 µs) | **1.73x** | `0` |
| 3840x2160 x 15 | HEVC (`hvc1`) | true | 2198.3 µs / 454.9 | 6564.5 µs / 152.3 | 1079.2 µs / 926.6 (GPU 57.7 µs) | 4207.5 µs / 237.7 (GPU 71.5 µs) | **3.90x** | `0` |

All runs reported `pixel_format=BGRA`, non-zero `IOSurface` IDs (`first_id=204`),
`quadrant_rgb_ok=true`, and 100% distinct tensors across frames (`30/30` at 1080p,
`15/15` at 4K).

## Implementation Notes

- Destination pixel buffers request `kCVPixelBufferIOSurfacePropertiesKey` (empty
  dictionary) and `kCVPixelBufferMetalCompatibilityKey = true`, ensuring
  VideoToolbox decodes directly into IOSurface-backed buffers.
- `VTDecompressionSessionCreate` registers the decode callback via
  `VTDecompressionOutputCallbackRecord.SetDecompressionOutputCallback` and
  `purego.NewCallback`, avoiding ObjC block encoding of `CMTime` structs while
  remaining 100% `CGO_ENABLED=0`.
- Each decoded `IOSurface` is bound directly to a `MTLPixelFormatBGRA8Unorm`
  texture via `MTLDevice.NewTextureWithDescriptorIosurfacePlane` and released
  after GPU completion.
