# Release notes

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
