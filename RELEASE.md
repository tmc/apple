# Release notes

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
