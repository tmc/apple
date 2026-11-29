# Release notes

## v0.7.0

### API changes

**`private/diskimages2` constructors lost their underscores.** Twenty-four
exported constructors were renamed, `NewDiskImageParamsASIF_XPCWithBackendXPC`
becoming `NewDiskImageParamsASIFXPCWithBackendXPC` and so on across the ASIF,
Locked, Plugin, RAM, Raw, SparseBundle and UDIF parameter classes. The mapping
is one to one: every one of the twenty-four removed names is the new name with
its underscores stripped, and no other declaration changed. Callers using the
old spellings will not compile.

This is confined to `private/diskimages2`. Underscore-bearing exported
declarations elsewhere in `private/*` are untouched at this release —
`private/espresso` still carries seventy-four, `private/coreml` twelve and
`private/skylight` three, unchanged from `v0.6.17` — so this is a one-package
change, not a tree-wide naming convention.

The package also gains two declarations, `BindFunc` and `SymbolAddress`. Those
are additive.

### RDMA and JACCL

- **`rdma` / `purego v0.11.3`:** Uses stock `github.com/ebitengine/purego v0.11.3`
  with zero `replace` directives and zero `syscallXABI0` linkname hacks.
  `rdmaCall3` invokes datapath verbs via `purego.SyscallN` (`0 allocs/op`).
- **`x/jaccl` ARM64 NEON / `FEAT_BF16` reductions:** Pure arm64 assembly
  (`CGO_ENABLED=0`) accelerates `Float32`, `Float16`, `Complex64`, `BFloat16`
  (using `BFCVTN`/`BFCVTN2` when `hw.optional.arm.FEAT_BF16 == 1`), `UInt8`, and
  `Int8` sums with portable `_default.go` fallbacks (`0 allocs/op`). `BFloat16`
  sum preserves ARM64 IEEE-754 NaN payload propagation matching upstream JACCL's
  native `__bf16` path on Apple M2+ (`FEAT_BF16`), whereas pre-M2 portable
  fallback canonicalizes NaN to `0x7fc0`.
- **`x/jaccl` strict UC pipeline, MR cache, and Darwin 27 gate:** Adds a
  credit-ACKed UC pipeline, `Group.RegisterBuffer` with a lookup-only hot-path
  MR cache (`0 allocs/op`), and inline `QOS_CLASS_USER_INTERACTIVE` pinning
  (plus optional `workgroup.RunPinned` for callers wanting once-per-thread QoS).
  Dynamic post-RTS direct MRs are gated on `kern.osrelease >= 27` (macOS 27.2+),
  keeping macOS 26 on staging slots to avoid the macOS 26 `IOUserRDMA` post-RTS
  `ibv_post_send` stall. Hardware qualification covers 2-Mac single-cable Mesh
  (with 3+ rank and multi-cable striping covered by offline `-race` tests).
- **`examples/rdma`:** Pipelines UC exchange in `metal-rdma-allreduce` with
  `-unified-trace` Perfetto JSON export and hardens `rdmaperf` with dial retry,
  signed errno handling, and a 1 MiB WR cap.

### Known issues

`internal/signaturegate` passes on this release. The degradation gate compares
against the `v0.6.17` pin and reports ten findings, all recorded in
`knownFindings`: four gtshaderprofiler arity corrections and the six described
below. A finding means "this differs from the pin", never "this is wrong", and
a green gate means only that nothing unrecorded differs. A defect present on
both sides of the diff is invisible to it.

Fourteen packages under `private/` were regenerated for this release, one at a
time with their sibling packages present. An earlier batch regeneration had run
without the packages that own their cross-framework types, and `applegen`
degrades a type it cannot find rather than failing. Regenerating repairs all
twenty-one degradations that batch introduced, including the dual-spelled
Foundation classes and the cross-package references. The anonymous-union
collapse is also gone: no field in the tree is typed
`private/virtualization.Union` any more. Each such field in `private/iogpu`,
`private/skylight` and `private/xcode/gtshaderprofiler` now has storage of its
record's measured size.

What the regeneration lost:

- `AVVCSessionManager.AudioSession` and `TTSSpeechManager.AudioSession`, with
  their setters, return and take `objc.ID` where they had `objectivec.IObject`.
  The property is typed `AVAudioSession`, which has no binding here, so both
  spellings are untyped.
- `SOPowerSavvyTimer.Timer` and `SetTimer` are gone. The type now embeds
  `foundation.Timer`, and the embedded field's name takes the method's.
- `CoreMLModelSecurityServiceToClientProtocol.ClientFeatureNamesWithReply` and
  `AUMessageChannel.SetCallHostBlock` are gone from their protocols, together
  with the block constructors only they used.
- `private/appleneuralengine.Location`, which nothing referenced, is gone.
  Another package declares an unrelated `Location`, and the generator gives the
  name to that one.
- `private/xcode/gtshaderprofiler.ShaderProfilerUSCSampleInfo` is unbound, and
  the one method that took a pointer to it now takes `*uintptr`. Its bitfields
  measure 8 or 16 bytes depending on declared types that the ObjC encoding
  omits, so no layout can be derived. The gate does not report this
  substitution.

The diskimages2 change to `AttachWithParamsHandleError` and
`ManagedAttachWithParamsHandleError` is a correction, not a loss. `handle` is an
object out-parameter (`^@`), which the method can now write through.

Two layout defects remain:

- `private/xcode/gtshaderprofiler.ExecutionHistoryCacheKey` is declared as a
  16-byte struct. Its runtime encoding is a union, which is 8 bytes.
- `private/virtualization` still declares `Union` and `Short`, placeholder
  records named after C keywords. Nothing references them.

### Notes for maintainers

The gate's census walks the working tree, so untracked generated files are
counted. Qualify a release from a clean checkout, or the record counts will
describe a tree that is not in the repository.

The fourteen regenerated packages come from `appledocs` `ef0949cd214` (branch
`fix-bitfield-layout`, not yet merged). That branch sizes records containing
bitfields and empty C++ classes. Without it, `private/xcode/gtshaderprofiler`,
`private/skylight` and `private/virtualization` abort on such records.
Regenerating the fourteen again, in the same order, reproduces them byte for
byte. Empty C++ base classes are still omitted from the encoding and so from
the computed size.

The generator does not reproduce the rest of this tree. Before the fourteen
packages above were regenerated, a cold regeneration from `appledocs` at
`801ee0e29a` differed from the committed output by 4062 added, 5893 removed and 1265 changed exported
declarations — a net loss of 1831, of which 1787 are on the public surface. The
baseline for that comparison was checked file by file against this tree: all
5860 committed `.gen.go` files are byte-identical to it, so the difference is
the generator's, not the baseline's. Do not claim in any announcement that
v0.7.0 was regenerated from `applegen` HEAD; it was not, and the two do not
agree.

The public constructor prefixing is also not in this release. The generator
renames bare constructor spellings to their prefixed forms — `NewNSString`
rather than `NewString` — but none of that has reached the committed bindings:
`foundation` declares the same 1131 `New*` constructors at this release as at
`v0.6.17`, with nothing added and nothing removed. It lands in v0.7.1 together
with deprecated aliases for the old spellings, so it is not a flag day.

Some of that difference is repair rather than regression — flexible-array tails
and vector unions are corrected to their measured C sizes — and the same
regeneration removes eighteen union-member setters and makes eight public
`accelerate` vector types opaque. Outside the fourteen regenerated packages,
that work is v0.7.1 material.

`private/appleneuralengine.AnalyticsData` is now eight bytes, matching its
runtime encoding `{uint32, uint32, char[0]}`. It was declared with a trailing
`unsafe.Pointer` and measured sixteen. The regeneration brought in `appledocs`
`3689d505cb6`, which emits a flexible array member as zero storage. The same fix
removes the trailing `unsafe.Pointer` field from three `private/iogpu`
records, `IOGPUResource`, `IOGPUSegmentListHeader` and
`IOGPUSegmentResourceListHeader`, whose encodings end in a flexible array
member. gorelease reports those three fields as removed.

The signature-evidence comments in `private/espresso/functions.gen.go` cite
third-party headers by absolute path in a local home directory — 139 exported
functions carry such a citation in their doc comment, so it is what pkg.go.dev
renders. Nothing like it appears at `v0.6.18`; all of it is new here. It is a
polish defect rather than a correctness one, and it cannot be repaired without
regenerating the package, so it stands for v0.7.1: the generator should emit the
citation as a repository-relative or bare path.

`go vet ./...` reports 703 findings, every one `possible misuse of
unsafe.Pointer`. This is not new: 650 of the 703 are in files byte-identical to
`v0.6.18`, so at most 53 could have been introduced here, and the check has been
red across previous releases. `go build ./...` is clean.
