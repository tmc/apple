# Release notes

## v0.7.0-beta.1

### Overview

This beta release regenerates all 130 framework packages in the tree against the
macOS 27.0 beta SDK from the same pinned generator binary as `v0.6.19`
(`appledocs` `068ca7f030` on `appledocs-private` branch `release/macos26-27-gen`,
binary SHA256 `25f8db4ba86934c0cfb636ec8f8c7dc6d9956134beb0ffd9f0af519165ea6f74`)
on a parallel SDK 27 track sharing the ANE, Espresso, and CoreML remediation
(`28f7dbdac`) and `ane-espresso-parity` tests.

Note: `v0.7.0-beta.1` is a sibling of `v0.6.19` and does not include the later
additive `x/*` packages and demos on `release/v0.7.x` (planned for `v0.6.20`,
which will be merged into `v0.7.0-beta.2`).

`generation/macos27beta-arm64.json` records the generation profile: Xcode 27.0
beta (`27A5237l`), SDK `MacOSX27.0.sdk` (version `27.0`, build `26A5406c`),
target `arm64-apple-macosx26.0`, API ceiling `27.0`, runtime floor `26.0`,
deprecated API kept (`skip_deprecated: "0"`).

### macOS 27 beta SDK layout changes

Compared against the macOS 26.5 SDK (`25F70`), the macOS 27.0 beta SDK
(`26A5406c`) grows or changes the C layout of four `kernel` Mach/BSD structures
measured directly from the SDK headers:

- `kernel.Vm_statistics64_data_t`: `[31]uint64` (248 bytes) -> `[52]uint64` (416 bytes)
- `kernel.Vm_region_submap_info_data_64_t`: `[19]uint32` (76 bytes) -> `[21]uint32` (84 bytes)
- `kernel.Sptm_consistent_debug_t`: `[2672]byte` (2,672 bytes) -> `[6080]byte` (6,080 bytes)
- `kernel.Radvisory`: packed 12-byte storage struct (`[12]byte`) in SDK 26.5 ->
  unpacked Go struct (`Ra_offset int64`, `Ra_count int32`) in SDK 27.0

### Selected-Xcode loader

All 13 Xcode-bundled private packages (`private/dvtinstrumentsfoundation` and all
12 packages under `private/xcode/`, including the 12 previously hardcoded to
`/Applications/Xcode.app`) now emit `frameworkLoadPaths()`, resolving
`APPLE_<PKG>_FRAMEWORK_PATH`, `DEVELOPER_DIR`, `xcode-select --print-path`,
`/Applications/Xcode.app/Contents`, and `/Applications/Xcode-beta.app/Contents`
in order.

### Runtime qualification and known issues

The profile sets API ceiling `27.0` and deployment target / runtime floor `26.0`.
This release has been tested on **macOS 26.6.2 (25G83) arm64 only**. Neither
macOS 26.0 nor macOS 27.0 beta has been run as a live runtime host:
- Calling a 27-only C symbol on a macOS 26.x host returns an unavailable-symbol
  error at call time, and calling a 27-only Objective-C selector raises an
  unrecognized selector exception unless guarded.
- Private framework bindings were introspected against the macOS 26.6.2 dyld
  shared cache; re-introspection and live validation on a macOS 27 host are
  required before `v0.7.0` GA.

- `private/{avfaudio,coreml,diskimages2,iogpu}/compat_deprecated.go` and 3
  examples were updated identically to `v0.6.19` for filtered C++ value-type
  constructors and `*objc.ID` out-parameters.
- `applegen verify --packed` checks 224 packages / 7,659 generated files
  (4,066 sites, 104 files excluded by build context) with 0 invalid packages
  and reports 4 pre-existing unresolved 2-byte-in-4-byte-window sites in
  `kernel/types.gen.go` (`If_msghdr2.Ifm_index`, `Xsocket64.So_error`).
- `private/xcode/symbolicationdt` still declares `VMUCommonGraphInterface`
  alongside `private/symbolication`.
- The `v0.6.19` known issues below still apply (except the five macOS-27-only
  enums, which resolve on this SDK 27.0 beta build).

### Notes for maintainers

`GOWORK=off go build ./...` is clean across all packages including `examples/`,
and `GOOS=linux GOARCH=arm64 go build` passes for `x/ane/...`, `x/espresso`,
and `x/coreml*`. In `GOWORK=off go test -p=2 -count=1 ./...`, 151/151 test
packages pass (0 FAIL). `applegen verify` reports 492,822 cross-package
references over 225 packages with 0 undeclared symbols (down ~11.5k from
`708bfd423d` after filtering non-trivial C++ by-value methods/properties).
The degradation gate (`internal/signaturegate`) compares 5,813 files against
`v0.6.17` (`7b66b9767d1b`) and reports 349 findings, all recorded in
`knownFindings` (0 new, 0 stale, 0 uncommitted; reflecting the same 177 newly
accepted `uintptr` fn-ptr and `*objc.ID` out-parameter ABI improvements minus
29 superseded/repaired entries).

## v0.6.20

### New packages and examples

- **App Store Connect REST client:** Added top-level `appstoreconnectapi`
  generated bindings and the `examples/appstoreconnect` CLI.
- **27 new `x/*` packages:** `x/apfs`, `x/audiocodec`, `x/bnnsgraph`,
  `x/compression`, `x/daemon`, `x/diskimages`, `x/duplexaudio`, `x/enclave`,
  `x/fswatch`, `x/libproc`, `x/mempressure`, `x/meshdisc`, `x/metal4`,
  `x/metalcache`, `x/metalcounters`, `x/metalheap`, `x/metalicb`, `x/metalio`,
  `x/nwquic`, `x/ondeviceasr`, `x/ossync`, `x/purgeable`, `x/screentensor`,
  `x/thermal`, `x/unifiedtrace`, `x/workgroup`, and `x/xpctensor`.
- **Expanded `x/*` packages:** Extended `x/codesign`, `x/vzkit`, `x/guest`
  (`vsock`, `ext4`, `initramfs`, `portfwd`, `tarfs`), `x/jaccl`, `x/ane`,
  `x/coremlconfig`, `x/coremlruntime`, `x/machdebug`, `x/oslog`, `x/sockbuf`,
  `x/udpbatch`, `x/zerocopy`, and `x/swiftui`.
- **59 new examples:** Includes `examples/appstoreconnect`,
  `examples/kernel/git-cow` (APFS extent-sharing Git helper), APFS clone and
  checkpoint benchmarks (`examples/kernel/apfs-*`), Metal 4 / ICB / heap /
  flight-trace examples (`examples/metal/*`),
  `examples/rdma/metal-rdma-allreduce`, `examples/virtualization/agent-microvm`,
  and new examples across `accelerate`, `appkit`, `audiotoolbox`, `compute`,
  `coreimage`, `coremidi`, `coreml`, `coreservices`, `corespotlight`, `gpu`,
  `iosurface`, `media`, `metalperformanceshadersgraph`, `network`, `os`,
  `security`, `speech`, `spritekit`, `ui`, `vision`, `webkit`, and `xpc`.

### RDMA and JACCL

- **`rdma` / `purego v0.11.3`:** Upgraded to stock
  `github.com/ebitengine/purego v0.11.3` with zero `replace` directives and zero
  `syscallXABI0` linkname hacks. `rdmaCall3` invokes datapath verbs via
  `purego.SyscallN` (`0 allocs/op`) with per-wrapper scratch buffers and
  hardened error/errno handling.
- **`x/jaccl` ARM64 NEON / `FEAT_BF16` reductions:** Pure arm64 assembly
  (`CGO_ENABLED=0`) accelerates `Float32`, `Float16`, `Complex64`, `BFloat16`
  (using `BFCVTN`/`BFCVTN2` when `hw.optional.arm.FEAT_BF16 == 1`), `UInt8`, and
  `Int8` sums with portable `_default.go` fallbacks (`0 allocs/op`). `BFloat16`
  sum preserves ARM64 IEEE-754 NaN payload propagation on Apple M2+
  (`FEAT_BF16`), whereas the pre-M2 portable fallback canonicalizes NaN to
  `0x7fc0`.
- **`x/jaccl` strict UC pipeline, MR cache, and wire bench:** Adds a
  credit-ACKed UC pipeline, `Group.RegisterBuffer` with a lookup-only hot-path
  MR cache (`0 allocs/op`), inline `QOS_CLASS_USER_INTERACTIVE` pinning, and
  `TestWireBench`. Dynamic post-RTS direct MRs are gated on
  `kern.osrelease >= 27` (macOS 27.2+), keeping macOS 26 on staging slots to
  avoid the macOS 26 `IOUserRDMA` post-RTS `ibv_post_send` stall.
- **`examples/rdma`:** Pipelines UC exchange in `metal-rdma-allreduce` with
  `-unified-trace` Perfetto JSON export and hardens `rdmaperf` with dial retry,
  signed errno handling, and a 1 MiB WR cap.

### Runtime and binding updates

- **`objc` `SetBlockSignature` copy-on-mutate fix:** Interns immutable copied
  block descriptors instead of mutating shared descriptor memory in place,
  eliminating concurrent write races (`go test -race ./objc/...`).
- **`objc/objcinspect`:** Adds runtime class checks and expanded conformance
  tests.
- **`objectivec`, `foundation`, and `private/*` companions:** Regenerated
  `objc`, `objectivec`, `foundation`, `private/virtualization`,
  `private/coreml`, `private/avfaudio`, `private/network`, and
  `private/diskimages2` under `generation/macos26-arm64.json`:
  - `private/virtualization`, `private/coreml`, `private/avfaudio`, and
    `private/network` embed their public companion types with `SPI:` doc
    prefixes, `public_interop_aliases.gen.go`, and `spi_skipped.txt` reports
    (removed companion wrappers pruned from `compat_deprecated.go`).
  - Unified Objective-C `Protocol *` pointer representation
    (`*objectivec.Protocol`) and `NSXPCConnection` / companion sync wrappers
    that preserve non-void returns alongside errors.
  - Typed `private/diskimages2` `DIAttachedDeviceInfo` `BSDName` (`string`) and
    device arrays (`[]DIAttachedDeviceInfo`).

### Deferred to v0.7.0

- Swift framework bindings (`work/reconciled`) are held for `v0.7.0`.
- The two breaking struct/enum-width fixes (`security.CE_GeneralName` and
  `kernel.Ifnet_interface_advisory_header`) remain held for `v0.7.0` so
  `v0.6.20` stays semver-compatible on exported public enum types.

### Notes for maintainers

The 8 updated packages (`objc`, `objectivec`, `foundation`,
`private/virtualization`, `private/coreml`, `private/avfaudio`,
`private/network`, `private/diskimages2`) were regenerated with a pinned
`applegen` binary built from `appledocs` `aef5d398be5` (on `appledocs-private`
branch `release/macos26-27-gen`, binary SHA256
`2f90558ac9a519ff52411350cd902b2824be72a420bfc00ccfba26cda343e5c2`) using
`DEVELOPER_DIR=/Applications/Xcode.app/Contents/Developer`,
`DYLD_FALLBACK_FRAMEWORK_PATH` pointing at Xcode's
`GPUDebugger.ideplugin/Contents/Frameworks`, `SharedFrameworks`, and
`Frameworks`, and `--generation-profile generation/macos26-arm64.json` (with
`appstoreconnectapi` excluded from `--sibling-root` so its OpenAPI schema types
do not shadow framework struct names).

`applegen verify` checks 487,922 cross-package references over 254 packages
with 0 undeclared symbols. `go build ./...` is clean (including `examples/...`)
and `GOOS=linux GOARCH=arm64 go build` passes for `x/ane/...`, `x/espresso`,
`x/coremlcompiler`, `x/coremlconfig`, and `x/coremlruntime`.
`go test -count=1 ./internal/signaturegate` passes all gates against baseline
`7b66b9767d` (`v0.6.17`) comparing 5,748 files with 359 entries in
`knownFindings` (0 new, 0 stale, 0 uncommitted) and 0 SDK enum width
mismatches.

## v0.6.19

### New packages

This release adds 28 packages under `private/` for GPU tools, Xcode's
GPU debugger and instruments, and system tracing.

- GPU tools: `gpuinfo`, `gpurawcounter`, `gputoolscapture`,
  `gputoolsdeviceservices`, `gputoolsdiagnostics`, `gputoolsreplay`,
  `gputoolstransport`, `ioaccelerator`, `metalserializer`.
- Xcode: `dvtinstrumentsfoundation` and, under `private/xcode`, `ganache`,
  `ganachebufferviewer`, `ganacheimageprocessor`, `ganacheimageviewer`,
  `ganachetensorviewer`, `gputoolsshaderprofiler`, `gttimeline`, `mlopgraph`,
  `mtltoolsanalysisengine`, `mtltoolsshaderprofiler`, `symbolicationdt`.
- Tracing and performance: `ktrace`, `performancecontrolkit`,
  `performancetrace`, `powerlogcore`, `signpostcollection`,
  `signpostsupport`, `symbolication`.

Like the rest of `private/`, these packages make no compatibility promise.

`generation/macos26-arm64.json` records the generation profile: SDK 26.5
(25F70), target `arm64-apple-macosx26.0`, API ceiling 26.5, deployment target
and intended runtime floor 26.0, deprecated API kept.

All 13 Xcode packages (`private/dvtinstrumentsfoundation` and all 12 packages
under `private/xcode/`, including `gtshaderprofiler`) now use the
selected-Xcode loader (`frameworkLoadPaths`), trying
`APPLE_<PKG>_FRAMEWORK_PATH`, `DEVELOPER_DIR`, `xcode-select --print-path`,
`/Applications/Xcode.app/Contents`, and `/Applications/Xcode-beta.app/Contents`.

### API changes

This release regenerates all 130 public and private framework packages with
constructor aliases, deprecated API kept, and runtime method encodings. Some
signatures change since `v0.6.18` to match the underlying C/ObjC ABI. Each
public change the degradation gate sees is recorded in `internal/signaturegate`
with its reason (345 entries against baseline `v0.6.17`):

- 125 C function-pointer struct fields stored as raw `uintptr` code addresses
  instead of `unsafe.Pointer`.
- 52 ObjC `^@` object out-parameters rendered as writable `*objc.ID` pointers.
- 43 out-parameters become `*T` instead of `**T`.
- 14 union fields become accessors.
- 26 methods and properties return or take `objc.ID` instead of
  `objectivec.IObject`. Both are untyped handles to the same object.
- 3 MPS `initialize*` methods return nothing, matching their runtime encoding.
- 2 C arrays, 1 `BOOL` result, 1 `NSString` typedef, and 1
  `const NSWindowDepth *` are typed as their headers declare.

**Constructors keep their old names.** The generated constructor names now
keep the framework's type prefix (`NewString` becomes `NewNSString`).
`foundation` declares 2182 `New*` functions, up from 1131 at `v0.6.18`; the
old names remain as aliases. Enums are typed by the typedef that declares
them, and the old type names remain as aliases. The public packages carry
6,072 `//go:fix inline` aliases in all, so `go fix ./...` rewrites callers.

Under `private/`, which makes no compatibility promise, old constructor names
remain as deprecated wrappers marked `//go:fix inline` (including 24
`private/diskimages2` constructors that lose their underscores and 8
`private/skylight` constructors that lose a mangled Swift class prefix). The
stale `NewAudioUnitSamplerWithImpl` compatibility shim in
`private/avfaudio/compat_deprecated.go` and 10 dead deprecated wrappers for
filtered C++ value-type constructors across
`private/{avfaudio,coreml,diskimages2}/compat_deprecated.go` were removed;
deprecated wrapper signatures in `private/iogpu/compat_deprecated.go` were
updated to match the regenerated `*IOGPUDevice` and `*objc.ID` out-parameter
constructors. Scalar arguments in the private packages use their runtime
encoding widths, mostly `int` to `int32`. Properties that the runtime proves
have no getter are removed, and properties with no setter become read-only.

Other changes:

- `Try<Name>` helpers are exported, and the `Checked` C-function duplicates are
  removed.
- Delegate classes are shared per protocol and method set rather than created
  per instance.
- C `char **` parameters are `**byte`.
- `xpc`: decoded endpoints are retained and must be released with
  `Endpoint.Close`.
- WebKit's legacy delegate protocols take `IWebView` again, not `IWKWebView`.
- `dispatch`: `Queue`, `Group`, and `Semaphore` have `Release`.
- `x/ane/mil.BlobInt8` changes from 8 to 4, the correct MIL Blob Storage type
  code.
- `x/espresso`: `Trainer.MoveToGPU` passes the GPU index as `int32`.
- `examples/avfoundation/capture` is a new camera and microphone example, and 3
  examples (`networkextension-flow-callback-demo`, `avfaudio/inputtap`,
  `metalperformanceshaders/copyallocator`) were updated for the `*objc.ID`
  out-parameter ABI fix.
- `purego` is updated to `v0.11.1`.

### ANE, Espresso, and CoreML runtime remediation

- Added live runtime conformance suites for `coreml`, `private/coreml`,
  `private/remotecoreml`, `private/appleneuralengine` (817 live ObjC sends),
  and `private/espresso` (live C-API + 16-byte struct ABI checks).
- Wired `x/espresso` `Network.Eval` / `EvalAsync` / `EvalWithOptions` /
  `EvalWithStorage` through the live C `Plan` API, added
  `examples/espresso/espresso-infer`, unskipped `x/espresso` trainer tests, and
  added CPU/GPU/ANE parity plus `CompileAndLoadPackage` E2E tests.
- Added `examples/ane` 7-case runtime smoke tests (`e5rtdispatch`,
  `espressoe5rtdispatch`, `bundlereuse`, `statecache`, `pipelinelogits`,
  `modelchain`) and verified `GOOS=linux GOARCH=arm64` cross-OS builds for
  `x/ane/...`, `x/espresso`, `x/coremlcompiler`, `x/coremlconfig`, and
  `x/coremlruntime`.

### Known issues

Two structs are laid out wrong. The generator types a plain C enum, and an enum
with a fixed underlying type such as `uint8_t`, as Go `int` or `uint`, which is
8 bytes. `kernel.Ifnet_interface_advisory_header` is 32 bytes where C has 4,
and `security.CE_GeneralName` is 32 bytes where C has 24. Both were already
wrong at `v0.6.17`. The fix is scheduled for `v0.6.20`.

Five macOS-27-only enums without archive version metadata remain unresolved on
SDK 26.5 and resolve on `v0.7.0-beta.1`.

The bindings' class metadata has not been checked against every running
framework for this release (live conformance tests cover `coreml`,
`private/coreml`, `private/remotecoreml`, `private/appleneuralengine`, and
`private/espresso`). `private/xcode/symbolicationdt` still declares its own
`VMUCommonGraphInterface` and `VMUCommonGraphInterfaceObject` parallel to
`private/symbolication`.

`private/xcode/gtshaderprofiler.ExecutionHistoryCacheKey` is declared as a
16-byte struct, but its runtime encoding is an 8-byte union.
`private/virtualization` still declares `Union` and `Short`, placeholder
records named after C keywords that nothing references.

`applegen verify --packed` reports 4 pre-existing unresolved 2-byte-in-4-byte
storage accesses in `kernel/types.gen.go` (`If_msghdr2.Ifm_index` and
`Xsocket64.So_error`) across 4,050 sites (224 packages, 7,633 generated files,
0 invalid packages, 104 files excluded by build context).

The profile targets macOS 26.0 as its deployment target and runtime floor.
Nothing has been run on 26.0: this release was generated and tested on
macOS 26.6.2 (25G83) on arm64 only.

### Notes for maintainers

All 130 framework packages were regenerated with a pinned `applegen` binary
built from `appledocs` `068ca7f030` (on `appledocs-private` branch
`release/macos26-27-gen`, binary SHA256
`25f8db4ba86934c0cfb636ec8f8c7dc6d9956134beb0ffd9f0af519165ea6f74`) using
`DEVELOPER_DIR=/Applications/Xcode.app/Contents/Developer`,
`DYLD_FALLBACK_FRAMEWORK_PATH` pointing at Xcode's
`GPUDebugger.ideplugin/Contents/Frameworks`, `SharedFrameworks`, and
`Frameworks`, and `--generation-profile generation/macos26-arm64.json`.

`applegen verify` checked 491,101 cross-package references over 225 packages
with 0 undeclared symbols (down ~11.5k from the earlier `708bfd423d` pass after
filtering non-trivial C++ by-value methods/properties). `go build ./...` is
clean (including `examples/...`) and `GOOS=linux GOARCH=arm64 go build` passes
for `x/ane/...`, `x/espresso`, and `x/coreml*`. `go test -p=2 -count=1 ./...`
passes all 151 of 151 test packages (0 FAIL).
`go test -count=1 ./internal/signaturegate` passes all gates: against baseline
`7b66b9767d` (`v0.6.17`), the degradation gate compares 5,787 files and records
345 entries in `knownFindings` (0 new, 0 stale, 0 uncommitted).

The gate's census walks the working tree, so untracked generated files are
counted. Qualify a release from a clean checkout.
