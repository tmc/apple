# Historical CoreFoundation qualification

Current release profile: API ceiling 26.5, runtime floor/deployment 26.0. This experiment used ceiling 26.0; its receipt profile keys are intentionally unchanged.

## Recorded evidence

Measured on 2026-10-01. Generator source: appledocs 8b2f09bc2a685aed7533d3f4085e1f852ee5be4b.
The binary was built from the same source changes before that commit; its exact
hash is retained in receipts/qualification.json. Apple sibling and package
inputs were archived from 4e737632a481f97b231f35f958c9cbf9cf5f863c.

| Evidence | macOS 26 profile | macOS 27 experiment |
|---|---|---|
| Measured SDK | 26.5 / 25F70 | 27.0 / 26A5406c |
| API ceiling | 26.0 | 27.0 |
| Compiler deployment / declared runtime floor | 26.0 / 26.0 | 26.0 / 26.0 |
| Sequential cold strict CoreFoundation generations | 2 passed | 2 passed |
| Emitted file hashes within pair | 9 identical | 9 identical |
| Recorded profile/output provenance checks | 2 passed | 2 passed |
| Native runtime qualification | not run | not run |
| Complete module / private ABI qualification | not established | not established |

Both profiles produced the same nine files; receipts/corefoundation-output.txtar
retains those exact bytes. Receipt timestamps, paths, argv and working-directory
identity differ between scratch runs. Docs, tools, siblings, package sources,
generator binary and profile identity agree within each profile pair. The docs
were read from the local cache; their recorded digest agrees across all four
runs. A future replay needs retained content with that digest, not merely the
same cache path. Full module-root sibling sources were used; output trees
contained the Objective-C runtime and own-package sources. The generator's
warnings about empty private/xcode sibling type inventories were retained in
scratch logs. No shipping framework files were replaced.

CoreFoundation omitted zero top-level symbols at either ceiling and measured
zero packed records. These runs demonstrate bounded reproducibility, not broad
availability filtering or ABI coverage. Existing synthetic introduction-filter
and runtime-floor tests separately passed.

Validation commands in isolated appledocs:

```sh
go test ./internal/generationprofile -count=1
go test ./cmd/applegen -run 'TestProfileCommand|TestGenerationProfile|TestProfileRequires|TestResolve' -count=1
go test ./internal/generator -run 'TestTargetMacOS|TestIntroductionReport|TestRuntimeFloorClassIntroduction|TestRetainedEnumStillRespectsIntroductionCeiling' -count=1
```

Actual CLI negative controls exited 1 before output creation:

- macOS 26 profile plus --target-macos 27.0: conflicting API ceiling.
- macOS 26 profile plus --skip-deprecated=all: conflicting deprecation policy.
- macOS 27 profile with the SDK 26 installation: SDK 26.5 does not match 27.0.

The full cmd/applegen and generator suites were not run. Private binary identity,
OS runtime evidence, shipping API diffs and profile promotion remain separate
release work. The initial macOS 26 root profile was reviewed at ceiling 26.0 and matched the
measured capture then. Root subsequently selected ceiling 26.5 to preserve
existing 26.x exports. These historical 26.0 receipts do not qualify that updated
profile or the integrated generator. For example, v0.6.20 exports the macOS 26.4 Metal
MTLDeviceErrorDomain and SupportsPlacementSparse APIs, which a 26.0 ceiling
would remove.

Scratch outputs and logs: ~/tmp/apple-profile-D3A5758F. The representative output
archive and four receipts are committed here; no binaries are staged.

The original aggregate receipt is retained as `receipts/qualification.original.json`;
`receipts/qualification.json` is a corrected summary. Per-run receipt bytes are
unchanged. The Git-origin audit is recorded in `receipts/sibling-lineage.json`.
