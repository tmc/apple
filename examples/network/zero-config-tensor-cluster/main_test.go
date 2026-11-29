//go:build darwin

package main

import (
	"context"
	"crypto/sha256"
	"testing"
	"time"

	"github.com/tmc/apple/x/enclave"
)

func TestZeroConfigTensorClusterLoopback(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()

	res, err := runLoopback(ctx, clusterConfig{
		Role:            "loopback",
		ServiceType:     defaultServiceType,
		PSK:             "test-cluster-psk",
		Streams:         4,
		TensorMiB:       16,
		DiscoverTimeout: 8 * time.Second,
		Timeout:         25 * time.Second,
	})
	if err != nil {
		t.Fatalf("runLoopback: %v", err)
	}

	if len(res.Links) == 0 {
		t.Fatal("expected at least one local network link from x/meshdisc")
	}
	if res.Rendezvous.WorldSize != 2 {
		t.Fatalf("Rendezvous.WorldSize = %d, want 2", res.Rendezvous.WorldSize)
	}
	if res.DiscoveredAddr == "" {
		t.Fatal("expected non-empty Bonjour-discovered coordinator address")
	}
	if len(res.Rank1.StreamIDs) != 4 {
		t.Fatalf("distinct QUIC stream IDs = %d, want 4 (%v)", len(res.Rank1.StreamIDs), res.Rank1.StreamIDs)
	}
	if !res.BitIdentical {
		t.Fatalf("rank0 digest %x != rank1 digest %x", res.Rank0.ReducedDigest, res.Rank1.ReducedDigest)
	}
	if res.Rank1.Report.SentAppBytes < uint64(res.TensorBytes) {
		t.Fatalf("TransferReport.SentAppBytes = %d, want >= %d", res.Rank1.Report.SentAppBytes, res.TensorBytes)
	}
	if res.Rank1.Report.ReceivedAppBytes < uint64(res.TensorBytes) {
		t.Fatalf("TransferReport.ReceivedAppBytes = %d, want >= %d", res.Rank1.Report.ReceivedAppBytes, res.TensorBytes)
	}

	t.Logf("16 MiB/rank (32 MiB bidirectional) over %d streams %v: discovered %s in %v, exchange=%v (%.2f MiB/s), gpu fill=%v/%v reduce=%v/%v, syncDG=%v doneDG=%v, sha256=%x",
		res.Streams, res.Rank1.StreamIDs, res.DiscoveredAddr,
		res.DiscoveryElapsed.Round(time.Microsecond),
		res.Rank1.ExchangeTime.Round(time.Microsecond),
		(2*float64(res.TensorBytes)/(1024*1024))/res.Rank1.ExchangeTime.Seconds(),
		res.Rank0.FillElapsed.Round(time.Microsecond), res.Rank1.FillElapsed.Round(time.Microsecond),
		res.Rank0.ReduceElapsed.Round(time.Microsecond), res.Rank1.ReduceElapsed.Round(time.Microsecond),
		res.Rank1.SyncDatagramRT.Round(time.Microsecond), res.Rank1.DoneDatagramRT.Round(time.Microsecond),
		res.Rank0.ReducedDigest[:8],
	)
}

func TestEnclaveAttestationVerification(t *testing.T) {
	k0, err := enclave.Generate(enclave.Options{ApplicationTag: []byte("attest-test-0")})
	if err != nil {
		t.Fatalf("Generate k0: %v", err)
	}
	defer k0.Close()

	k1, err := enclave.Generate(enclave.Options{ApplicationTag: []byte("attest-test-1")})
	if err != nil {
		t.Fatalf("Generate k1: %v", err)
	}
	defer k1.Close()

	n0 := sha256.Sum256([]byte("nonce-0"))
	n1 := sha256.Sum256([]byte("nonce-1"))
	digest := attestDigest("test-cluster", "rank0", "rank1", n0[:], n1[:])

	sig, err := k0.Sign(digest[:])
	if err != nil {
		t.Fatalf("k0.Sign: %v", err)
	}
	if err := verifyPeerP256Signature(k0.PublicKeyBytes(), digest[:], sig); err != nil {
		t.Fatalf("verifyPeerP256Signature valid: %v", err)
	}

	// Wrong public key must fail closed.
	if err := verifyPeerP256Signature(k1.PublicKeyBytes(), digest[:], sig); err == nil {
		t.Fatal("verifyPeerP256Signature accepted wrong public key")
	}

	// Tampered signature must fail closed.
	badSig := append([]byte(nil), sig...)
	badSig[len(badSig)-1] ^= 0xff
	if err := verifyPeerP256Signature(k0.PublicKeyBytes(), digest[:], badSig); err == nil {
		t.Fatal("verifyPeerP256Signature accepted tampered signature")
	}
}
