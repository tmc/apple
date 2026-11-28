#!/usr/bin/env bash
set -euo pipefail

if [[ $# == 0 ]]; then
	set -- "${SWIFTGEN:-}" "${SWIFTGEN_DOC_CACHE:-}"
fi
if [[ $# != 2 || ! -x "$1" || ! -d "$2" ]]; then
	echo "usage: $0 /path/to/pinned/swiftgen /path/to/docc-cache" >&2
	exit 2
fi
swiftgen=$(cd "$(dirname "$1")" && pwd)/$(basename "$1")
doc_cache=$(cd "$2" && pwd)
root=$(cd "$(dirname "$0")/../.." && pwd)
gate="$root/internal/swiftgate"
if [[ -n ${SWIFTGEN_RECEIPTS:-} ]]; then
	mkdir -p "$SWIFTGEN_RECEIPTS"
	SWIFTGEN_RECEIPTS=$(cd "$SWIFTGEN_RECEIPTS" && pwd)
fi
scratch=$(mktemp -d)
probe_cache=${SWIFTGEN_PROBE_CACHE:-"$scratch/cache"}
cleanup() {
	local status=$?
	if [[ -n ${SWIFTGEN_RECEIPTS:-} ]]; then
		find "$scratch" -maxdepth 1 -type f -name '*.json' \
			-exec cp {} "$SWIFTGEN_RECEIPTS/" \;
	fi
	find "$scratch" -depth -delete
	exit "$status"
}
trap cleanup EXIT
cd "$scratch"

generate() {
	local framework=$1 pkg=$2 floor=$3
	shift 3
	local census_modules=("$framework")
	if [[ $framework == Foundation ]]; then
		census_modules+=(Observation)
	fi
	"$swiftgen" gen -framework "$framework" -pkg "$pkg" -all-types \
		-macos 26.0 -min-macos "$floor" -doc-cache "$doc_cache" \
		-out-dir "$scratch/output" -cache "$probe_cache" \
		-report "$scratch/$pkg.generation.json" "$@"
	"$swiftgen" census -macos 26.0 -json -declarations "${census_modules[@]}" >"$scratch/$pkg.census.json"
	"$swiftgen" ledger -census "$scratch/$pkg.census.json" \
		-report "$scratch/$pkg.generation.json" >"$scratch/$pkg.ledger.json"
	jq --arg kind census -c -f "$gate/project-receipt.jq" "$scratch/$pkg.census.json" \
		>"$scratch/output/$pkg/census.gen.json"
	jq --arg kind ledger -c -f "$gate/project-receipt.jq" "$scratch/$pkg.ledger.json" \
		>"$scratch/output/$pkg/ledger.gen.json"
	jq -en --arg dir "$pkg" --arg floor "$floor" \
		--slurpfile census "$scratch/$pkg.census.json" \
		--slurpfile ledger "$scratch/$pkg.ledger.json" '
		($census[0] | if type == "array" then .[0] else . end) as $census
		| $ledger[0] as $ledger
		| if $census.declarationIdentityVersion != 1
		  or $ledger.declarationIdentityVersion != 1
		  or ($census.generatorModified // false)
		  or ($census.generatorRevision | test("^[a-f0-9]{40}$") | not)
		  then error("expected clean SwiftGen identity schema 1")
		  else {
			directory: $dir,
			generatorRevision: $census.generatorRevision,
			generationTarget: $ledger.target,
			minimumMacOS: $floor,
			interfaces: $ledger.interfaces,
			population: ($ledger.declarations | length),
			available: (($ledger.declarations | length) - ($ledger.counts.unavailable // 0)),
			counts: $ledger.counts,
			matchedOperations: $ledger.operationCounts.matched
		  } end' >"$scratch/$pkg.pin.json"
}

generate Foundation foundation 14.0 -name-map "$root/internal/gen/foundation-names.json" \
	-protocol-markers "$root/internal/gen/foundation-protocol-markers.json"
generate CryptoKit cryptokit 14.0 -external-types "$root/internal/gen/apple-external-types.json" \
	-protocol-markers "$root/internal/gen/cryptokit-protocol-markers.json"
generate FoundationModels foundationmodels 26.0 -external-types "$root/internal/gen/foundation-external-types.json" \
	-protocol Swift.Encoder -protocol Swift.Decoder
generate Observation observation 14.0 -protocol Swift.Encoder -protocol Swift.Decoder
generate Metal metal 14.0 -external-types "$root/internal/gen/metal-external-types.json"
generate Network network 14.0

jq -s '{version: 1, packages: .}' "$scratch/"*.pin.json >"$scratch/baseline.json"

for pkg in foundation cryptokit foundationmodels observation metal network; do
	mkdir -p "$root/$pkg"
	find "$root/$pkg" -maxdepth 1 \( -name '*.gen.go' -o -name 'swiftgen.manifest.gen.json' \) -delete
	cp "$scratch/output/$pkg/"* "$root/$pkg/"
done
cp "$scratch/baseline.json" "$gate/"
