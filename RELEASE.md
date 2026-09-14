# Release notes

## v0.7.0

### Known issues

`internal/signaturegate` fails on this release. The failures are recorded
deliberately rather than suppressed; each one names a real defect in the
generated bindings. The gate is differential against `v0.6.17`, so a finding
means "this differs from the pin", never "this is wrong" — and a green gate
means only that nothing new differs.

Twenty-one type degradations are outstanding, all in `private/*`, in three
groups.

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

`private/appleneuralengine.AnalyticsData` is laid out incorrectly. The runtime
encoding is `{uint32, uint32, char[0]}`, eight bytes with a flexible array
member; the Go declaration ends in an `unsafe.Pointer` and measures sixteen.
This predates `v0.6.17`, so it is identical on both sides of the gate's diff and
the gate cannot see it.
