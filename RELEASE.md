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

### Known issues

`internal/signaturegate` fails on this release. The failures are recorded
deliberately rather than suppressed; each one names a real defect in the
generated bindings. The gate is differential against `v0.6.17`, so a finding
means "this differs from the pin", never "this is wrong" — and a green gate
means only that nothing new differs.

The gate reports twenty-five degradations against the `v0.6.17` pin: four
already recorded in `knownFindings`, and twenty-one new. All twenty-one are in
`private/*`, and they fall into the two groups below headed *Dual-spelled
Foundation classes* (eight findings across five classes) and *Cross-package
references* (thirteen findings).

A third defect is described here as well, and it is the most serious: the
anonymous-union collapse. It is **not** among the twenty-one. `degradedTo` only
reports the direction that loses information, so a field going from
`unsafe.Pointer` to a named type reads to the gate as a repair — and this
collapse is exactly that shape, `unsafe.Pointer` becoming
`private/virtualization.Union`. The gate is structurally unable to see it. This
is the same blind spot as the `allOpaqueRecords` note below, and the reason the
union group is counted separately here rather than folded into the twenty-one.

**Anonymous unions collapse to one identity.** Anonymous union members lower to
the bare word `union`, which resolves to a single owner,
`private/virtualization.Union`. That type describes a Virtualization serial
port, and it is now the declared type of fourteen fields across
`private/iogpu`, `private/skylight` and `private/xcode/gtshaderprofiler`, none
of which are serial ports. It is also a layout change: the affected structs
measure four times their previous size, and the three packages gained an import
of `private/virtualization` they did not have at `v0.6.17`. Callers passing
these structs across the framework boundary will have the wrong layout. This is
the most serious item here.

**Dual-spelled Foundation classes resolve to neither spelling.** Five Foundation
classes carry both a bare and an `NS`-prefixed Go name — `NSUserDefaults`,
`NSURLSession`, `NSProgress`, `NSFileHandle` and `NSTimer`. Sites that had
selected the bare spelling now select nothing and fall back to
`unsafe.Pointer`, even where the `NS` spelling is declared in the same file.
Both spellings still exist; nothing was renamed or removed. This is lossy but
not unsound.

**Cross-package references between private packages are lost.** Where the
consumer had no local copy, the reference degrades to `unsafe.Pointer`
(`private/coreml` and `private/avfaudio`). Where the generator synthesized one,
the declaration is duplicated into the consumer package, byte-identical to the
original (`private/espresso` holds copies of five `private/appleneuralengine`
analytics types). Both are the same ownership failure.

### Notes for maintainers

`TestNoAllOpaqueRecords` reports that the `allOpaqueRecords` entry for
`gtshaderprofiler.GTAGX2ShaderProfilerProgramAddress` no longer reproduces and
asks for its deletion. **Do not delete it.** It stopped reproducing because the
record degraded rather than improved: its two `unsafe.Pointer` fields became
`virtualization.Union` fields under the collapse described above. The predicate
is satisfied because the fields are no longer opaque, not because they are now
right.

The gate's census walks the working tree, so untracked generated files are
counted. Qualify a release from a clean checkout, or the record counts will
describe a tree that is not in the repository.

The generator does not reproduce this tree. The committed bindings build clean,
but a cold regeneration from `appledocs` at `801ee0e29a` differs from the
committed output by 4062 added, 5893 removed and 1265 changed exported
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
`accelerate` vector types opaque. That work is v0.7.1 material; none of it is in
this release.

`private/appleneuralengine.AnalyticsData` is laid out incorrectly. The runtime
encoding is `{uint32, uint32, char[0]}`, eight bytes with a flexible array
member; the Go declaration ends in an `unsafe.Pointer` and measures sixteen.
This predates `v0.6.17`, so it is identical on both sides of the gate's diff and
the gate cannot see it. It is fixed in the generator — `appledocs`
`3689d505cb6` emits the flexible array member as zero storage, bringing the
declaration to eight bytes and alignment four — but that fix is not in this
release's output.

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
