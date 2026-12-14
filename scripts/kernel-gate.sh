#!/bin/bash
# Run from a clean Darwin/arm64 checkout with Xcode and Rosetta installed.
set -euo pipefail
cd "$(dirname "$0")/.."
export GOWORK=off GOOS=darwin GOARCH=arm64
tmp=$(mktemp -d)
trap 'rm -r "$tmp"' EXIT

# go build rejects packages containing only tests. Keep them in the gate.
go list -f '{{if or .GoFiles .CgoFiles}}build{{else}}test{{end}} {{.ImportPath}}' ./... > "$tmp/packages"
build=()
tests=()
while read -r kind pkg; do
    case "$kind" in
        build) build+=("$pkg") ;;
        test) tests+=("$pkg") ;;
        *) exit 1 ;;
    esac
done < "$tmp/packages"
echo "Building ${#build[@]} packages and compiling ${#tests[@]} test-only packages"
go build "${build[@]}"
if (( ${#tests[@]} )); then
    go test -run '^$' "${tests[@]}"
fi

if ! go test -tags kernelsdk -count=1 -v ./kernel/... > "$tmp/tests" 2>&1; then
    cat "$tmp/tests"
    exit 1
fi
count=$(grep -c -- '--- PASS: TestGeneratedLayouts/' "$tmp/tests" || true)
if (( count < 617 )); then
    echo "Only $count generated kernel layouts passed" >&2
    exit 1
fi
echo "$count generated kernel layouts passed"
for test in TestLongDoubleABI TestRegistrationCoverage TestFunctionRegistration TestSDKLayouts TestKernelEnums FuzzUuidParseUnparse; do
    grep -q "^--- PASS: $test " "$tmp/tests" || { echo "Missing $test" >&2; exit 1; }
done
go test -count=1 -race ./kernel/...
go test -fuzz=FuzzUuidParseUnparse -fuzztime=2s ./kernel
GOARCH=amd64 go test -exec '/usr/bin/arch -x86_64' -tags kernelsdk -count=1 ./kernel/...
