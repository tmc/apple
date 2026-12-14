#!/usr/bin/env bash
set -euo pipefail

selected=
if [[ ${1:-} == --framework ]]; then
	if [[ -z ${2:-} ]]; then
		echo "--framework requires a Swift module name" >&2
		exit 2
	fi
	selected=$2
	shift 2
fi
case $# in
0) set -- "${SWIFTGEN:-swiftgen}" "${SWIFTGEN_DOC_CACHE:-$HOME/.appledocs/cache/developer.apple.com/tutorials/data/documentation}" ;;
1) set -- "$1" "${SWIFTGEN_DOC_CACHE:-$HOME/.appledocs/cache/developer.apple.com/tutorials/data/documentation}" ;;
2) ;;
*) echo "usage: $0 [--framework SwiftModule] [swiftgen [docc-cache]]" >&2; exit 2 ;;
esac
if [[ ! -d "$2" ]]; then
	echo "expected a DocC cache directory ($2)" >&2
	exit 2
fi
case "$selected" in
MusicKit|Synchronization|TabularData|TipKit|WeatherKit|WidgetKit) ;;
*)
	if ! command_path=$(command -v -- "$1") || [[ ! -x "$command_path" ]]; then
		echo "expected an executable swiftgen ($1)" >&2
		exit 2
	fi
	swiftgen=$(cd "$(dirname "$command_path")" && pwd)/$(basename "$command_path")
	;;
esac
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

packages=()
generate() {
	local framework=$1 pkg=$2 floor=$3
	shift 3
	if [[ -n $selected && $selected != "$framework" ]]; then
		return
	fi
	packages+=("$pkg")
	local census_modules=("$framework")
	if [[ $framework == Foundation ]]; then
		census_modules+=(Observation)
	fi
	case "$framework" in
	MusicKit|Synchronization|TabularData|TipKit|WeatherKit|WidgetKit)
		"${APPLEGEN:-applegen}" swift gen --framework "$framework" --package "$pkg" \
			--macos 26.0 --min-macos "$floor" --doc-cache "$doc_cache" \
			--output "$scratch/output" --probe-cache "$probe_cache"
		jq -e '.Baseline | {
			directory: .Directory,
			generatorRevision: .GeneratorRevision,
			generationTarget: .GenerationTarget,
			minimumMacOS: .MinimumMacOS,
			interfaces: [.Interfaces[] | {
				module: .Module, target: .Target, macosFilter: .MacOSFilter,
				interfaceSHA256: .InterfaceSHA256, compiler: .Compiler
			}],
			population: .Population,
			available: .Available,
			counts: .Counts,
			matchedOperations: .MatchedOperations
		}' "$scratch/output/$pkg/swiftgate.gen.json" >"$scratch/$pkg.pin.json"
		return
		;;
	*)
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
		;;
	esac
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
generate Spatial spatial 14.0
generate AppleArchive applearchive 14.0
generate Translation translation 14.0
generate MusicKit musickit 14.0
generate Synchronization synchronization 14.0
generate TabularData tabulardata 14.0
generate TipKit tipkit 14.0
generate WeatherKit weatherkit 14.0
generate WidgetKit widgetkit 14.0

if ((${#packages[@]} == 0)); then
	echo "unknown Swift framework: $selected" >&2
	exit 2
fi
jq -s '{version: 1, packages: sort_by(.directory)}' "$scratch/"*.pin.json >"$scratch/baseline.json"

# Run the static gates against staged bindings before replacing checked-in files.
stage_gate="$scratch/output/internal/swiftgate"
mkdir -p "$stage_gate"
cp "$gate/"*_test.go "$stage_gate/"
cp "$scratch/baseline.json" "$stage_gate/"
{
	printf 'module swiftgate-check\n\n'
	awk '$1 == "go" { print }' "$root/go.mod"
} >"$scratch/output/go.mod"
# Direct SwiftGen output needs the same receipt that applegen already
# supplies. Existing receipts must match and are never rewritten.
(cd "$stage_gate" && GOWORK=off go test -count=1 -args -create-receipts)

if [[ -n $selected ]]; then
	jq --slurpfile staged "$scratch/baseline.json" '
		($staged[0].packages | map(.directory)) as $updated
		| .packages |= (map(select(.directory as $dir | $updated | index($dir) | not))
			+ $staged[0].packages | sort_by(.directory))
	' "$gate/baseline.json" >"$scratch/install-baseline.json"
else
	cp "$scratch/baseline.json" "$scratch/install-baseline.json"
fi

for pkg in "${packages[@]}"; do
	mkdir -p "$root/$pkg"
	find "$root/$pkg" -maxdepth 1 \( -name '*.gen.go' -o -name 'swiftgen.manifest.gen.json' -o -name 'swiftgate.gen.json' \) -delete
	cp "$scratch/output/$pkg/"* "$root/$pkg/"
done
cp "$scratch/install-baseline.json" "$gate/baseline.json"
