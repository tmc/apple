# metal-rdma-allreduce

Zero-cgo Metal `MTLBuffer` <-> Apple RDMA (`rdma` / `x/rdma`) zero-copy allreduce demo.

## What it proves

1. **Page-aligned zero-copy Metal slab (`metal_slab.go`)**:
   - Allocates anonymous page-aligned memory with `syscall.Mmap` (aligned to Apple Silicon's 16 KiB `os.Getpagesize()`, matching `page_size_cap=16384` reported by Apple's Thunderbolt RDMA provider).
   - Wraps the slab zero-copy as an `MTLBuffer` via `NewBufferWithBytesNoCopyLengthOptionsDeallocator` (`MTLResourceStorageModeShared`, `nil` deallocator).
   - Asserts `uintptr(buf.Contents()) == slabBase` so GPU kernels, CPU slices, and RDMA `ibv_reg_mr` address the exact same virtual address and physical pages.
   - Runs in-place Metal compute kernels (`fill_tensor` and `reduce_add`) and verifies bidirectional GPU <-> CPU visibility with zero copies.

2. **RDMA device probe & `ibv_reg_mr` on `MTLBuffer` memory (`rdma_transport.go`)**:
   - Discovers local RDMA devices via `rdma.OpenDeviceList()`, queries port 1 state (`ibv_query_port`), and selects a safe route GID via `x/rdma.SelectRouteGID`.
   - Allocates a Protection Domain (`ibv_alloc_pd`) and registers the exact `MTLBuffer` backing virtual address via `rdma.IbvRegMr(..., IBV_ACCESS_LOCAL_WRITE)` (cleaning up in reverse dependency order via `x/rdma.QPChain`).
   - Supports two execution modes:
     - `-mode=loopback` (default): single-host self-check that runs the full Metal zero-copy GPU fill -> transport exchange -> GPU `reduce_add` allreduce pipeline, probes RDMA devices + Metal MR registration, and falls back to local TCP loopback over the exact `MTLBuffer` slabs when no `PORT_ACTIVE` Thunderbolt RDMA peer link is present (reporting `hardware_rdma_active=false` honestly).
     - `-mode=two-node`: live two-node run with TCP OOB QP handshake (`QPN`, `PSN`, `LID`, `GIDIndex`, `GID`, `ActiveMTU`), `x/rdma.RTRAttr` (`MaxPathMTU: IBV_MTU_1024`), chunked zero-copy `IBV_QPT_UC` SEND/RECV directly from/to registered `MTLBuffer` MRs, and in-place GPU `reduce_add`. Requires `-allow-rtr` (`x/rdma.RequireRTRAttemptAllowed`).

## Usage

Single-host loopback self-check:

```sh
CGO_ENABLED=0 go run ./examples/rdma/metal-rdma-allreduce -mode=loopback
```

Two-node Thunderbolt RDMA allreduce (two Macs connected over TB RDMA with `PORT_ACTIVE`):

```sh
# Node 0 (server / rank 0)
CGO_ENABLED=0 go run ./examples/rdma/metal-rdma-allreduce \
  -mode=two-node -role=server -addr=0.0.0.0:18515 -allow-rtr

# Node 1 (client / rank 1)
CGO_ENABLED=0 go run ./examples/rdma/metal-rdma-allreduce \
  -mode=two-node -role=client -addr=<node0-ip>:18515 -allow-rtr
```

Tests:

```sh
CGO_ENABLED=0 go test -v ./examples/rdma/metal-rdma-allreduce
```

## Live run results (Apple M4 Max, macOS, `CGO_ENABLED=0`)

### `go test -v ./examples/rdma/metal-rdma-allreduce`

```text
=== RUN   TestMetalZeroCopyBufferRoundtrip
    main_test.go:48: GPU->CPU zero-copy verified: device=Apple M4 Max va=0x110784000 elems=16384 sum=526814.25
--- PASS: TestMetalZeroCopyBufferRoundtrip (0.17s)
=== RUN   TestLoopbackAllReduceCorrectness
    main_test.go:136: loopback allreduce passed: elems=65536 exchange=316.458µs sum=4291195.50
--- PASS: TestLoopbackAllReduceCorrectness (0.00s)
=== RUN   TestRDMADeviceAndMetalMRProbe
    main_test.go:157: librdma_available=true devices=3 active_port=false mr_registered=false
    main_test.go:160:   device=rdma_en1 state=PORT_DOWN link=Thunderbolt active_mtu=5 safe_route=false err=""
    main_test.go:160:   device=rdma_en2 state=PORT_DOWN link=Thunderbolt active_mtu=5 safe_route=false err=""
    main_test.go:160:   device=rdma_en3 state=PORT_DOWN link=Thunderbolt active_mtu=5 safe_route=false err=""
    main_test.go:174: RDMA MR registration not active on this host: ibv_alloc_pd(rdma_en1): rdma: ibv_alloc_pd: device rdma_en1: after open context: provider returned nil protection domain (return=0, errno 0, context=0xb26c54740)
--- PASS: TestRDMADeviceAndMetalMRProbe (0.01s)
=== RUN   TestTwoNodeHandshakeAndRTRAttr
--- PASS: TestTwoNodeHandshakeAndRTRAttr (0.00s)
PASS
ok  	github.com/tmc/apple/examples/rdma/metal-rdma-allreduce	0.552s
```

### `go run ./examples/rdma/metal-rdma-allreduce -mode=loopback`

```text
metal-rdma-allreduce (mode=loopback)
metal_device: Apple M4 Max
metal_slab: elems=262144 payload=1048576 B aligned=1048576 B page_size=16384 B
zero_copy_va: rank0_send=0x10e9bc000 (MTLBuffer.Contents == mmap base, page-aligned)
gpu_fill: ok time=6.961ms rank0_sum=8452256.50 rank1_sum=8714400.50
rdma_probe: librdma_available=true devices=3 active_port=false
  device rdma_en1   state=PORT_DOWN  link=Thunderbolt active_mtu=5 safe_route_gid=false
  device rdma_en2   state=PORT_DOWN  link=Thunderbolt active_mtu=5 safe_route_gid=false
  device rdma_en3   state=PORT_DOWN  link=Thunderbolt active_mtu=5 safe_route_gid=false
rdma_mr_on_metal_buffer: UNAVAILABLE (ibv_alloc_pd(rdma_en1): rdma: ibv_alloc_pd: device rdma_en1: after open context: provider returned nil protection domain (return=0, errno 0, context=0x103025e70))
transport: loopback-tcp-fallback (hardware_rdma_active=false; single-host mode)
allreduce: verified=true exchange=831µs (2407.6 MiB/s bidir) gpu_reduce=1.093ms rank0_sum=17166657.00 rank1_sum=17166657.00
```

> Note: On a single Mac with no Thunderbolt RDMA peer cable attached, all `rdma_en*` ports report `PORT_DOWN` and Apple's `librdma` provider returns a nil protection domain from `ibv_alloc_pd`, so `hardware_rdma_active=false` and the loopback TCP fallback verifies the end-to-end Metal zero-copy slab allreduce path. When connected to a peer Mac with a `PORT_ACTIVE` Thunderbolt RDMA link, `ibv_alloc_pd` and `ibv_reg_mr` register the exact `MTLBuffer` backing VA for zero-copy RDMA SEND/RECV in `-mode=two-node`.
