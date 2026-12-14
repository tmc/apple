// Package swift documents Go bindings for Apple Swift frameworks on
// macOS arm64. Import a framework subpackage to use the bindings.
//
// Supported workflows include Foundation Data, CryptoKit AES-GCM,
// on-device generation with FoundationModels, TCP loopback with Network,
// and Metal buffer fills and compute compilation. See the module README
// for the exact operations, ownership rules and tested platform. Other
// operations are experimental.
//
// The module requires Go 1.27 and works with CGO_ENABLED=0. See internal/gen
// for generation and verification commands.
package swift

//go:generate bash internal/gen/generate.sh
