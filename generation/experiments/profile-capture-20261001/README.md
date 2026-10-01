# Historical profile-capture experiment (2026-10-01)

These artifacts preserve the CoreFoundation experiment at API ceilings 26.0
and 27.0. The current release candidate uses ceiling 26.5, with runtime floor
and deployment target 26.0, in `generation/macos26-arm64.json`. These historical
profiles must not replace it. These receipts do not qualify the integrated
generator or the current 26.5 ceiling.

## Original experiment recipe

These schema 2 profiles record locally measured SDK and tool identities. They
select generation inputs, not runtime support. The macOS 26 profile uses SDK
26.5 build 25F70 and an API introduction ceiling of 26.0. The macOS 27 experiment
uses SDK 27.0 build 26A5406c and ceiling 27.0. Both declare deployment and runtime
floor 26.0 and retain deprecated APIs. Floor 26.0 requires separate runtime
qualification; generating on a newer SDK does not establish it.

From the isolated appledocs source, create the output directory and build one
generator binary:

```sh
mkdir -p "$HOME/tmp/apple-profile/bin"
go build -o "$HOME/tmp/apple-profile/bin/applegen" ./cmd/applegen
```

To measure a replacement profile, select the
local installation explicitly and require its exact version. This command emits
JSON only after successful validation; write it to a candidate file and review
before replacing a checked-in profile.

```sh
DEVELOPER_DIR=/Applications/Xcode.app/Contents/Developer \
SDKROOT=/Applications/Xcode.app/Contents/Developer/Platforms/MacOSX.platform/Developer/SDKs/MacOSX.sdk \
MACOSX_DEPLOYMENT_TARGET=26.0 \
"$HOME/tmp/apple-profile/bin/applegen" profile \
  --name macos26-arm64 --sdk-version 26.5 --sdk-build 25F70 \
  --target arm64-apple-macosx26.0 --target-macos 26.0 \
  --runtime-floor 26.0 --skip-deprecated 0
```

For the 27 experiment, use Xcode-beta.app, --name macos27-arm64,
--sdk-version 27.0 --sdk-build 26A5406c and --target-macos 27.0. Keep the
26.0 deployment/floor only when that is the intended policy. Do not change
xcode-select globally. SDKROOT and MACOSX_DEPLOYMENT_TARGET conflicts fail.

From a package directory in an isolated full module output tree, generate with
an immutable, complete module-root sibling snapshot. Pin the documentation input
and retain the package's handwritten/template sources. Use absolute paths:

```sh
NO_CACHE=1 APPLEGEN_OWNERSHIP_CACHE=off \
DEVELOPER_DIR=/Applications/Xcode.app/Contents/Developer \
SDKROOT=/Applications/Xcode.app/Contents/Developer/Platforms/MacOSX.platform/Developer/SDKs/MacOSX.sdk \
MACOSX_DEPLOYMENT_TARGET=26.0 \
"$HOME/tmp/apple-profile/bin/applegen" generate \
  --framework CoreFoundation --output "$OUTPUT" \
  --module github.com/tmc/apple --constructor-aliases --skip-deprecated=0 \
  --generation-profile "$PROFILE" --sibling-root "$SIBLINGS" --strict
```

Preserve all original directive flags for other packages. Run generations
sequentially. Compare generated file bytes across two fresh identical input
snapshots; receipt timestamps and output paths are informational and differ.
Use applegen provenance --check --generation-profile "$PROFILE"
--generator-sha256 "$BINARY_SHA256" "$OUTPUT" corefoundation to verify the
recorded profile and emitted hashes for that explicit package.

--target-macos is an API introduction ceiling. It does not select the SDK or
promise runtime safety. Unknown introduction metadata remains a separate gap.
Before adopting a ceiling, review the API diff against the shipping module:
filtering newer symbols may remove existing exports. Private framework image
UUID/hash and operation-specific ABI/runtime evidence are separate from these
profiles; a matching SDK profile does not qualify a private binary.

The original aggregate receipt is preserved byte for byte in `receipts/qualification.original.json`. The reviewed summary in `receipts/qualification.json` corrects its malformed Apple commit transcription and identifies the historical scope. Per-run receipts, profiles and the output archive remain byte for byte unchanged from artifact commit `436575a0f9e38ac4b9e2a3f5d07f249763da8b46`.
