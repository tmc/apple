# iogpucensus

`iogpucensus` executes the Step 0 SPI census specified in `design/iogpu-spec.md`.
It probes live public Metal objects on the running macOS host against the
private `IOGPUMetal*` class hierarchy and capability Groups A–G before any
`x/iogpu` wrapper work begins.

## Usage

```sh
# Standard census table + semantic probes
go run ./examples/gpu/iogpucensus

# Verbose output: intermediate object chains, probe details, and machine-readable CENSUS lines
go run ./examples/gpu/iogpucensus -v

# Skip the _aneIOSurface probe
go run ./examples/gpu/iogpucensus -probe-ane-surface=false
```

## What It Checks

1. **Class identity**: prints the full Objective-C superclass chain for
   `MTLDevice`, `MTLBuffer`, `MTLTexture`, `MTLTensor`, `MTLResidencySet`, and
   `MTLSharedEvent` (plus intermediate views/objects under `-v`).
2. **Selector presence (Groups A–G)**: checks `respondsToSelector:` for every
   spec selector and classifies each as `present`, `absent`, `wrong-class`, or
   `unavailable`, alongside a deliberately absent negative control
   (`iogpucensus_selector_absent:`).
3. **Read-only semantic probes with controls**:
   - **Group A**: `AneIOSurface()` repeated-call identity and two-write
     sentinel check (`0xCAFEBABE` → `0xDEADBEEF`) to verify live aliasing vs
     copying.
   - **Group B**: `DoesAliasResource:` positive controls (self, buffer↔texture
     view, buffer↔tensor view) and negative controls (independent buffers).
   - **Group C**: device memory accounting (`CurrentAllocatedSize`,
     `RecommendedMaxWorkingSetSize`, `SharedMemorySize`, `DedicatedMemorySize`,
     `HasUnifiedMemory`) and `IOGPUMemoryInfo` class identity.
   - **Group D**: `MTLResidencySet` refcount/generation (`containsAllocation:`,
     `countForAllocation:`, `generationForAllocation:`) and resource flags
     (`isPurgeable`, `isComplete`, `isWriteComplete`).
   - **Group F**: `WaitUntilSignaledValueTimeoutMS` timeout (negative) and
     signaled (positive) controls.
   - **Group G**: `MTLTensor` standalone and buffer-backed backing metadata.

Process-wide mutating selectors (`makeAliasable`, `shutdown`, `prune`, `purge`,
`setSegmentListShmemSize:`, `annotateResource:`) are checked for selector
presence only and are never invoked.
