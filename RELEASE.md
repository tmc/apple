# Release notes

## v0.8.0-beta

### Overview

This beta release regenerates all 130 framework packages in the tree against the
macOS 27.0 beta SDK from a single pinned generator binary (`appledocs`
`708bfd423d`, binary SHA256 `57327643dfccd3023a9f1e6ba95fcf755251e66b7a5c67b3bead3022d4a7288f`)
and carries forward all `release/v0.7.0` test and release fixes.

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
macOS 26.0 nor macOS 27.0 beta has been run as a live runtime host; 27-only APIs
are not live-tested here. On macOS 26.6.2, core framework tests (`objc`,
`objectivec`, `foundation`, `corefoundation`, `coregraphics`, `metal`, `appkit`,
`avfoundation`, `vision`, `webkit`, `kernel`, `dispatch`, `xpc`, and
`private/xcode/gtshaderprofiler`) pass without crashing on 27-only symbols.

- `private/avfaudio`: removed the stale deprecated alias
  `NewAudioUnitSamplerWithImpl` from `compat_deprecated.go` because
  `AVAudioUnitSampler` no longer exposes private-only methods.
- `private/iogpu`: updated four deprecated constructor shims in
  `compat_deprecated.go` (`NewGPUMTLEventWithDeviceRef`,
  `NewGPUMTLEventWithDeviceRefOptions`, `NewGPUMTLFenceWithDevice`, and
  `NewGPUMTLLateEvalEventWithDevice`) from `*uintptr` to `*IOGPUDevice` to
  match the regenerated constructors.
- `applegen verify --packed` checks 224 packages / 7,664 generated files
  (4,066 sites, 104 files excluded by build context) with 0 invalid packages
  and reports 4 pre-existing unresolved 2-byte-in-4-byte-window sites in
  `kernel/types.gen.go` (`If_msghdr2.Ifm_index`, `Xsocket64.So_error`).
- `private/xcode/symbolicationdt` still declares `VMUCommonGraphInterface`
  alongside `private/symbolication`.
- The v0.6.20 known issues below still apply.

### Notes for maintainers

`GOWORK=off go build ./...` is clean across all packages including `examples/`.
In `GOWORK=off go test -p=2 -count=1 ./...`, 149/149 test packages pass (0 FAIL),
and 218 packages have no test files. `GOWORK=off go vet ./...` reports 1,150
findings, all possible misuse of `unsafe.Pointer` (0 delta vs `v0.6.20`).
`applegen verify` reports 504,287 cross-package references over 225 packages
with 0 undeclared symbols. Two sequential cold regenerations (`NO_CACHE=1`,
`APPLEGEN_OWNERSHIP_CACHE=off`, `--readonly`, same pinned binary and immutable
`--sibling-root`) produced byte-for-byte identical generated trees (0 differing
files across all 7,768 `.gen.go` files in all 130 packages). The degradation
gate (`internal/signaturegate`) compares 5,813 files against `v0.6.17`
(`7b66b9767d1b`) and reports 201 findings, all recorded in `knownFindings`
(0 new, 0 stale; down from 229 after removing 54 fixed `kernel` socket/IP
struct findings and 4 superseded private struct entries, and recording 30
verified upgrades/refactors).

## v0.7.0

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
under `private/xcode/`) now use the selected-Xcode loader
(`frameworkLoadPaths`), trying `APPLE_<PKG>_FRAMEWORK_PATH`, `DEVELOPER_DIR`,
`xcode-select --print-path`, `/Applications/Xcode.app/Contents`, and
`/Applications/Xcode-beta.app/Contents`.

The stale `NewAudioUnitSamplerWithImpl` compatibility shim in
`private/avfaudio/compat_deprecated.go` was removed because `AVAudioUnitSampler`
no longer has private-only methods emitted in `private/avfaudio`. Four
deprecated wrapper signatures in `private/iogpu/compat_deprecated.go` were
updated from `*uintptr` to `*IOGPUDevice` to match the regenerated constructors.

### Known issues

The bindings' class metadata has not been checked against the running
frameworks for this release. An earlier, bounded check covered 14 of the 15
frameworks selected for it; it does not apply to the current generator.
`private/xcode/symbolicationdt` still declares its own
`VMUCommonGraphInterface` and `VMUCommonGraphInterfaceObject` parallel to
`private/symbolication`.

Five macOS-27-only enums without archive version metadata remain unresolved on
SDK 26.5, as in `v0.6.20`, and resolve on `v0.8.0-beta`.

`applegen verify --packed` reports 4 pre-existing unresolved 2-byte-in-4-byte
storage accesses in `kernel/types.gen.go` (`If_msghdr2.Ifm_index` and
`Xsocket64.So_error`) across 4,050 sites (224 packages, 7,638 generated files,
0 invalid packages, 104 files excluded by build context).

`apidiff` against `v0.6.20` reports expected incompatible deltas because
`v0.6.20` was generated against the macOS 27 beta SDK while `v0.7.0` caps its
API ceiling at SDK 26.5.

The profile targets macOS 26.0 as its deployment target and runtime floor.
Nothing has been run on 26.0: this release was generated and tested on
macOS 26.6.2 (25G83) on arm64 only.

`go vet ./...` reports 1,150 findings, all possible misuse of `unsafe.Pointer`,
a 0 delta from `v0.6.20`. The v0.6.20 known issues below still apply.

### Notes for maintainers

All 130 framework packages were regenerated with one pinned `applegen` binary
built from `appledocs` `708bfd423d` (SHA256
`57327643dfccd3023a9f1e6ba95fcf755251e66b7a5c67b3bead3022d4a7288f`) using
`DEVELOPER_DIR=/Applications/Xcode.app/Contents/Developer`,
`MACOSX_DEPLOYMENT_TARGET=26.0`, `NO_CACHE=1`, `APPLEGEN_OWNERSHIP_CACHE=off`,
`DYLD_FALLBACK_FRAMEWORK_PATH` pointing at Xcode's
`GPUDebugger.ideplugin/Contents/Frameworks`, `SharedFrameworks`, and
`Frameworks`, and `--generation-profile generation/macos26-arm64.json`. Two
sequential cold regenerations produced byte-identical trees across all 7,742
generated `.gen.go` files (0 bytes diff).

`applegen verify` checked 502,551 cross-package references over 225 packages
with 0 undeclared symbols. `go build ./...` is clean (including `examples/...`).
`go test -p=2 -count=1 ./...` passes all 149 of 149 test packages (0 FAIL; 218
packages have no test files).
`go test -count=1 ./internal/signaturegate/...` passes all gates. Against
baseline `7b66b9767d` (`v0.6.17`), the degradation gate compares 5,787 files
and records 197 entries in `knownFindings` (down from 225 after fixing all 54
`kernel/types.gen.go` BSD socket struct fields; includes 18 repaired
`applicationservices` `GDevice`/`PixPat` packed `uintptr` handle accessors, 7
`iousbhost` typed USB descriptor pointer returns, 1 `audiotoolbox`
`AUAudioUnit` completion result repair, 5 local `private/espresso` `Analytics*`
pointer returns, 4 local private struct pointer replacements, 2 `iobluetooth`
`va_list` parameters lowered to `uintptr`, and 1 `avfoundation` `DispatchBlock`
lowered to `unsafe.Pointer`).

## v0.6.20

### API changes

This release regenerates the public packages with constructor aliases and
with deprecated API kept, and regenerates the private packages with their
runtime method encodings. Some signatures change. Each public change the
degradation gate sees is recorded in `internal/signaturegate` with its reason:

- 43 out-parameters become `*T` instead of `**T`.
- 14 union fields become accessors.
- 26 methods and properties return or take `objc.ID` instead of
  `objectivec.IObject`. Both are untyped handles to the same object.
- 3 MPS `initialize*` methods return nothing, matching their runtime encoding.
- 2 C arrays, 1 `BOOL` result, 1 `NSString` typedef and 1
  `const NSWindowDepth *` are typed as their headers declare.

**Constructors keep their old names.** The generated constructor names now
keep the framework's type prefix (`NewString` becomes `NewNSString`).
`foundation` declares 2182 `New*` functions, up from 1131 at `v0.6.18`; the
old names remain as aliases. Enums are typed by the typedef that declares
them, and the old type names remain as aliases. The public packages carry 6072
`//go:fix inline` aliases in all, so `go fix ./...` rewrites callers.

Under `private/`, which makes no compatibility promise, 694 old constructor
names remain as deprecated wrappers marked `//go:fix inline`: 662 from before
v0.6.19 and 32 from before v0.6.20. The 32 are twenty-four
`private/diskimages2` constructors that lose their underscores and eight
`private/skylight` constructors that lose a mangled Swift class prefix. Scalar
arguments in the private packages use their runtime encoding widths, mostly
`int` to `int32`. Properties that the runtime proves have no getter are
removed, and properties with no setter become read-only.

Other changes:

- `Try<Name>` helpers are exported, and the `Checked` C-function duplicates are
  removed.
- Delegate classes are shared per protocol and method set rather than created
  per instance.
- C `char **` parameters are `**byte`.
- `xpc`: decoded endpoints are retained and must be released with
  `Endpoint.Close`.
- WebKit's legacy delegate protocols take `IWebView` again, not `IWKWebView`.
- `dispatch`: `Queue`, `Group` and `Semaphore` have `Release`.
- `x/ane/mil.BlobInt8` changes from 8 to 4, the correct MIL Blob Storage type
  code.
- `x/espresso`: `Trainer.MoveToGPU` passes the GPU index as `int32`.
- `examples/avfoundation/capture` is a new camera and microphone example.
- purego is updated to v0.11.1.
- `private/xcode/gtshaderprofiler` finds its framework in the Xcode selected
  by `DEVELOPER_DIR` or `xcode-select`, with fallbacks to `Xcode.app` and
  `Xcode-beta.app`. Entries in `APPLE_GTSHADERPROFILER_FRAMEWORK_PATH` are
  tried first.

### Known issues

Two structs are laid out wrong. The generator types a plain C enum, and an enum
with a fixed underlying type such as `uint8_t`, as Go `int` or `uint`, which is
8 bytes. `kernel.Ifnet_interface_advisory_header` is 32 bytes where C has 4,
and `security.CE_GeneralName` is 32 bytes where C has 24. Both were already
wrong at `v0.6.17`. The fix is planned for v0.7.1.

The signature-evidence comments in `private/espresso/functions.gen.go` cite
third-party headers by absolute path in a local home directory. 139 exported
functions carry such a citation in their doc comment, which pkg.go.dev renders.
The generator should emit a repository-relative path.

`go vet ./...` reports 1150 findings, up from 660 at `v0.6.18`.
`go build ./...` is clean. Local qualification ran
`go test -p=2 -count=1 ./...` with the default test vet checks. Five
ANE-related packages failed with a custom `TMPDIR` and passed when rerun
with the standard macOS temporary directory; all other packages passed
in the full run.

`private/xcode/gtshaderprofiler.ExecutionHistoryCacheKey` is declared as a
16-byte struct, but its runtime encoding is an 8-byte union.
`private/virtualization` still declares `Union` and `Short`, placeholder
records named after C keywords that nothing references.

### Notes for maintainers

The public packages come from `appledocs` `54a1d153b8b`, run with
`--constructor-aliases --skip-deprecated=0`, one `go generate` per package on a
cold parsed cache. Two cold full runs produce byte-identical trees. The census
bindings in `foundation` and `quartzcore` come from `9e485534160`.

The GTShaderProfiler loader comes from `appledocs` `d9a5ac919f`, which also
contains the nested private override and parameter-emission fixes. The loader
path-selection tests and generator suites pass locally. On macOS 27 with
Xcode-beta 27 installed, the old loader fails and the new loader loads the
framework and returns its `AppleGPU` name. Both beta fallback with Command
Line Tools selected and explicit `DEVELOPER_DIR` selection pass. This
qualifies the loader and name call, not the full private framework ABI.

The private packages do not regenerate byte for byte from the current
generator. Regenerating the eight census packages changes 551 files: 385 only
in the framework name on the first line, one deleted helper, and 165 with code
changes that look like repairs and have not been reviewed.

The gate's census walks the working tree, so untracked generated files are
counted. Qualify a release from a clean checkout.
