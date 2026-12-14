# Preparing a macOS 26 release

The reviewed profile is [generation/macos26-arm64.json](generation/macos26-arm64.json).
It pins SDK 26.5 build 25F70 and compiler/libclang hashes, arm64 deployment 26.0,
API ceiling 26.5, intended runtime floor 26.0, and retention of deprecated APIs.
Select the actual Xcode with `DEVELOPER_DIR`, its SDK with `SDKROOT`, and
`MACOSX_DEPLOYMENT_TARGET=26.0`. Capture those tools with applegen's `profile`
command and compare the result with the reviewed profile before generation.
Installation paths are not part of the portable profile.

The API ceiling and runtime floor are separate. Availability still applies to
each exported API; exporting a macOS 26.4 declaration does not make it callable
on 26.0. Current native measurements on macOS 26.6.2 do not qualify the 26.0
runtime floor.

Build one retained generator binary from an exact clean appledocs revision.
Use two fresh equivalent Apple source worktrees, an immutable sibling binding
tree, and a frozen public cache root containing
`developer.apple.com/tutorials/data/documentation`. A bare documentation
directory can leave reads on the ambient cache in the current driver. Retain
source, profile, tools, documentation and sibling identities before and after
both runs.

In the pinned Darwin/arm64 Go 1.25.0 context, inspect the complete dry run:

```sh
export GOWORK=off GOOS=darwin GOARCH=arm64 GOTOOLCHAIN=go1.25.0
export GOFLAGS=-mod=readonly
export NO_CACHE=1 APPLEGEN_OWNERSHIP_CACHE=off APPLEGEN_KEEP_TMP=1
"$generator" regen "$candidate" --binary "$generator" --strict \
  --generation-profile "$profile" --sibling-root "$siblings" \
  --input "$docs" --readonly --packed \
  --verify-goos darwin --verify-goarch arm64 --dry-run
```

Preserve every original shipping directive flag, including prefixes,
constructor aliases and deprecation policy. Inventory all directives, emitted
packages and exclusions; do not qualify a filtered sweep as full generation.
The current reviewed scope is 103 directives, 104 emitted packages and 16
private native scopes, subject to actual source/dry-run inventory verification.

Common `--input` pins public documentation children only. Private and
private-companion directives retain their own manifest/discovery inputs;
runtime bootstrap is separate. Qualify all actual private images, including
loaded paths, OS build, hashes and shared-cache UUIDs where applicable. Retain
actual synthetic documents, prepared and gated manifests, and options. The
prepared manifest hash must match the options identity. Public docs and a
profile alone do not qualify private inputs.

Run the two cold generations sequentially with the same binary, environment and
inputs. Require the first run's successful completion, provenance/input checks
and native qualification before starting the second. Compare complete emitted
populations and contents; retain failures and classify metadata differences.

Require all five signature gates, native layout/enum/payload-adapter checks,
full standalone build/tests/vet and generator build/tests/vet in the explicitly
pinned Go 1.25.6 qualification context. Test the nested apple-vet module
separately, build it from its own module directory, and require a positive
original release-gate Bad/Good canary and an additional unpinned-block canary
with the same retained analyzer binary before the whole-candidate scan.
Review full-module API changes against v0.6.20; an apidiff exit of zero does not
mean compatibility. Test the exact consumer snapshot against the final candidate
in both default and `gputrace_private_bindings` contexts. Retain fixture and
dependency identities. Synthetic adapter/trace fixtures do not establish live
GPU capture, replay, future private-image behavior or missing physical runtimes.

Whole-candidate qualification is still pending. Follow appledocs'
`docs/macos26-release.md` for exact profile capture, generation, test and API
commands and evidence requirements. Preserve historical `RELEASE.md` and all
existing tags. Local preparation does not publish or push.

## Kernel checks

Run `scripts/kernel-gate.sh` from the clean candidate on Apple silicon with
Xcode and Rosetta installed. It builds the main module, compiles test-only
packages separately, and runs native kernel tests, race checks, UUID fuzzing
and x86-64 tests under Rosetta. The `kernelsdk` test tag adds checks against
the selected macOS SDK. These checks complement the generated arm64 layout
tests. They cover C member widths and offsets, excluding bit fields, and
check packing separately for the Mach out-of-line descriptor. The Go pointer
in that descriptor requires stricter alignment than its C counterpart.

The generated bindings use the LP64 user-space NFS and Mach-O layouts.
Packed User64_msqid_ds members are byte arrays in native byte order.
On amd64 use Try functions to handle unsupported long double calls.
A successful symbol lookup alone does not establish ABI compatibility.

For SDK 26B118 the generator proved 617 records. The SDK test covers 20
additional records plus four that overlap the generated tests. Its Mach
out-of-line descriptor check verifies the wire size and field offsets
with the alignment exception above. The remaining 18 entries in the
unproved list are outside the C record checks. One is the Go-only
unavailableSymbolError. The following 17 represent C++ classes. Their Go
declarations do not describe object storage and must not be used for
by-value copies or allocations.

- AVCCommandHandlerInfo, AVCSubunitInfo, IOATACommand, IOATAReg8,
  IOATAReg16, IOATAReg32
- IOFWAsyncPHYCommand, IOFWIsochChannel, IOFireWireAVCAsynchronousCommand,
  IOFireWireBus, IOFireWireMultiIsochReceivePacket, IOFireWireSBP2ORB
- IOFramebuffer, IOHIDEventService, IONotifier, OSIterator, OSMetaClassBase

The generator separately excludes 19 opaque SDK types.

## Callback lifecycle changes

The following generated Sync methods waited for work that the caller
must start or for a repeating callback with no way to remove it. Use the
corresponding methods without the Sync suffix.

- For BlockOperationWithBlockSync and AddExecutionBlockSync, keep the
  operation and enqueue it or call Start. For InitWithBlockSync, start
  the returned thread.
- For TimerWithTimeIntervalRepeatsBlockSync and
  InitWithFireDateIntervalRepeatsBlockSync, add the timer to a run loop
  or call Fire. ScheduledTimerWithTimeIntervalRepeatsBlockSync already
  schedules a timer. Keep it and call Invalidate when finished.
- For LiveUpdaterWithQueueHandlerSync and
  LiveUpdaterWithConfigurationQueueHandlerSync, retain the updater,
  call Resume, and call Invalidate when finished.
- For AddGlobalMonitorForEventsMatchingMaskHandlerSync, keep the monitor
  token and pass it to RemoveMonitor.

Keep foundation/notification_wait.go, networkextension/tunnel_message.go
and internal/objcresult with regenerated bindings. These waits transfer
one retained result to the caller, who must release it. A provider reply
without data now returns an error. Test with the published dependency
using `GOWORK=off go test -short -race ./internal/objcresult ./foundation ./network ./networkextension ./corelocation ./appkit`.
