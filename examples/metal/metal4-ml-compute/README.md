# metal4-ml-compute

Zero-cgo evaluation of the Metal 4 compute/ML fast path using
`github.com/tmc/apple/x/metal4` (`Probe`, `CommandContext`, `AllocatorPool`,
`MTL4ArgumentTable`, `MTLResidencySet`, `MTL4ComputeCommandEncoder`, `MTLTensor`,
and `MTL4MachineLearningCommandEncoder`) compared side-by-side against a Metal 3
`MTLCommandBuffer` baseline on a decode-loop micro-step.

## Workload

Each decode micro-step executes `L` layers (default `L=4`, `batch=1`, `hidden=4096`,
8 compute dispatches per step) of:

1. `rmsnorm`: per-row RMS normalization with threadgroup parallel reduction.
2. `silu_gate_residual`: SwiGLU-style gating + residual (`silu(norm * gate) * up + x`).

Both paths run the exact same MSL kernels and buffer layouts:

- **Metal 3 baseline**: `MTLCommandQueue` -> per-step `MTLCommandBuffer` ->
  `MTLComputeCommandEncoder` -> per-dispatch `SetBufferWithOffsetAtIndex` ->
  `Commit` + `WaitUntilCompleted`.
- **Metal 4 fast path**: `MTL4CommandQueue` + `MTLResidencySet` (attached once to
  the queue) + pre-populated `MTL4ArgumentTable`s (one `SetArgumentTable` call per
  dispatch) + reusable `MTL4CommandAllocator`s (`Reset()` across N steps) +
  `MTL4ComputeCommandEncoder` with explicit intra-pass `MTLStageDispatch` barriers +
  `MTLSharedEvent` synchronization.

## Usage

```bash
CGO_ENABLED=0 go run ./examples/metal/metal4-ml-compute
CGO_ENABLED=0 go run ./examples/metal/metal4-ml-compute -batch 1 -hidden 4096 -layers 4 -steps 200
CGO_ENABLED=0 go test -v ./examples/metal/metal4-ml-compute
```

## Live Results (Apple M4 Max, macOS 26.6.2)

Recorded on **Apple M4 Max**, **macOS 26.6.2 (Build 25G83)**, **Go 1.27.0 (`darwin/arm64`)**, `CGO_ENABLED=0`:

### Host Capabilities

| Capability | Status |
| --- | --- |
| GPU | Apple M4 Max (Unified Memory: true, Max Buffer: 80.6 GiB) |
| GPU Families | Apple9=true, Metal3=true, Metal4=true |
| `MTL4CommandQueue` / `MTL4CommandAllocator` / `MTL4ArgumentTable` | true / true / true |
| `MTLResidencySet` | true |
| `MTLTensor` (standalone & buffer-backed) | true / true |
| `MTL4MachineLearningCommandEncoder` | true |

### Numerical Parity (`batch=1`, `hidden=4096`, `layers=4`)

- **Metal 3 vs CPU**: `max_abs=2.38e-07`, `max_rel=2.37e-07`
- **Metal 4 vs CPU**: `max_abs=2.38e-07`, `max_rel=2.37e-07`
- **Metal 4 vs Metal 3**: `max_abs=0.00e+00`, `max_rel=0.00e+00` (bit-identical)

### `MTLTensor` & `MTL4MachineLearningCommandEncoder` Probe

- Standalone `MTLTensor` (`4x64` `float32`, `allocated=1024 B`): GPU-side
  `CopyFromTensor...ToTensor` readback verified bit-exact (`exact_match=true`).
- Buffer-backed `MTLTensor` (`MTLBuffer.NewTensorWithDescriptorOffsetError` with
  explicit strides): verified (`true`).
- `MTL4MachineLearningCommandEncoder`: created and ended cleanly on a live
  `MTL4CommandBuffer` (`true`). Full `DispatchNetworkWithIntermediatesHeap`
  requires a compiled CoreML/MIL `MTL4MachineLearningPipelineState` package.

### Decode Micro-Step Latency (`N=200` steps, `warmup=20`, 8 dispatches/step)

| Path | Encode Mean | Step Mean | p50 | p95 | p99 |
| --- | ---: | ---: | ---: | ---: | ---: |
| Metal 3 (sync) | 74.2 µs | 355.1 µs | 337.4 µs | 444.0 µs | 596.6 µs |
| Metal 4 (sync, 1-alloc reuse) | 51.2 µs | 219.1 µs | 206.1 µs | 303.2 µs | 348.8 µs |
| Metal 3 (pipelined) | 68.8 µs | 72.7 µs | 72.7 µs | 72.7 µs | 72.7 µs |
| Metal 4 (pipelined, 3-alloc ring) | 50.1 µs | 71.5 µs | 71.5 µs | 71.5 µs | 71.5 µs |

Key observations for `mlx-go` decode loops:

- **Synchronous decode step (single-token wait)**: Metal 4 is **1.64x faster at p50**
  (`206.1 µs` vs `337.4 µs`) and cuts p99 tail latency by **1.71x** (`348.8 µs` vs
  `596.6 µs`).
- **CPU encode overhead**: Pre-populated `MTL4ArgumentTable` + `MTLResidencySet` +
  `MTL4CommandAllocator.Reset()` reduces per-step CPU encoding from `~74 µs` to
  `~51 µs` (**1.45x faster**), eliminating per-dispatch `setBuffer` and per-step
  command buffer allocation overhead.
- **Zero allocator growth**: `MTL4CommandAllocator.AllocatedSize()` remained flat
  across 200 resets (`582,256 B -> 582,256 B`, delta `0 B` for 1-allocator sync;
  `1,746,768 B -> 1,746,768 B` for the 3-allocator ring).
