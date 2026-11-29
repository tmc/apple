//go:build darwin

package enclave_test

import (
	"crypto/sha256"
	"fmt"
	"log"

	"github.com/tmc/apple/x/enclave"
)

func Example() {
	key, err := enclave.Generate(enclave.Options{})
	if err != nil {
		log.Fatal(err)
	}
	defer key.Close()

	digest := sha256.Sum256([]byte("node-attestation-v1"))
	sig, err := key.Sign(digest[:])
	if err != nil {
		log.Fatal(err)
	}
	if err := key.Verify(digest[:], sig); err != nil {
		log.Fatal(err)
	}

	aad := []byte("model=demo;tenant=acme")
	sealed, err := enclave.SealPayload(key.PublicKeyBytes(), []byte("weights"), aad)
	if err != nil {
		log.Fatal(err)
	}
	plain, err := enclave.OpenPayload(key, sealed, aad)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(plain))
	// Output:
	// weights
}

func ExampleProbe() {
	res := enclave.Probe()
	fmt.Printf("probed=%t\n", res.Available || res.Reason != "")
	// Output:
	// probed=true
}
