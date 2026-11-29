# metal-energy-roofline

Zero-CGo, zero-`sudo` Apple Silicon GPU energy-roofline microbenchmark built
on `metal`, [`x/metalcounters`](../../../x/metalcounters),
[`x/powersample`](../../../x/powersample) (`libIOReport.dylib`), and
[`x/thermal`](../../../x/thermal).

## What It Does

Compiles an inline MSL compute kernel and sweeps operational intensity from
bandwidth-bound AXPY (`0.17 FLOP/B`) through 4-way FMA chains (`170.67 FLOP/B`)
across three 16 MiB float32 buffers, measuring:

- **GPU throughput** (`GFLOP/s` and `GB/s`) via calibrated `x/metalcounters`
  GPU timestamps (`MTLCounterSampleBuffer`, with `MTLCommandBuffer` fallback)
- **Live GPU power & energy efficiency** (`W` and `mJ/GFLOP`) via unprivileged
  IOReport counters (`x/powersample`)
- **Thermal & power state** via `x/thermal`

## Usage

```sh
CGO_ENABLED=0 go run ./examples/metal/metal-energy-roofline
CGO_ENABLED=0 go run ./examples/metal/metal-energy-roofline -n 8388608 -iters 64
```

Flags:

- `-n` — float32 elements per buffer (default `4194304`, 16 MiB × 3)
- `-iters` — dispatches per command buffer (default `48`)

## Sample Output (Apple M4 Max)

```text
Metal Energy Roofline | Apple M4 Max | thermal=fair | power=ac (100%)
Buffers: 4194304 floats (16.0 MiB x 3) | batch=48 dispatches | GPU counters=true

Kernel      FLOP/B   GFLOP/s     GB/s   GPU W   mJ/GFLOP Thermal  Roofline
----------------------------------------------------------------------------------
axpy          0.17      61.5    369.1    8.40    202.298 fair     #
fma-16        2.67     995.3    373.2   10.53     16.963 fair     ##
fma-64       10.67    3072.8    288.1    2.40      2.283 fair     ######
fma-256      42.67    8924.1    209.2   20.27      3.635 fair     ##################
fma-1024    170.67    8236.3     48.3   19.72      3.705 fair     ################
```
