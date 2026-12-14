# Swift bindings for Go

Use `github.com/tmc/apple/swift/foundation` to exchange bytes with Swift
and `github.com/tmc/apple/swift/cryptokit` to seal and open AES-GCM messages.
Both packages run on Apple silicon with `CGO_ENABLED=0`. Start with the
[Data examples](foundation/example_darwin_arm64_test.go) or the
[AES-GCM examples](cryptokit/example_darwin_arm64_test.go). If you use
the beta, see [Migrating to v0.8.0](MIGRATION.md).

The nested `github.com/tmc/apple/swift` module requires Go 1.27,
`github.com/tmc/apple` v0.7.0 and SwiftGo v0.2.2. The two packages
below set a macOS 14.0 minimum. The Phase 1 checks ran on macOS 27.2.1
arm64. Older macOS versions still need runtime qualification.

## Supported operations

The v0.8.0 candidate supports the following workflow on the tested
platform. Use the package functions with their default libraries.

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
| Both | `Close` on `*Data`, `*SymmetricKey`, `*AESGCMNonce` and `*AESGCMSealedBox` | Releases an owned value. Repeated calls, nil and zero values are safe. |
| All 15 packages | **Experimental** for every operation outside this table | Includes other Foundation and CryptoKit calls, DER, Secure Enclave, Metal, Network and FoundationModels. |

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

## Verification

From this directory on Darwin arm64, run the tests with the workspace
disabled. The complete suite also exercises experimental frameworks and
can require local services and hardware.

```sh
export GOWORK=off
CGO_ENABLED=0 go test -mod=readonly -count=1 ./foundation ./cryptokit
CGO_ENABLED=0 go test -mod=readonly -count=1 ./...
CGO_ENABLED=1 go test -mod=readonly -race -count=1 ./...
```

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
