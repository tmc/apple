//go:build darwin

// Command enclave-model-seal demonstrates hardware-backed P-256 node identity
// attestation and hybrid ECIES + AES-256-GCM sealing of 16 MiB model weight
// or KV-cache chunks using [github.com/tmc/apple/x/enclave].
//
// Usage:
//
//	go run ./examples/security/enclave-model-seal
package main

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/tmc/apple/x/enclave"
)

type config struct {
	chunkBytes      int
	sealIters       int
	signIters       int
	requireHardware bool
	modelID         string
	tenantID        string
}

type report struct {
	Probe            enclave.ProbeResult
	HardwareBacked   bool
	PubKeyHex        string
	AttestDigestHex  string
	AttestSigLen     int
	ChunkBytes       int
	SealedBytes      int
	EnvelopeOverhead int
	TamperCTRejected bool
	TamperAADReject  bool
	SealGiBPerSec    float64
	OpenGiBPerSec    float64
	SignLatencyUs    float64
	VerifyLatencyUs  float64
}

func main() {
	var cfg config
	flag.IntVar(&cfg.chunkBytes, "size", 16<<20, "synthetic weight/KV chunk size in bytes")
	flag.IntVar(&cfg.sealIters, "iters", 5, "number of seal/open benchmark iterations")
	flag.IntVar(&cfg.signIters, "sign-iters", 200, "number of sign/verify benchmark iterations")
	flag.BoolVar(&cfg.requireHardware, "require-hardware", false, "fail closed if Secure Enclave is unavailable")
	flag.StringVar(&cfg.modelID, "model", "llama-3.3-70b-q4", "model identifier bound into AAD")
	flag.StringVar(&cfg.tenantID, "tenant", "acme-prod", "tenant identifier bound into AAD")
	flag.Parse()

	rep, err := runDemo(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "enclave-model-seal: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("=== Secure Enclave Probe ===")
	if rep.Probe.Available {
		fmt.Println("  Secure Enclave: available")
	} else {
		fmt.Printf("  Secure Enclave: unavailable (OSStatus %d)\n", rep.Probe.OSStatus)
		fmt.Printf("  Reason:         %s\n", rep.Probe.Reason)
	}

	fmt.Println("\n=== Key Generation ===")
	backing := "ephemeral software SecKey (P-256 fallback)"
	if rep.HardwareBacked {
		backing = "Secure Enclave hardware token (P-256)"
	}
	fmt.Printf("  Backing:        %s\n", backing)
	fmt.Printf("  Public key:     %s... (%d bytes X9.63)\n", rep.PubKeyHex[:32], len(rep.PubKeyHex)/2)

	fmt.Println("\n=== Node-Identity Attestation ===")
	fmt.Printf("  Digest (SHA256): %s\n", rep.AttestDigestHex)
	fmt.Printf("  ECDSA sig len:   %d bytes (verified OK)\n", rep.AttestSigLen)

	fmt.Println("\n=== Hybrid Model/KV Chunk Sealing (ECIES + AES-256-GCM) ===")
	fmt.Printf("  AAD:             model=%s;tenant=%s;chunk=0\n", cfg.modelID, cfg.tenantID)
	fmt.Printf("  Plaintext:       %.2f MiB (%d bytes)\n", float64(rep.ChunkBytes)/(1<<20), rep.ChunkBytes)
	fmt.Printf("  Sealed envelope: %d bytes (+%d bytes overhead)\n", rep.SealedBytes, rep.EnvelopeOverhead)
	fmt.Printf("  Round-trip:      OK (byte-identical)\n")
	fmt.Printf("  Tamper check:    mutated ciphertext rejected=%t, mutated AAD rejected=%t\n", rep.TamperCTRejected, rep.TamperAADReject)

	fmt.Println("\n=== Benchmarks ===")
	fmt.Printf("  Seal throughput (%d x %.1f MiB): %.2f GiB/s\n", cfg.sealIters, float64(rep.ChunkBytes)/(1<<20), rep.SealGiBPerSec)
	fmt.Printf("  Open throughput (%d x %.1f MiB): %.2f GiB/s\n", cfg.sealIters, float64(rep.ChunkBytes)/(1<<20), rep.OpenGiBPerSec)
	fmt.Printf("  Sign latency    (%d iters):       %.1f us/op\n", cfg.signIters, rep.SignLatencyUs)
	fmt.Printf("  Verify latency  (%d iters):       %.1f us/op\n", cfg.signIters, rep.VerifyLatencyUs)
}

func runDemo(cfg config) (report, error) {
	if cfg.chunkBytes <= 0 {
		return report{}, fmt.Errorf("size must be positive")
	}
	if cfg.sealIters <= 0 {
		cfg.sealIters = 1
	}
	if cfg.signIters <= 0 {
		cfg.signIters = 1
	}

	var rep report
	rep.Probe = enclave.Probe()

	key, err := enclave.Generate(enclave.Options{
		RequireHardware: cfg.requireHardware,
		ApplicationTag:  []byte("com.tmc.apple.enclave-model-seal"),
	})
	if err != nil {
		return rep, fmt.Errorf("generate key: %w", err)
	}
	defer key.Close()

	pub := key.PublicKeyBytes()
	rep.HardwareBacked = key.IsHardwareBacked()
	rep.PubKeyHex = hex.EncodeToString(pub)

	// 1. Node-identity attestation digest.
	hostname, _ := os.Hostname()
	attestPayload := fmt.Sprintf("node=%s;model=%s;tenant=%s;pub=%s", hostname, cfg.modelID, cfg.tenantID, rep.PubKeyHex)
	digest := sha256.Sum256([]byte(attestPayload))
	rep.AttestDigestHex = hex.EncodeToString(digest[:])

	sig, err := key.Sign(digest[:])
	if err != nil {
		return rep, fmt.Errorf("sign attestation: %w", err)
	}
	if err := key.Verify(digest[:], sig); err != nil {
		return rep, fmt.Errorf("verify attestation: %w", err)
	}
	rep.AttestSigLen = len(sig)

	// 2. Seal and unseal synthetic model weight / KV-cache chunk.
	aad := fmt.Appendf(nil, "model=%s;tenant=%s;chunk=0", cfg.modelID, cfg.tenantID)
	chunk := make([]byte, cfg.chunkBytes)
	if _, err := rand.Read(chunk); err != nil {
		return rep, fmt.Errorf("generate synthetic chunk: %w", err)
	}

	sealed, err := enclave.SealPayload(pub, chunk, aad)
	if err != nil {
		return rep, fmt.Errorf("seal chunk: %w", err)
	}
	opened, err := enclave.OpenPayload(key, sealed, aad)
	if err != nil {
		return rep, fmt.Errorf("open chunk: %w", err)
	}
	if !bytes.Equal(opened, chunk) {
		return rep, fmt.Errorf("opened payload does not match original chunk")
	}

	rep.ChunkBytes = len(chunk)
	rep.SealedBytes = len(sealed)
	rep.EnvelopeOverhead = len(sealed) - len(chunk)

	// 3. Tamper rejection checks: mutated ciphertext and mutated AAD must fail closed.
	mutatedCT := append([]byte(nil), sealed...)
	mutatedCT[len(mutatedCT)-1] ^= 0x01
	if _, err := enclave.OpenPayload(key, mutatedCT, aad); !errors.Is(err, enclave.ErrAuthFailed) {
		return rep, fmt.Errorf("mutated ciphertext was not rejected with ErrAuthFailed: %v", err)
	}
	rep.TamperCTRejected = true

	mutatedAAD := fmt.Appendf(nil, "model=%s;tenant=%s-evil;chunk=0", cfg.modelID, cfg.tenantID)
	if _, err := enclave.OpenPayload(key, sealed, mutatedAAD); !errors.Is(err, enclave.ErrAuthFailed) {
		return rep, fmt.Errorf("mutated AAD was not rejected with ErrAuthFailed: %v", err)
	}
	rep.TamperAADReject = true

	// 4. Throughput and latency measurements.
	const giB = float64(1 << 30)

	sealStart := time.Now()
	var lastSealed []byte
	for range cfg.sealIters {
		lastSealed, err = enclave.SealPayload(pub, chunk, aad)
		if err != nil {
			return rep, fmt.Errorf("benchmark seal: %w", err)
		}
	}
	sealDur := time.Since(sealStart)
	rep.SealGiBPerSec = (float64(cfg.chunkBytes) * float64(cfg.sealIters) / giB) / sealDur.Seconds()

	openStart := time.Now()
	for range cfg.sealIters {
		if _, err := enclave.OpenPayload(key, lastSealed, aad); err != nil {
			return rep, fmt.Errorf("benchmark open: %w", err)
		}
	}
	openDur := time.Since(openStart)
	rep.OpenGiBPerSec = (float64(cfg.chunkBytes) * float64(cfg.sealIters) / giB) / openDur.Seconds()

	signStart := time.Now()
	var lastSig []byte
	for range cfg.signIters {
		lastSig, err = key.Sign(digest[:])
		if err != nil {
			return rep, fmt.Errorf("benchmark sign: %w", err)
		}
	}
	signDur := time.Since(signStart)
	rep.SignLatencyUs = float64(signDur.Microseconds()) / float64(cfg.signIters)

	verifyStart := time.Now()
	for range cfg.signIters {
		if err := key.Verify(digest[:], lastSig); err != nil {
			return rep, fmt.Errorf("benchmark verify: %w", err)
		}
	}
	verifyDur := time.Since(verifyStart)
	rep.VerifyLatencyUs = float64(verifyDur.Microseconds()) / float64(cfg.signIters)

	return rep, nil
}
