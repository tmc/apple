# zerocopy-handoff

Demonstrates zero-copy `IOSurface` <-> `MTLBuffer` physical page aliasing and
bidirectional GPU <-> ANE Mach-port shared-event synchronization using
`github.com/tmc/apple/x/zerocopy`.

## What it does

1. Creates a `zerocopy.SurfacePool` on the system default Metal device, bridging
   an `IOSurfaceSharedEvent` and `MTLSharedEvent` over the same Mach port.
2. Acquires a 4096-byte `SurfaceSlab` and calls `slab.Verify()` to prove both
   views alias the same physical memory pages.
3. Dispatches a Metal compute shader (`scale_by_two`) and signals the shared
   event from the GPU; waits on the `IOSurfaceSharedEvent` side and mutates the
   shared surface directly without copying.
4. Queues a second Metal pass guarded by `EncodeWaitForEventValue`, releases it
   by signaling from `IOSurfaceSharedEvent`, and verifies the chained result.
5. Releases and re-acquires the slab to confirm zero-allocation pool reuse.

## Run

```bash
go run ./examples/compute/zerocopy-handoff
```
