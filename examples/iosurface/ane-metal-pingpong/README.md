# ane-metal-pingpong

Zero-copy Apple Neural Engine (ANE) ↔ Metal GPU ping-pong synchronization over shared `IOSurface` memory using `MTLSharedEvent`, built with purego bindings (zero cgo).

## What it does

1. **Package-backed ANE model (`nnproto` → `coremlcompiler.CompileMLModelAtURL` → `x/ane`)**:
   Compiles a CoreML 1×1 convolution with exact diagonal weights `W = 2·I` over `[1, C, 1, W]` float16 tensors. Multiplying generation-stamped integers in `[1..516]` by 2 produces exact integers in `[2..1032]` (within IEEE 754 float16's exact integer range `[0..2048]`) while proving the ANE actually computed on the buffer.
2. **Zero-copy `IOSurface` ↔ `MTLBuffer` + `MTLSharedEvent` pool (`x/zerocopy.SurfacePool`)**:
   Uses `zerocopy.SurfacePool` to wrap the ANE model's input and output `IOSurface` allocations directly as zero-copy `MTLBuffer` slabs (`SurfacePool.Wrap` → `NewBufferWithBytesNoCopy`, `MTLResourceStorageModeShared`) and provide the bridged `MTLSharedEvent` / Mach port. Runs `SurfaceSlab.Verify()` (`x/zerocopy.Check`) to prove both surfaces alias the exact same physical pages as Metal, and that the impostor control's separate `MTLBuffer`s do not.
3. **Torn-read & checksum visibility oracle (with negative control)**:
   A Metal compute kernel stamps every 64-byte cache line with a generation counter. After ANE evaluation, a Metal verify kernel checks every 64-byte cache line on the GPU, classifying each line as **current**, **stale** (previous generation), or **torn** (partial write visibility within a cache line), and computes a 64-bit weighted digest over all elements. Before benchmarking, a negative control injects 1 stale line and 1 torn line and asserts that the oracle detects both and fails the digest check.
4. **Three benchmark arms** (reporting p50 / p95 / p99 round-trip latency in µs):
   - **`shared-event (zero-copy)`**: Metal writer commits `write_gen_f16` + `EncodeSignalEventValue(sigGPU)`; Metal reader commits `EncodeWaitForEventValue(sigANE)` + `verify_gen_f16`; ANE executes `evalBidirectional` waiting on `sigGPU` and signaling `sigANE` in hardware.
   - **`cpu-wait (zero-copy)`**: Same zero-copy `IOSurface`-backed `MTLBuffer`s and compute kernels, synchronized by host `WaitUntilCompleted` / `Eval` between stages.
   - **`impostor (memcpy)`**: Separate non-aliased `MTLBuffer`s with explicit CPU `copy()` into the ANE input `IOSurface` and out of the ANE output `IOSurface` on every iteration.

## Running

```sh
go test -v -count=1 ./examples/iosurface/ane-metal-pingpong
go run ./examples/iosurface/ane-metal-pingpong -channels 64 -spatial 256 -warmup 20 -iters 200
go run ./examples/iosurface/ane-metal-pingpong -channels 256 -spatial 1024 -warmup 10 -iters 100
```

## Live results

Measured on **Apple M4 Max** (128 GiB unified memory), **macOS 26.6.2 (Build 25G83)**:

### 32 KiB tensor (`[1, 64, 1, 256]` fp16, 512 cache lines/pass, 200 measured iters)

| Arm | p50 | p95 | p99 | min | max | Oracle (cur/stale/torn/digestErr) |
|---|---:|---:|---:|---:|---:|---|
| `shared-event (zero-copy)` | 555.8 µs | 1911.8 µs | 5271.4 µs | 320.3 µs | 9961.3 µs | PASS (102400 / 0 / 0 / 0) |
| `cpu-wait (zero-copy)` | 438.9 µs | 723.1 µs | 1076.2 µs | 345.5 µs | 1772.6 µs | PASS (102400 / 0 / 0 / 0) |
| `impostor (memcpy)` | 498.0 µs | 2085.8 µs | 19574.6 µs | 310.5 µs | 32372.8 µs | PASS (102400 / 0 / 0 / 0) |

### 512 KiB tensor (`[1, 256, 1, 1024]` fp16, 8,192 cache lines/pass, 100 measured iters)

| Arm | p50 | p95 | p99 | min | max | Oracle (cur/stale/torn/digestErr) |
|---|---:|---:|---:|---:|---:|---|
| `shared-event (zero-copy)` | 437.5 µs | 749.8 µs | 943.0 µs | 337.7 µs | 1229.8 µs | PASS (819200 / 0 / 0 / 0) |
| `cpu-wait (zero-copy)` | 456.0 µs | 867.8 µs | 1418.8 µs | 374.7 µs | 2641.5 µs | PASS (819200 / 0 / 0 / 0) |
| `impostor (memcpy)` | 499.1 µs | 941.4 µs | 1460.7 µs | 394.9 µs | 2124.5 µs | PASS (819200 / 0 / 0 / 0) |

All arms passed `x/zerocopy` aliasing verification, the oracle negative control (`stale=1, torn=1, mismatched=33`), and zero stale/torn/digest errors across all verified cache lines.

## macOS 26.6.2 notes

- **Completion handler required on shared-event `ANERequest`s**: On macOS 26.6.2 (25G83), `_ANEProgramForEvaluation processRequest:model:qos:qIndex:modelStringID:options:returnValue:error:` invokes the request's `completionHandler` block unconditionally when `_ANESharedEvents` is attached; omitting it causes `EXC_BAD_ACCESS` at `0x10` (`block->invoke`). `x/ane` (`Model.EvalBidirectionalEvents`, `EvalWithSignal`, `EvalWithWait`, and `MultiSurfaceEvalPlan`) attaches a retained completion handler via `ANERequest.SetCompletionHandlerRetained`, so the example calls `Model.EvalBidirectionalEvents` directly.
- **`kANEFEnableFWToFWSignal`**: Kept `false` by default (`-fwtofw=false`); `kANEFDisableIOFencesUseSharedEventsKey` is enabled.
- **Small vs. larger tensors**: Because `_ANESharedWaitEvent` / `_ANESharedSignalEvent` encode per-iteration event values inside a fresh `_ANERequest` (with per-request `MapIOSurfaces`/`UnmapIOSurfaces`), the fixed request-setup cost is visible at 32 KiB (`shared-event` p50 555.8 µs vs `cpu-wait` 438.9 µs). At 512 KiB, `shared-event` zero-copy outperforms both `cpu-wait` and `impostor (memcpy)` at p50, p95, and p99.
