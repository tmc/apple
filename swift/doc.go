// Package swift documents Go bindings for Apple Swift frameworks on
// macOS arm64. Import a framework subpackage to use the bindings.
//
// The supported workflow exchanges bytes with Foundation Data and seals
// and opens AES-GCM messages with CryptoKit. Close each owned Swift value
// when done. See the module README for the exact operations and tested
// platform. Other operations are experimental.
//
// The module requires Go 1.27 and works with CGO_ENABLED=0. See internal/gen
// for generation and verification commands.
package swift

//go:generate bash internal/gen/generate.sh
