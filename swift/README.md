# Swift bindings for Go

Import a framework under `github.com/tmc/apple/swift` to call Swift from
Go with `CGO_ENABLED=0`. Start with an executable example for
[Foundation Data](foundation/example_darwin_arm64_test.go),
[CryptoKit AES-GCM](cryptokit/example_darwin_arm64_test.go),
[on-device generation](foundationmodels/README.md),
[TCP loopback](network/example_darwin_arm64_test.go) or
[Metal buffers and compilation](metal/example_darwin_arm64_test.go).
If you use the beta, see [Migrating to v0.8.0](MIGRATION.md).

This nested module requires Go 1.27, `github.com/tmc/apple` v0.7.0 and
SwiftGo v0.2.3. These workflows were tested on macOS 27.2.1 arm64 with
an M4 Max. The generated packages set a macOS 14.0 minimum except for
FoundationModels (26.0). Metal 4 compilation also needs macOS 26 or later.
Older systems still need runtime qualification.

## Supported operations

The v0.8.0 candidate supports the following operations on the tested
platform. Use the default libraries unless the example opens one explicitly.

| Package | Supported operation | Contract |
| --- | --- | --- |
| `foundation` | `NewData` | Copies a Go byte slice, including nil or empty input. |
| `foundation` | `(*Data).CopyBytes` | Returns an independent Go copy that remains valid after close. |
| `cryptokit` | `NewSymmetricKeyBytes` | Copies the key. Use 16, 24 or 32 bytes for AES-GCM. |
| `cryptokit` | `NewAESGCMNonceChecked` | Returns a random 12-byte nonce or the error from this call. |
| `cryptokit` | `NewAESGCMNonce` | Beta-compatible constructor. Check for nil before sealing. |
| `cryptokit` | `AESGCMSealBytes` | Seals bytes without additional authenticated data. Passing nil requests a fresh nonce. |
| `cryptokit` | `(*AESGCMSealedBox).CombinedChecked` | Returns owned `*foundation.Data` or an error. `ErrNoCombined` means the box lacks this representation. |
| `cryptokit` | `NewAESGCMSealedBoxCombined` with `*foundation.Data` | Parses a combined box. Call `AESGCMOpenUsing` to authenticate it. |
| `cryptokit` | `AESGCMOpenUsing` | Returns owned plaintext Data on success. A wrong key or altered message returns an error and no plaintext. |
| `foundation`, `cryptokit` | `Close` on `*Data`, `*SymmetricKey`, `*AESGCMNonce` and `*AESGCMSealedBox` | Releases an owned value. Repeated calls, nil and zero values are safe. |
| `foundationmodels` | `Available`, `NewSession`, `WithModel`, `WithInstructions` and `Session.Close` | Checks model availability. One active request per session. |
| `foundationmodels` | [`GoTool`, `WithGoTools`](foundationmodels/README.md#go-tools) and `WithTools` | Register Go callbacks or native Swift tools. Go tools receive JSON and return text or an error. Closing the session revokes callbacks. |
| `foundationmodels` | `Session.Respond` and `Session.Stream` | Returns text or an `iter.Seq2[string, error]` of native snapshots. Supports cancellation, token limits, temperature and the three [sampling presets](foundationmodels/README.md). |
| `foundationmodels` | `SchemaFor[T]`, `Session.RespondJSON[T]` and `Session.RespondSchema` | Guides generation with a native schema. Close owned schemas and `GeneratedContent` after use. |
| `network` | `NewDispatchQueue`, `NWConnection.Clone`, `Data.CopyBytes` and `NWConnection.SendBytes` | Serial callbacks, an owned connection reference, copied bytes and idempotent sends on TCP loopback. |
| `network` | Loopback `NWListener` and `NWConnection` setup, handlers, `Start`, `Batch`, `Receive`, `ReceiveMessage`, `Cancel` and `Close` | Limited to the [TCP workflow](network/loopback_darwin_arm64_test.go) on `127.0.0.1`. |
| `metal` | `FillBuffer` and `Library.MTLBlitCommandEncoderFill` | Encodes a fill in a shared buffer. `FillBuffer` checks the byte range. |
| `metal` | `Library.MTL4CompilerMakeLibrary` and the two [compute pipeline methods](metal/owned_result_darwin_arm64_test.go) listed below | Returns owned Objective-C objects. Each successful result must be released once. |
| All 15 packages | **Experimental** for every operation outside this table | Includes DER, Secure Enclave, other transports and render pipelines. |

### Data and AES-GCM

Use a fresh nonce for each message under a given key. CryptoKit's
[combined representation](https://developer.apple.com/documentation/cryptokit/aes/gcm/sealedbox/combined)
contains a 12-byte nonce, ciphertext and a 16-byte authentication tag, in
that order. A successful parse says nothing about the authenticity of the
message. Check the error from `AESGCMOpenUsing` before reading plaintext.

Close each returned Swift value when done. Inputs remain with the caller.
Do not close or mutate a value while another call is using it. A zero
wrapper holds no live Swift value. Use `errors.Is(err, swiftgo.ErrClosed)`
to detect use after close in checked calls. The convenience accessors
`Data.Bytes` and `AESGCMSealedBox.Combined` can return nil on errors.
Prefer `CopyBytes` and `CombinedChecked`.

### FoundationModels

The [five-line request and examples](foundationmodels/README.md) use the
on-device system model. Check the error from `Available` first, then its
boolean and reason. Use `WithMaxTokens`, `WithTemperature`, `WithDeterministic`,
`WithBalanced` or `WithCreative` per request. Replace the displayed text on
each `Stream` result. Breaking the loop releases the iterator. `Session.Close`
can cancel a request, including from a loop body. Let that request finish
before unloading an explicitly opened library.

Pass `WithGoTools` to `NewSession` to register a [Go implementation](foundationmodels/tool_example_darwin_arm64_test.go)
of `FoundationModels.Tool`. No Swift compiler or shim is required.
Return a fresh schema from `Parameters` and honor cancellation in `Execute`.
Use `errors.Is` to match a Go tool error in a failed response. Use
`WithTools` for tools already implemented in Swift.

### TCP loopback

Select `NWInterfaceInterfaceTypeLoopback` on both sets of TCP parameters.
Callback arguments expire when the callback returns. Clone the incoming
connection and copy non-nil [received data](https://developer.apple.com/documentation/network/nwconnection/receive%28minimumincompletelength:maximumlength:completion:%29)
inside the callback. Read until the expected byte count or completion.
One receive can deliver only part of a send. `SendBytes` reports submission.
Use it only for idempotent data. Check delivery at the peer. Clear handlers,
cancel listeners and connections, drain outstanding callbacks, then close
owned wrappers and the queue.

### Metal

Use [`FillBuffer`](metal/example_darwin_arm64_test.go) with a live encoder
and buffer. The [fill range](https://developer.apple.com/documentation/metal/mtlblitcommandencoder/fill%28buffer:range:value:%29)
is nonempty, half-open and aligned to four bytes. End encoding, commit
the command buffer and check completion before reading the result.

For the Metal 4 compiler, use `MTL4CompilerMakeLibrary` followed by
`MTL4CompilerMakeComputePipelineStateDescriptorDynamicLinkingDescriptorCompilerTaskOptions`
or its `Async` variant. The tested calls use nil dynamic linking descriptors
and task options. Keep inputs alive through each call. Cancellation is
cooperative and a successful call still returns an owned object. Use
`swiftobjc.Release(uintptr(result.GetID()))` exactly once per owned result.
The [lifetime test](metal/owned_result_darwin_arm64_test.go) runs both
pipelines after draining the pools and releasing the compiler and library.

## Verification

From this directory on Darwin arm64, run the tests with the workspace
disabled. The complete suite also exercises experimental frameworks and
can require local services and hardware.

```sh
export GOWORK=off
CGO_ENABLED=0 go test -mod=readonly -count=1 ./internal/swiftgate
CGO_ENABLED=0 go test -mod=readonly -count=1 -v ./foundation ./cryptokit ./foundationmodels ./network ./metal
CGO_ENABLED=0 go test -mod=readonly -count=1 ./...
CGO_ENABLED=1 go test -mod=readonly -race -count=1 ./...
```

Check verbose output for `NOT_RUN` and skipped tests. A capability skip
leaves that workflow unverified. The optional native tool fixture also
requires `xcrun swiftc`. Run it separately with
`GOWORK=off CGO_ENABLED=0 go test -count=1 -v ./foundationmodels/testdata/nativetool`.

The [static gate](internal/swiftgate/README.md) checks generated sources,
manifests, receipts and binding availability without loading the frameworks.
See [generation and verification](internal/gen/README.md) for the tool
versions. Run the bounded fuzz targets separately.

```sh
export GOWORK=off CGO_ENABLED=0
for target in 'foundation FuzzDataCopyBytes' 'cryptokit FuzzAESGCMCombined' \
              'internal/swiftgate FuzzManifest' 'internal/swiftgate FuzzMacOSGuard'
do
    set -- $target
    go test -mod=readonly -run '^$' -fuzz "^$2$" -fuzztime=60s \
        -fuzzminimizetime=1s -parallel=2 "./$1" || exit 1
done
```
