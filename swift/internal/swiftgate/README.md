# Swift binding gates

Run `GOWORK=off go test ./internal/swiftgate` from the Swift module with
the toolchain in the module's `go.mod`. The gate reads generated Go source
without loading any framework.

Each `swiftgen.manifest.gen.json` must list every `*.gen.go` file once,
using its base name. The gate checks that the files are regular generated
sources for this package. It recomputes the version 1 `swiftgate.gen.json`
receipt from the independent baseline, the generated declarations and the
SHA-256 of every listed file, the manifest, the census and the ledger.
The receipt uses applegen's compact JSON encoding. Duplicate or unexpected
keys, altered hashes and stale documentation counts fail the comparison.
Handwritten Go files are outside the receipt.

`internal/gen/generate.sh` runs the gate with `-args -create-receipts` in
its temporary output directory. That flag creates missing receipts only
after the package passes verification. Existing receipts must match. A
normal test run never writes receipts.

For each generated package, keep `census.gen.json` and `ledger.gen.json`
next to the generated Go source. Generate receipts with identity schema 1 using a clean SwiftGen
revision and the same SDK and availability filter used for generation.

```sh
swiftgen census -json -declarations -macos 26.0 "$framework" > "$census"
swiftgen ledger -census "$census" -report "$generation_report" > "$ledger"
jq --arg kind census -c -f project-receipt.jq "$census" > "$package_dir/census.gen.json"
jq --arg kind ledger -c -f project-receipt.jq "$ledger" > "$package_dir/ledger.gen.json"
```

Apply the projection from this directory. It retains every public declaration
ID and the provenance, disposition, and availability used by the tests.

Set `version` to 1 in `baseline.json`. Each entry in `packages` pins:

- `directory` and `generatorRevision`, using the full Git revision.
- `generationTarget` from the ledger and `minimumMacOS` from the generated
  package's `WithMinimumMacOS` option.
- `interfaces`, including each module, interface target, macOS filter,
  compiler identifier, and SHA-256 from the census.
- `population`, the number of public census declarations, and `available`,
  the public population less unavailable declarations. Each declaration counts
  once, even when it produces multiple Go operations.
- `counts` by ledger disposition, with zero counts omitted, and
  `matchedOperations`, the number of operations assigned to public census
  declarations.

Update the pins after reviewing coverage changes. Every public declaration
must have one disposition. Keep an explicit reason for each skipped
declaration. Resolve missing or duplicate identities and operations outside
the census before updating a baseline.

The gate checks every native operation against a call in the named Go
method or its `swiftgenCall` helper. It also checks that every generated
plan has a ledger entry. Each type's metadata must match its `SwiftType`
accessor, an alias or a use at the call site. Eight enums represented by
case tags have nominal descriptors only. `tagOnlyEnums` pins their exact
names and descriptors and the gate requires their tag methods.

Only operations and metadata introduced above the package minimum need
a runtime guard. An absent `introducedMacOS` still requires a binding.
An inline operation needs an explicit empty `bindingSymbols` list, an
`inlineWrapper` record and a matching Go method. An optional
`availability` entry supplies earlier evidence keyed by `declarationID`,
`symbol`, `introducedMacOS`, and `goName` for an operation. Provide this
only from interface availability and a matching generated binding.
