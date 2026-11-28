# Regenerate the Swift module

Use Go 1.27 on macOS arm64 with the macOS 26.5 SDK. Build the command from
the clean SwiftGen revision recorded in `../swiftgate/baseline.json`.

```sh
scratch=$(mktemp -d)
trap 'find "$scratch" -depth -delete' EXIT
GOWORK=off CGO_ENABLED=0 go -C "$swiftgen_source" build -o "$scratch/swiftgen" ./cmd/swiftgen
SWIFTGEN="$scratch/swiftgen" SWIFTGEN_DOC_CACHE="$docc_cache" GOWORK=off go generate
```

Run from the Swift module directory. Set `docc_cache` to the local Apple
DocC JSON cache, such as
`~/.appledocs/cache/developer.apple.com/tutorials/data/documentation`.
Set `SWIFTGEN_RECEIPTS` to preserve the full census, generation and ledger
reports. The compact receipts ship beside the bindings. Use the same DocC
cache snapshot to reproduce comments.

The runtime requirement is SwiftGo revision
`e14a8c77ab4bdb2d009dca5906d7282282d27c90`. The Go proxy cannot
resolve this local revision until it is published. Set `swiftgo_source` to
that checkout and `apple_source` to the Apple checkout you are qualifying.
From the Swift module, run:

```sh
cp go.mod "$scratch/fidelity.mod"
cp go.sum "$scratch/fidelity.sum"
GOWORK=off go mod edit -modfile="$scratch/fidelity.mod" \
  -replace="github.com/tmc/swiftgo=$swiftgo_source" \
  -replace="github.com/tmc/apple=$apple_source"
GOWORK=off CGO_ENABLED=0 go test -modfile="$scratch/fidelity.mod" -count=1 ./...
GOWORK=off CGO_ENABLED=1 go test -modfile="$scratch/fidelity.mod" -race -count=1 ./...
GOWORK=off GOOS=linux CGO_ENABLED=0 go vet -modfile="$scratch/fidelity.mod" ./...
```
