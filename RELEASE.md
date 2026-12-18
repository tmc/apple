# Release notes

## v0.7.6

### 77-Framework Regeneration, `go vet` Zero-Warning Cleanup, and `appleinputs` Pilot

- **Zero `go vet` warnings across all packages (`710f50c15`, `519af3e58`):**
  Eliminates all generated `unsafeptr` warnings across 18 frameworks and fixes
  hand-written `unsafe.Pointer(uintptr)` conversions in `rdma`, `kernel`, and
  `examples`, so `go vet ./...` reports zero warnings across the repository.
- **Pre-1.0 breaking API cleanups (`519af3e58`, `970f4edfe`):**
  - Drops broken Objective-C initializer `*Sync` wrappers across `coreml` and
    private frameworks, and migrates remaining generated sync wrappers to
    `internal/objcresult`.
  - Adopts live runtime `uint32` parameter types on
    `ANEIOSurfaceObjectClass.CreateIOSurfaceWithWidth*` and exposes 59 new
    methods on `private/appleneuralengine` `I*` interfaces (including
    `PerFileHashes`).
  - Applies the 3-package `appleinputs` pilot to `glkit`, `localauthentication`,
    and `naturallanguage`, decoupling them from heavy cross-framework imports
    (`appkit`, `coreml`) via minimal input marker interfaces.
- **API & ABI regression gates (`cc6b098dc`, `237101ebe`, `79352905d`, `f8e1e3eeb`):**
  Re-baselines `internal/signaturegate` to `v0.7.6`, adds a struct-field ABI
  compatibility gate across all 7,998 generated files, and adds external
  compatibility tests for Core ML, ANE, and `appleinputs`.

### ANE Runtime Hardening (`x/ane`, `x/ane/model`)

- **`x/ane/model` (`45bed625c`):** Bounds shared MIL cache growth with idle
  LRU eviction.
- **`x/ane` (`45edcc5b3`, `88b6bc404`):** Synchronizes and unloads
  package-model shared-event teardown cleanly, preserves post-load
  `perfStatsMask`, and guards telemetry availability.

### Examples & Toolchain Fixes (`examples/*`, `x/metal4`)

- **`examples/naturallanguage/nlp` (`462965b10`):** Decodes `NSRange` tag
  offsets as UTF-16 code units.
- **`examples/appstoreconnect` (`19feed82e`):** Matches the root Go 1.26
  requirement.
- **`x/metal4` (`89a8465b4`):** Locates `coremlc` for mounted Metal
  toolchains.
- **`examples/media`, `examples/metal`, `examples/metal/flighttrace` (`222a1025a`, `bf42ea9da`, `75f5781a2`):**
  Waits for audible loopback before barge-in, checks the first observed latency
  spike in `flighttrace`, and reserves prefetch speed comparisons for full
  non-short runs. All `./examples/...` pass `go build`, `go vet`, and
  `go test -short`.

## v0.7.5

### Cross-OS and macOS 15 Compatibility (`x/appletest`, `xpc`, `network`, `x/axuiautomation`)

- **`x/appletest`:** Adds `MacOSVersion`, `RequireMacOS`, `HasGUISession`, and
  `RequireGUI` helpers (plus a `!darwin` stub) for gating macOS-version- and
  GUI-session-dependent tests cleanly across macOS 15+ and headless SSH runs.
- **`xpc`:** Skips `xpc_release` on synthetic `PeerRequirement` handles in
  tests and fixes `TestPoisonedSymbolCanary/(*Connection).SetPeerRequirement`
  on macOS < 26 where `xpc_peer_requirement_create_team_identity` is absent.
- **`network`:** Calls `NWBrowserSetQueue` before cancelling a freshly created
  browser, avoiding a macOS 15 `SIGSEGV` in `nw_browser_cancel`.
- **`x/axuiautomation`:** Guards live Accessibility tests with
  `appletest.RequireGUI` so headless SSH suites skip cleanly instead of hanging.

### Private Framework Absent-Initializer Safety (`private/*`)

- **All 29 `private/*` packages (2,318 constructors):** Guards every `Alloc()`
  + `objc.SendIfResponds` initializer across all 29 private frameworks so an
  allocated instance is released when an initializer selector is absent on older
  macOS releases (returning `*objc.UnrecognizedSelectorError` for error-returning
  constructors rather than leaking the allocation).
- **`private/appleneuralengine`, `private/coreml`:** Regenerated 198 wrapper
  files with zero breaking API changes (`internal/signaturegate` clean), guarded
  macOS 15 conformance/compat probes, and deprecated 4 legacy initializer wait
  helpers.

### Apple Neural Engine & Core ML (`x/ane`, `x/ane/mil`, `x/ane/linear`, `coreml`)

- **`x/ane`:** Fixes `ShareSurface` staged candidate remap and balanced
  ownership (with rollback and close-order tests), adds FP16/shape numerical
  and lifecycle stress tests, fixes 3 leaks/races, and adds cross-chip lifecycle
  shape coverage.
- **`x/ane/mil`:** Fixes native scaled dot-product attention double-scaling in
  `GenSDPA` (max error `0.0586` → `0.000127`), gates native `GenSDPA` on
  macOS 26+, and adds cross-OS `GenSDPADecomposed` (with CPU reference oracle)
  for macOS 15.
- **`x/ane/linear`:** Honors `ctx.Done` while waiting on pending singleflight
  compiles, generation-fences executor `Close` (covered by `synctest`), and
  leaves performance counters opt-in on static kernels to avoid repeated
  `Prepare` failures with identical weights on M4 Max.
- **`coreml`:** Releases abandoned Objective-C results when synchronous
  completion-handler wrappers are cancelled.

### Virtualization, Core Data, and API Gate (`virtualization`, `x/vzkit/*`, `coredata`, `internal/signaturegate`)

- **`virtualization`, `x/vzkit/vsock`, `x/vzkit/snapshot`:** Releases callback
  blocks and abandoned results across 14 `virtualization` sites, balances
  outbound `vsock` connection result ownership, and resumes VMs after completed
  snapshot saves while surfacing save errors.
- **`coredata`:** Balances block cleanup across all 11 `New*Block` sites.
- **`internal/signaturegate`:** Adds a bidirectional `I*` interface
  compatibility gate verifying zero accidental method additions or removals
  across releases.
- **Upgrade note (`x/xpctensor`):** As with `v0.7.3`–`v0.7.4`, upgrade
  `x/xpctensor` client and server peers together rather than mixing `v0.7.2`
  with the `v0.7.3+` grant protocol.

## v0.7.4

### Objective-C KVO-safe superclass dispatch (`objc`)

- **`objc.SendSuper2`:** Fixes [tmc/apple#5](https://github.com/tmc/apple/issues/5)
  by adding `objc.SendSuper2[T any](id ID, class Class, sel SEL, args ...any) T`
  (matching upstream `ebitengine/purego` `main`), passing the defining class in
  `objc_super` to `objc_msgSendSuper2` so superclass dispatch does not recurse
  infinitely on KVO-swizzled (`NSKVONotifying_*`) or further-subclassed
  instances. Covered by live `-race` and `CGO_ENABLED=0` tests.

### Accessibility, SkyLight, ANE compatibility, and examples

- **`x/axuiautomation`:** Adds `AXUIElementCopyHierarchy` and `HierarchyKeys`
  bindings.
- **`x/skylight`:** Returns `ErrUnknownWindowSpaces` when a window has no
  associated spaces.
- **`private/appleneuralengine`:** Preserves `v0.7.2` interface method sets for
  backwards compatibility.
- **`coregraphics`, `applicationservices`, `internal/signaturegate`,
  `examples/avfaudio/inputtap`:** Clears `unsafe.Pointer` vet warnings in
  generated functions and examples, re-baselines the type degradation gate to
  `v0.7.3`, and fixes int16 negation overflow, atomic peak metering, and nil
  guards in `examples/avfaudio/inputtap`.

## v0.7.3

### Dispatch, XPC, Network, and `x/xpctensor` Lifecycle Hardening

- **`dispatch`:** Preserves foreign source context and cancellation via copied
  blocks (D4) and waits for IO channel cleanup before closing descriptors in
  tests (`IOStop` 20/20, `-short -race` PASS).
- **`xpc`:** Accepts classic listener peers (X8), fixes inactive disposal, and
  serializes activation and cancellation across `Session`, `Listener`, and
  `Connection` (X5).
- **`network`:** Borrows callback payload objects in `blocks.gen.go` (D9) and
  retains borrowed callback errors across return in tests.
- **`x/xpctensor`:** Tracks per-grant IDs, cleans up abandoned fetches, hardens
  `Close`, and releases queues cleanly (I12–I14).

### Core ML, Apple Neural Engine, and Power Sampling (`coreml`, `private/appleneuralengine`, `x/ane/*`, `x/coremlcompiler`, `x/powersample`)

- **`coreml`:** Balances update handler blocks, releases caller block refs in
  non-init async methods, and adds lifecycle, async, and block-cleanup tests.
- **`private/appleneuralengine`:** Updates bindings for macOS 27.2.1 while
  preserving `v0.7.2` legacy compatibility (including all 5 legacy methods on
  `IANEModel` and `IANEVirtualClient`).
- **`x/ane/*`, `x/coremlcompiler`, `examples/ane`:** Fixes mixed dense/one-hot
  state in `x/ane/dynamicmatmul` and `x/ane/linear`, validates linear
  dimensions before buffer allocation, preserves `RMSNorm` epsilon when
  rescaling inputs in `x/ane/mil`, restores `!darwin` API parity and selector
  guards, and adds layout, hybrid ANE–Metal decode, and reload probes.
- **`x/powersample`:** Reads named IOReport counters directly without silent
  fallback.

### Notes for maintainers

Verified with `GOWORK=off`: full `-race` replay across `dispatch`, `xpc`,
`network`, and `x/xpctensor` (189/189 PASS, `CGO_ENABLED=0` PASS, `IOStop`
20/20), `-short -race` across `coreml`, `private/appleneuralengine`,
`x/ane/mil`, `x/coremlcompiler`, and `x/powersample`, and `linux/arm64`
cross-builds for portable `x/ane/...` and `x/coremlcompiler` packages.

## v0.7.2

### WindowServer, Hotkeys, TCC, Accessibility, and HID (`private/*`, `carbon`, `x/*`)

- **`private/skylight`, `x/skylight`:** Binds 31+ WindowServer SPIs including
  atomic key-focus steal/release (`SLPSStealKeyFocusReturningID` /
  `SLPSReleaseKeyFocusWithID`), connection/global notify procs and 21
  `SLSNotifyEvent` constants, window/Space/bounds/level/tag/symbolic-hotkey
  queries, `MainConnectionID`, `FrontProcessPID`, and `RestoreFrontProcess`.
- **`carbon`, `x/hotkey`:** Adds zero-cgo `Carbon.framework` (`HIToolbox`)
  bindings for global hotkeys (`RegisterEventHotKey`, `InstallEventHandler`,
  `GetEventParameter`), Text Input Sources (`TIS*`), `LMGetKbdType`,
  `CopySymbolicHotKeys`, and `IsSecureEventInputEnabled`, plus `x/hotkey`
  (`Manager` + `TranslateKey` via `coreservices.UCKeyTranslate`).
- **`private/tcc`:** Adds zero-cgo `TCC.framework` preflight, request, reset,
  audit-token, and restriction bindings plus 7 borrowed `kTCCService*`
  `CFStringRef` constants.
- **`x/axuiautomation`, `x/eventtap`, `x/iokit`:** Adds `AXTextMarker*`/Range,
  `CopyParameterizedAttribute`, `AttributeNames`, `SetAttribute`,
  `RemoveNotification`, `AXObserverCreateWithInfoCallback`, `AXValueGetType`,
  `AXUIElementCreateWithRemoteToken`, and `IsTrustedForTarget`; adds `x/eventtap`
  (OS-locked `CFRunLoop` `CGEventTap` with timeout auto-reenable) and `x/iokit`
  (`HIDMouse` over `IOHIDSystem` + `IOHIDPostEvent`).
- **`private/security`, `private/viewbridge`, `private/quartzcore`,
  `private/virtualization`, `x/vzkit/usbpassthrough`:** Adds `private/security`
  companion for 14 headerless ML-DSA/ML-KEM/Curve25519 SPIs, `private/viewbridge`
  (`NSRemoteView`, `NSServiceViewController`), `private/quartzcore` (`CAFilter`
  + 16 filter keys), and refreshed `private/virtualization` +
  `x/vzkit/usbpassthrough` bindings.

### Framework & Runtime Hardening (`dispatch`, `xpc`, `foundation`, `appkit`, `coregraphics`, `applicationservices`, `accelerate`, `coreimage`, `avfoundation`, `objc`)

- **`dispatch`, `xpc`, `x/xpctensor`, `foundation`:** Fixes P0/P1/P2 Dispatch,
  XPC, and `NSXPCConnection` bugs (block borrow leaks, constructor bounds,
  timer flakes, reply ownership, codec, canary race, and cancellation), plus
  callback ownership fixes and invalid sync-wrapper removals.
- **`appkit`, `coregraphics`, `applicationservices`:** Adds
  `NSApplicationDidChangeSafeVisibleFrameNotification`, 6 `CGSession*` keys,
  and `KAXTrustedCheckOptionPrompt` / `KAXTrustedCheckOptionTargetBundleIdentifier`
  (with borrowed `*Ref` globals).
- **`accelerate`, `coreimage`, `avfoundation`, `objc`:** Restores `VImage_Flags`
  and `objectivec.IObject` signatures, adds typed
  `AVAssetWriterInput.AppendSampleBufferRef(coremedia.CMSampleBufferRef)`, and
  adds `objc` runtime protocol allocation/registration/encoding bindings.

### Swift bindings release candidate (`swift/v0.8.0-rc.1`)

- Lands the standalone `github.com/tmc/apple/swift` submodule (Go 1.27,
  `swiftgo v0.2.3`, zero `replace` directives) with 5 promoted zero-cgo
  workflows: `foundation` `Data` (including 1,095× faster bulk `CopyBytes`),
  `cryptokit` AES-GCM, `foundationmodels` (5-line API, native `iter.Seq2`
  streaming, `SchemaFor[T]`/`RespondJSON[T]` guided output, and direct zero-cgo
  `WithGoTools`), `network` TCP loopback, and `metal` blit/compiler.

## v0.7.1

### Security borrowed `CFStringRef` globals (`security`, `corefoundation`)

- **`security`:** Exposes **507** borrowed native `<Name>Ref`
  `corefoundation.CFStringRef` globals alongside existing Go string copies
  (e.g. `KSecClassRef`, `KSecClassGenericPasswordRef`) via `objc.IDValueAt`,
  enabling zero-allocation `CFDictionary` queries (such as `lds.li/keychain`)
  with a `CFDictionary`/`CFEqual` ownership regression test.
- **`corefoundation`:** Fixes `ExampleCFArrayGetCount` to pass a valid element
  pointer.

### AppKit static-const namespace initialization (`appkit`)

- **`appkit`:** Fixes [tmc/apple#4](https://github.com/tmc/apple/issues/4) by
  populating `NSModalResponses` (`OK`, `Cancel`, `Stop`, `Abort`, `Continue`)
  and 6 other AppKit `static const` namespace structs directly via composite
  literal initializers in `appkit/global_vars.gen.go`, with
  `TestNSModalResponses` regression coverage.

### Notes for maintainers

Verified with `GOWORK=off`: `go test -race -count=1 ./appkit ./security
./corefoundation`, `CGO_ENABLED=0 go test -count=1 ./security ./corefoundation`,
`GOOS=darwin GOARCH=amd64 go build ./security ./corefoundation`, and
`go build ./appkit ./examples/appkit/file-picker`.

## v0.7.0

### Go toolchain floor & breaking ABI/API cleanups

- **Go 1.26 floor:** Bumps the root module's `go.mod` requirement from
  `go 1.25.0` to `go 1.26.0`.
- **`security` ABI fix:** Fixes `CE_GeneralNameType` width (`int` → `uint32`
  matching `certextensions.h`), aligning `CE_GeneralName` and
  `CE_AccessDescription` with the macOS SDK and adding `layout_gen_test.go`
  (43/43 proved structs, 0 mismatches).
- **`endpointsecurity`:** Opts into `omit_try_wrappers`, removing redundant
  `Try*` twins in favor of native `Es*` status-code returns.
- **`x/hvfkit`:** Uses typed `hypervisor.HVMemoryFlags` and
  `hypervisor.HVAllocateFlags` instead of untyped `uint64` flags.

### Metal MoE megakernels (`x/metalmoe`)

- Adds `x/metalmoe`, `x/metalmoe/quant`, `x/metalmoe/specdecode`, and
  `x/metalmoe/qwen4` covering work-stealing MoE megakernels, mmap safetensors
  loading, Mirai-M/S Trellis kernels, and a Qwen4-35B-A3B-S CPU reference
  decoder.

### Accessibility scripting submodule (`github.com/tmc/apple/x/axscript`)

- Adds the standalone `x/axscript` module (`github.com/tmc/apple/x/axscript`,
  tagged `x/axscript/v0.1.0`) integrating macOS accessibility automation with
  `rsc.io/script` and `txtar` via `x/axscript/axscripttest` (main-thread
  dispatch with panic propagation and restricted script environment).

### Notes for maintainers

Verified with `GOWORK=off`: full root `go build ./...` and
`go test -run='^$' ./...`, `-short -race` across `x/metalmoe/...`, `x/hvfkit`,
`security`, `endpointsecurity`, `hypervisor`, `x/workgroup`, `entitlements`,
and `x/appletest`, and `go vet ./...` + `go test -race ./...` on
`x/axscript/...`.

## v0.6.24

### High-level Metal compute & unified memory (`x/metal`, `x/metalmem`)

- **`x/metal`:** Adds a high-level Metal compute ergonomics package covering
  device/queue setup, MSL shader compilation, command-buffer encoding and
  dispatch, GPU timing, and capture helpers.
- **`x/metalmem`:** Adds typed unified-memory slices, zero-copy `mmap` buffer
  backing, arena allocation, and buffer lifecycle tracking.

### Core topology, QoS, and real-time scheduling (`x/workgroup`)

- **Apple Silicon core topology:** Adds `PerfLevels`, `PerformanceCores`, and
  `EfficiencyCores` via `hw.perflevelN` sysctls for sizing P-core and E-core
  worker pools.
- **Relative-priority & real-time scheduling:** Adds `RunPinnedPriority` for
  relative priority offsets within a QoS class, plus zero-cgo Mach
  `THREAD_TIME_CONSTRAINT_POLICY` helpers (`TimeConstraint`,
  `SetThreadTimeConstraint`, `ClearThreadTimeConstraint`, and
  `RunTimeConstrained`, which isolates real-time OS threads so Go never
  reuses RT-tainted threads for QoS calls).

### Generated entitlements & framework fixes (`entitlements`, `x/appletest`, `network`, `speech`, `x/jaccl`)

- **`entitlements` & `x/appletest`:** Adds the stdlib-only generated
  `github.com/tmc/apple/entitlements` package with 248 Apple Bundle Resources
  entitlement constants and `Plist(keys ...string) []byte`, wired into
  `x/appletest`.
- **`network` & `speech`:** Fixes `NWEthernetAddress` array-typedef decay in
  `network` and regenerates `speech` so completion-handler methods (including
  `SFSpeechRecognizer.RecognitionTaskWithRequestResultHandler`) defer block
  cleanup instead of leaking Go block handles.
- **`x/jaccl`:** Folds 2-cable p2p/AllGather striping, Ring fast path, atomic
  `Group` state, and async copy worker support.

### Notes for maintainers

Verified with `GOWORK=off` on `go 1.25.0` module floor: full `go build ./...`
and `go test -run='^$' ./...`, `-race` tests across `entitlements`,
`x/appletest`, `x/workgroup`, `x/metal`, `x/metalmem`, `x/jaccl`, `network`,
`speech`, and auto-signed `hypervisor` + `x/hvfkit`, plus `CGO_ENABLED=0`,
`GOOS=darwin GOARCH=amd64`, and `GOOS=linux GOARCH=arm64` cross-builds.

## v0.6.23

### Kernel ABI, layout, and enum hardening (`kernel`)

- **Array-typedef decay & full SDK layout audit:** Fixes `Uuid_parse`
  (`Uuid_string_t` `[37]byte` parameter decay) and chained/macro-extent array
  typedefs, verifies all 613/613 `kernel` struct layouts against the SDK
  (`layout_gen_test.go`, 0 mismatches), recovers 77/83 all-zero enum blocks,
  and adds `functions_audit_test.go` plus `FuzzUuidParseUnparse`.

### Hypervisor ergonomics & entitlement self-signing (`x/hvfkit`, `x/appletest`)

- **`x/hvfkit`:** Drops the private `purego` `osRelease` helper in favor of
  `hypervisor.OSRelease`, removes hot-path closure allocations via direct
  `checkReturn` (`%w` `HVReturn` wrapping), wires zero-alloc
  `GetReg`/`GetSysReg`, adds batched `SaveGPRegs`/`LoadGPRegs`/`SaveFPRegs`/
  `LoadFPRegs`, and adds an entitlement-gated live VM + `0 allocs/op` test.
- **`x/appletest`:** Adds a stdlib + `x/codesign` `TestMain` helper
  (`RunWithEntitlements`, `HasEntitlement`, `Plist`) that ad-hoc signs a
  temporary copy of the test executable so `go test ./hypervisor ./x/hvfkit`
  runs live entitled VM tests out of the box.

### `x/*` bug fixes and lifecycle hardening

- **`x/ondeviceasr`:** Serializes audio append/end/teardown against `Close`,
  retains streaming `SFSpeechRecognitionTask` handles across cancellation,
  honors PCM stride and WAV frame validation, and handles cancellation and
  Unicode keyword boundaries.
- **`x/plist`:** Propagates XML write errors, rejects numeric overflow and
  unsupported conversions in `Marshal`/`Unmarshal`, widens binary date
  encoding beyond `time.Duration` limits, and preserves signed zero, large
  floats, and typed values across XML/JSON/binary round-trips.
- **`x/duplexaudio`:** Aligns `AudioBufferList` storage for `-race`/`checkptr`
  in `deviceChannels` and serializes engine shutdown and restart.
- **`x/compression`:** Pins buffers across FFI calls and propagates stream
  errors.
- **`x/fswatch`:** Matches unanchored globs against each path component.
- **`x/coremlcompiler`:** Reserves existing identifiers during MIL program
  sanitization so renamed symbols never collide or leave `ModelDescription`
  references stale.

### Offline fuzzing coverage and examples

- **Zero-dependency stdlib fuzzers:** Adds `testing.F` fuzz suites across
  `kernel`, `x/coremlcompiler`, `x/coremlconfig`, `x/coremlruntime`, `x/ane`,
  `x/ane/mil`, `x/vzkit/network`, `x/compression`, `x/duplexaudio`, `x/ossync`,
  `x/ondeviceasr`, `x/audiocodec`, `x/metalcache`, and `x/xpctensor`.
- **Examples:** Adds `examples/networkextension/networkrelay-tailnet-demo`
  with dry-run `save`/`remove` defaults; propagates stream errors in
  `examples/speech/live-dictation` and validates `-n` in
  `examples/soundanalysis/listen`.

### Notes for maintainers

Verified with `GOWORK=off`: full non-worktree `go test -run='^$'`, plain
auto-signed `go test ./x/appletest ./hypervisor ./x/hvfkit` (0 skips,
0 allocs/op on all hot-path calls), `-race` tests across `kernel`,
`x/ondeviceasr`, `x/plist`, `x/duplexaudio`, `x/compression`, `x/fswatch`,
`x/coremlcompiler`, `x/ane/mil`, and `x/vzkit/network`, and fuzz passes on
`FuzzUuidParseUnparse`, `FuzzParse`, and all 13 ANE/CoreML fuzz targets.

## v0.6.22

### Hypervisor, Kernel FFI, and `internal/appleffi`

- **`internal/appleffi` and `purego v0.11.3`:** Adds the ejected inline FFI
  dispatch package under `internal/appleffi` (including sibling
  `CallFloat4`/`CallFloat4Widths`, `CallV128`, and opt-in g0-stack
  `CallOut1..7` dispatchers with zero drift on `ffi-eject`-generated files)
  and routes `hypervisor`, `kernel` (`Mach_msg`, `Thread_get_state`,
  `Thread_set_state`), `objc`, and `objc/objcinspect` hot paths through
  zero-allocation `appleffi` dispatch (bypassing `reflect.MakeFunc`).
- **`hypervisor` ABI, performance, and macOS 27 support:**
  - Fixes `HVVCPUSetSIMDFPReg` (128-bit vector by value via `appleffi.CallV128`),
    `HVVCPUConfigGetCcsidrEl1SysRegValues` (`*[8]uint64` matching C's
    `uint64_t values[8]`), 64-bit `HVMemoryFlags`/`HVAllocateFlags` constant
    types, declarative `HVReturn` arm64 error codes/`Error()`/`Err()`, and
    adds `OSRelease` for retained `os_object` handles.
  - Adds batched arm64 register-bank trampolines (`SaveGPRegs`, `LoadGPRegs`,
    `SaveFPRegs`, `LoadFPRegs` via `appleffi.Call3`/`Call4`), zero-alloc
    g0-stack `GetReg`/`GetSysReg`, and `CallOut*`-backed `HVVCPUGetReg`/
    `HVVCPUGetSysReg` (`0 B/op`, `0 allocs/op`, `-99.11%` geomean latency in
    `benchstat`).
  - Drops `Try*` twins in favor of returning `HVUnsupported` with
    `SymbolAvailable`/`SymbolError`, splits arch-divergent symbols into
    `functions_{arm64,amd64}.gen.go`, adds macOS 27.0 arm64 symbols and
    `HVTlbiOp`, removes `objc`/`objectivec` dependencies (`purego` + stdlib
    only), and adds entitlement-gated arm64 VM/vCPU smoke, ABI, and zero-alloc
    tests.
- **`kernel` Mach exceptions:** Exports Mach exception constants and
  `NDR_record` with live tests, and moves `Thread_get_state`/`Thread_set_state`
  onto `appleffi.Call4` alongside `Mach_msg` (`appleffi.Call7`) for 0-alloc,
  GC/STW-safe Mach exception handling.

### Repo-wide ABI, block, global-var, struct, and enum fixes (32 frameworks)

- **Block callback safety (`blocks.gen.go`):** Eliminates runtime panics in
  `objc.NewBlock` by removing `string` params/returns, `float32`/`float64`
  returns, and ObjC wrapper structs passed by value across regenerated
  frameworks; fixes `SecKeyGeneratePairBlock` to use `SecKeyRef`.
- **Global variable ABI (`global_vars.gen.go`):** Fixes `objc.ValueAt[T]`
  widths and pointer dereferences in `coreimage` (`kCIFormat*` as `int32`),
  `vmnet` (`vmnet_*_key` as C strings), and `accelerate`
  (`kvImage_*Matrix_ITU_R_*` pointer deref), covered by runtime smoke tests.
- **C FFI signatures, structs, and enums:** Fixes C array parameter decay
  (`accelerate`, `coregraphics`, `appkit`, `coretext`, `coreservices`,
  `corevideo`), multi-level `**T`/`***T` out-param depth (`accelerate`,
  `iokit`, `appkit`, `corewlan`, `applicationservices`, `coreservices`),
  `uuid_*` out-params, variadic (`...`) C function skipping, `[N]T`/`[]T`
  `RegisterFunc` guards, 11 SIMD struct layouts (`metalperformanceshaders`,
  `modelio`), `kernel.Vnode_attr.Va_type`, `Cblas_i*amax` `int32` returns,
  `IOHIDGetParameter` `*IOByteCount`, 15 Flag/Options/Mask/Mode enums,
  libclang enum value resolution, and removes 43 empty `os_*_protocol.gen.go`
  shells.
- **Protocol and sync-wrapper fixes:** Preserves inherited protocol erasure
  weakenings in `appkit` (`NSTextCheckingClient.ValidAttributesForMarkedText`),
  restores `avfoundation` `AVAssetWriter.FinishWriting(ctx)` alongside
  `compat_deprecated.go`, and routes `objc/objcbridge` `blockInvoke` through a
  `//go:uintptrescapes` helper.

### ANE MIL helpers (`x/ane/mil`)

- **ModernBERT/encoder lowering:** Adds `GenLayerNorm` (overflow- and
  zero-safe FP16 LayerNorm over axis 1), `BuildSlidingWindowMaskBlob`, and
  `BuildRoPEHalfSplitCosSinBlobsWithTheta` with live ANE value tests.

### RDMA and JACCL (`x/jaccl`, `rdma`, `objc`)

- **Page-aligned MR length guard:** Restores `length&mask == 0` in
  `mrCache.isAligned` so non-page-multiple `RegisterBuffer` calls fall back
  cleanly to staging rather than failing sends with `IBV_WC_LOC_PROT_ERR`
  (status 4) or logging `IOConnectUnmapMemory kr=0xe00002bc` on Apple's
  `IOUserRDMA` provider. Callers registering a page-aligned backing slab
  continue to get zero-copy direct-MR hits on arbitrary sub-slices via
  `Lookup`.
- **Nil-context & macOS 26+ guards:** Validates nil context before symbol load
  in `rdma` and guards macOS 26+ Virtualization selectors in `objc`.

### macOS 27 runtime and toolchain compatibility

- **`x/powersample`:** Tracks seen IOReport Energy Model channels instead of
  treating zero combined delta as a channel-rename error, and skips
  `TestLiveMeter` when host PMGR CPU Energy counters are frozen.
- **`x/lldb`:** Prefers Xcode's `SharedFrameworks/LLDB.framework` over the
  CommandLineTools copy whose `debugserver` stalls on macOS 27, and keeps
  C-string arguments alive across `LaunchSimple`.
- **`x/metal4` and `examples/metal/metal4-ml-network`:** Searches `Xcode.app`
  and `Xcode-beta.app` for `metal-package-builder`, returns `ErrToolNotFound`
  when `MetalToolchain` is uninstalled, and skips hardware ML package tests
  accordingly.
- **`examples/metalperformanceshadersgraph/flash-sdpa-bench`:** Uses `float32`
  scales and dequantizes `int4` weights to `float32` before casting to `bf16`
  to avoid macOS 27.2.1's broken fused `int4->bf16` matmul.
- **`x/workgroup` and `examples/os/workgroup-decode`:** Avoids the Background
  QoS syscall hang on build `26B131`, runs the decode comparison at `Utility`
  on that build, and reports worker startup errors instead of hanging.
- **`examples/corespotlight/semantic-index` and
  `examples/audiotoolbox/opus-aac-stream`:** Cleans up Spotlight items by
  recorded identifiers and moves AudioConverter timing assertions into a
  benchmark while keeping quality/compression tests and CLI timing gates.

### Notes for maintainers

Verified with `GOWORK=off`: full non-worktree `go build` (454 packages + 3
test-only packages) and `go test -run='^$'`, `darwin/amd64` (251 packages +
7/7 Rosetta 2 ABI tests), `GOOS=linux GOARCH=arm64`, `GOOS=windows
GOARCH=amd64`, `CGO_ENABLED=0`, `go test -race -count=1 ./internal/appleffi
./x/jaccl ./rdma ./objc/... ./hypervisor/... ./kernel/... ./glkit
./coregraphics ./accelerate ./coremedia`, runtime `global_vars` smoke tests
(`./coreimage`, `./vmnet`, `./accelerate`), `ffi-eject -verify`, and ad-hoc
signed Hypervisor entitlement tests (12/12 PASS, 0 allocs/op on all hot-path
calls).

## v0.6.21

### Hardened RDMA and JACCL (`x/jaccl`)

- **UC stall detection and peer abort recovery:** Adds built-in `OpTimeout`
  wire-stall detection (scoped to wire stalls after peer arrival), TCP peer
  abort propagation, a `closeControl`/`abortPeers` race fix, TCP epoch queries
  to detect chunk-0 UC loss without bounding arrival, and
  `TestStrictUCDropBehavior` for UC message loss adjudication.
- **QoS, stripe pool, and multi-wire AllReduce:** Defaults to sticky-M
  `UserInteractive` QoS (caching `stickyThread` only when `lockWireThread`
  promotes the OS thread), adds `Config.WireQoS`, introduces a zero-alloc
  `stripePool` with persistent per-wire QoS, interleaves 2-rank multi-wire
  AllReduce on a single thread, and optimizes the small-message decode fast
  path and NEON sum kernels.
- **MR cache improvements:** Supports sub-range MR lookup, multi-PD buffer
  registration, and non-page-multiple lengths for page-aligned buffers.

### Hardened ANE (`x/ane` and `examples/ane`)

- **macOS 27 host compatibility:** Keys `_ANEInMemoryModelDescriptor` inner
  weight dictionaries by cleaned bundle-relative path (fixing
  `verifyBundleAtPath: invalid model` on multi-weight MIL bundles on macOS
  27.2.1) and uses `eventTypeSignal = 0` on `_ANESharedSignalEvent` (fixing
  shared-event timeouts on macOS 27.2.1).
- **Preflight validation and named MIL procedures:** Validates raw MIL and
  weight blobs before compile (`x/ane/preflight.go`) and exposes named MIL
  procedures and per-call links (`x/ane/procedure.go`).
- **Benchmarks:** Adds `examples/ane/coremlbench` comparing warmed Core ML
  prediction (including reusable output backings) against direct ANE
  evaluation, requiring verified ANE placement before timing.

### Notes for maintainers

Built on top of `v0.6.20` (`generation/macos26-arm64.json`, macOS 26.5 SDK
ceiling / 26.0 runtime floor, no binding regeneration). Verified with
`GOWORK=off`: `go build ./...`, `go test -run='^$' ./...`,
`GOOS=linux GOARCH=arm64 go build ./x/ane/... ./x/espresso ./x/coreml*`,
`go test -race -count=1 ./x/jaccl ./rdma ./objc/...`, live ANE tests
(`./x/ane/...`, `./examples/ane`, `./examples/iosurface/ane-metal-pingpong`),
`./internal/signaturegate`, and `applegen verify --tree .`.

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
