# Regenerate the Swift module

Use Go 1.27 on macOS arm64. Match the generator revision, interface hash
and compiler in `../swiftgate/baseline.json` for the package being updated.
The current tree contains several SDK and generator revisions.

| Packages | Generator | SDK |
| --- | --- | --- |
| AppleArchive, CryptoKit, Foundation, FoundationModels, Observation, Spatial, Translation | SwiftGen `dc1a5df571` | 26.5 |
| Metal | SwiftGen `856629325e` | 27.2 |
| Network | SwiftGen `8b3eb075e2` | 27.2 |
| MusicKit, Synchronization, TabularData, TipKit, WeatherKit, WidgetKit | applegen with SwiftGen `7a6c7e4858` | 27.2 |

Run the commands below from the Swift module directory. Set `APPLEGEN`
to the applegen executable for the last group. The script uses `swiftgen`
and `applegen` on `PATH` by default.

```sh
scratch=$(mktemp -d)
trap 'find "$scratch" -depth -delete' EXIT
GOWORK=off CGO_ENABLED=0 go -C "$swiftgen_source" build -o "$scratch/swiftgen" ./cmd/swiftgen
SWIFTGEN="$scratch/swiftgen" GOWORK=off bash internal/gen/generate.sh --framework Metal
```

The DocC cache defaults to
`~/.appledocs/cache/developer.apple.com/tutorials/data/documentation`.
Set `SWIFTGEN_DOC_CACHE` to select a different cache. The recipe applies
the framework's checked-in type mappings and runs census, ledger, and
binding checks against staged output before installing it.

`--framework` leaves other packages intact. `go generate` updates the
entire module with the selected tools. Review changes to the baseline,
dispositions, generated sources and receipts together.

Set `SWIFTGEN_RECEIPTS` to preserve the full census, generation and ledger
reports. The compact receipts ship beside the bindings. Use the same DocC
cache snapshot to reproduce comments.

The module requires the published Apple v0.7.0 and SwiftGo v0.2.2
modules. With the module cache primed, verify the bindings offline.
The static gate checks all 15 packages using only the Go standard library.

```sh
export GOWORK=off GOPROXY=off
go mod verify
go mod tidy -diff
go test -mod=readonly -count=1 ./internal/swiftgate
for receipt in */swiftgate.gen.json; do
    "${APPLEGEN:-applegen}" swift verify --readonly "${receipt%/*}" || exit 1
done
```

Run the live framework tests on macOS arm64.

```sh
GOWORK=off CGO_ENABLED=0 go test -mod=readonly -count=1 ./...
GOWORK=off CGO_ENABLED=1 go test -mod=readonly -race -count=1 ./...
```
