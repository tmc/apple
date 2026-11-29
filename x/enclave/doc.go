//go:build darwin

// Package enclave wraps macOS Security.framework P-256 keys (Secure Enclave
// hardware keys with automatic fallback to ephemeral software SecKey handles)
// and provides hybrid ECIES + AES-256-GCM envelope sealing for large payloads
// such as model weights and KV-cache chunks.
//
// All Security.framework and CoreFoundation calls use purego bindings with
// zero cgo.
//
// Secure Enclave key creation requires a code-signed binary with the
// keychain-access-groups (or application-identifier) entitlement. Call [Probe]
// to inspect whether Secure Enclave keys are available in the current process.
// By default [Generate] attempts to create a Secure Enclave key and falls back
// to an ephemeral software P-256 SecKey when the entitlement is absent; set
// [Options.RequireHardware] to fail closed instead.
//
// Basic usage:
//
//	res := enclave.Probe()
//	fmt.Printf("secure enclave available=%t\n", res.Available)
//
//	key, err := enclave.Generate(enclave.Options{})
//	if err != nil {
//		log.Fatal(err)
//	}
//	defer key.Close()
//
//	aad := []byte("model=llama-70b;tenant=acme")
//	sealed, err := enclave.SealPayload(key.PublicKeyBytes(), weights, aad)
//	if err != nil {
//		log.Fatal(err)
//	}
//	plain, err := enclave.OpenPayload(key, sealed, aad)
//	if err != nil {
//		log.Fatal(err)
//	}
package enclave
