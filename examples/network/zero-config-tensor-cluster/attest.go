//go:build darwin

package main

import (
	"bytes"
	"context"
	"crypto/ecdh"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"time"

	"github.com/tmc/apple/x/enclave"
	"github.com/tmc/apple/x/nwquic"
)

// attestHello is exchanged on the QUIC control stream before tensor shards move.
type attestHello struct {
	Cluster        string `json:"cluster"`
	NodeID         string `json:"node_id"`
	Rank           int    `json:"rank"`
	NonceHex       string `json:"nonce_hex"`
	PubKeyHex      string `json:"pub_key_hex"`
	HardwareBacked bool   `json:"hardware_backed"`
}

// attestProof carries an x/enclave P-256 ECDSA-SHA256 signature over the mutual
// challenge transcript.
type attestProof struct {
	SigHex string `json:"sig_hex"`
}

// attestationResult summarizes a completed mutual x/enclave P-256 handshake.
type attestationResult struct {
	LocalHardwareBacked bool
	PeerHardwareBacked  bool
	PeerNodeID          string
	PeerPubFingerprint  string
	Elapsed             time.Duration
}

func attestDigest(cluster, signerID, verifierID string, signerNonce, verifierNonce []byte) [sha256.Size]byte {
	h := sha256.New()
	h.Write([]byte("zctc-attest-v1\x00"))
	h.Write([]byte(cluster))
	h.Write([]byte{0})
	h.Write([]byte(signerID))
	h.Write([]byte{0})
	h.Write([]byte(verifierID))
	h.Write([]byte{0})
	h.Write(signerNonce)
	h.Write(verifierNonce)
	var out [sha256.Size]byte
	h.Sum(out[:0])
	return out
}

// verifyPeerP256Signature validates an uncompressed 65-byte ANSI X9.63 P-256
// public key and verifies an X9.62 DER ECDSA-SHA256 signature over digest.
func verifyPeerP256Signature(pubBytes, digest, sig []byte) error {
	if len(pubBytes) != 65 || pubBytes[0] != 0x04 {
		return fmt.Errorf("attest: invalid P-256 public key length %d", len(pubBytes))
	}
	if len(digest) != sha256.Size {
		return fmt.Errorf("attest: invalid digest length %d", len(digest))
	}
	if len(sig) == 0 {
		return errors.New("attest: empty signature")
	}
	// Validate that the point lies on P-256.
	if _, err := ecdh.P256().NewPublicKey(pubBytes); err != nil {
		return fmt.Errorf("attest: invalid P-256 curve point: %w", err)
	}
	ecPub := &ecdsa.PublicKey{
		Curve: elliptic.P256(),
		X:     new(big.Int).SetBytes(pubBytes[1:33]),
		Y:     new(big.Int).SetBytes(pubBytes[33:65]),
	}
	if !ecdsa.VerifyASN1(ecPub, digest, sig) {
		return errors.New("attest: ECDSA P-256 signature verification failed")
	}
	return nil
}

func pubFingerprint(pub []byte) string {
	sum := sha256.Sum256(pub)
	return hex.EncodeToString(sum[:8])
}

func writeFrame(w io.Writer, v any) error {
	payload, err := json.Marshal(v)
	if err != nil {
		return err
	}
	var hdr [4]byte
	binary.BigEndian.PutUint32(hdr[:], uint32(len(payload)))
	if _, err := w.Write(hdr[:]); err != nil {
		return err
	}
	_, err = w.Write(payload)
	return err
}

func readFrame(r io.Reader, dst any) error {
	var hdr [4]byte
	if _, err := io.ReadFull(r, hdr[:]); err != nil {
		return err
	}
	n := binary.BigEndian.Uint32(hdr[:])
	if n == 0 || n > 64<<10 {
		return fmt.Errorf("attest: invalid frame length %d", n)
	}
	buf := make([]byte, n)
	if _, err := io.ReadFull(r, buf); err != nil {
		return err
	}
	return json.Unmarshal(buf, dst)
}

// performMutualAttestation runs a mutual challenge-response P-256 attestation
// over a dedicated bidirectional QUIC control stream. If expectedPeerPubHex is
// non-empty (from the Bonjour TXT record), the peer's public key must match it.
func performMutualAttestation(
	ctx context.Context,
	conn *nwquic.Conn,
	isInitiator bool,
	cluster string,
	localID string,
	localRank int,
	key *enclave.Key,
	expectedPeerPubHex string,
) (attestationResult, error) {
	start := time.Now()

	var stream *nwquic.Stream
	var err error
	if isInitiator {
		stream, err = conn.OpenStream(ctx)
	} else {
		stream, err = conn.AcceptStream(ctx)
	}
	if err != nil {
		return attestationResult{}, fmt.Errorf("attest stream: %w", err)
	}
	defer stream.Close()

	myNonce := make([]byte, 32)
	if _, err := rand.Read(myNonce); err != nil {
		return attestationResult{}, fmt.Errorf("attest nonce: %w", err)
	}
	myPub := key.PublicKeyBytes()
	myHello := attestHello{
		Cluster:        cluster,
		NodeID:         localID,
		Rank:           localRank,
		NonceHex:       hex.EncodeToString(myNonce),
		PubKeyHex:      hex.EncodeToString(myPub),
		HardwareBacked: key.IsHardwareBacked(),
	}

	var peerHello attestHello
	if isInitiator {
		if err := writeFrame(stream, myHello); err != nil {
			return attestationResult{}, fmt.Errorf("attest write hello: %w", err)
		}
		if err := readFrame(stream, &peerHello); err != nil {
			return attestationResult{}, fmt.Errorf("attest read hello: %w", err)
		}
	} else {
		if err := readFrame(stream, &peerHello); err != nil {
			return attestationResult{}, fmt.Errorf("attest read hello: %w", err)
		}
		if err := writeFrame(stream, myHello); err != nil {
			return attestationResult{}, fmt.Errorf("attest write hello: %w", err)
		}
	}

	if peerHello.Cluster != cluster {
		return attestationResult{}, fmt.Errorf("attest: cluster mismatch got %q want %q", peerHello.Cluster, cluster)
	}
	if expectedPeerPubHex != "" && peerHello.PubKeyHex != expectedPeerPubHex {
		return attestationResult{}, fmt.Errorf("attest: peer public key does not match Bonjour TXT record")
	}

	peerNonce, err := hex.DecodeString(peerHello.NonceHex)
	if err != nil || len(peerNonce) != 32 {
		return attestationResult{}, fmt.Errorf("attest: invalid peer nonce")
	}
	peerPub, err := hex.DecodeString(peerHello.PubKeyHex)
	if err != nil || len(peerPub) != 65 {
		return attestationResult{}, fmt.Errorf("attest: invalid peer public key")
	}

	myDigest := attestDigest(cluster, localID, peerHello.NodeID, myNonce, peerNonce)
	mySig, err := key.Sign(myDigest[:])
	if err != nil {
		return attestationResult{}, fmt.Errorf("attest: enclave sign: %w", err)
	}
	if err := key.Verify(myDigest[:], mySig); err != nil {
		return attestationResult{}, fmt.Errorf("attest: enclave self-verify: %w", err)
	}

	myProof := attestProof{SigHex: hex.EncodeToString(mySig)}
	var peerProof attestProof
	if isInitiator {
		if err := writeFrame(stream, myProof); err != nil {
			return attestationResult{}, fmt.Errorf("attest write proof: %w", err)
		}
		if err := readFrame(stream, &peerProof); err != nil {
			return attestationResult{}, fmt.Errorf("attest read proof: %w", err)
		}
	} else {
		if err := readFrame(stream, &peerProof); err != nil {
			return attestationResult{}, fmt.Errorf("attest read proof: %w", err)
		}
		if err := writeFrame(stream, myProof); err != nil {
			return attestationResult{}, fmt.Errorf("attest write proof: %w", err)
		}
	}

	peerSig, err := hex.DecodeString(peerProof.SigHex)
	if err != nil {
		return attestationResult{}, fmt.Errorf("attest: decode peer signature: %w", err)
	}
	peerDigest := attestDigest(cluster, peerHello.NodeID, localID, peerNonce, myNonce)
	if err := verifyPeerP256Signature(peerPub, peerDigest[:], peerSig); err != nil {
		return attestationResult{}, err
	}

	_ = stream.CloseWrite()
	return attestationResult{
		LocalHardwareBacked: key.IsHardwareBacked(),
		PeerHardwareBacked:  peerHello.HardwareBacked,
		PeerNodeID:          peerHello.NodeID,
		PeerPubFingerprint:  pubFingerprint(peerPub),
		Elapsed:             time.Since(start),
	}, nil
}

// exchangeControlDatagram performs an RFC 9221 QUIC control datagram round-trip
// (client sends msg and waits for "ack:"+msg; server receives msg and replies
// "ack:"+msg). Because RFC 9221 datagrams are unreliable, the initiator retries
// briefly if a packet is lost.
func exchangeControlDatagram(ctx context.Context, conn *nwquic.Conn, isInitiator bool, msg []byte) ([]byte, time.Duration, error) {
	if !isInitiator {
		start := time.Now()
		got, err := conn.ReceiveDatagram(ctx)
		if err != nil {
			return nil, 0, fmt.Errorf("receive control datagram: %w", err)
		}
		reply := append([]byte("ack:"), got...)
		if err := conn.SendDatagram(ctx, reply); err != nil {
			return nil, 0, fmt.Errorf("send control datagram ack: %w", err)
		}
		return got, time.Since(start), nil
	}

	want := append([]byte("ack:"), msg...)
	start := time.Now()
	for attempt := 0; attempt < 5; attempt++ {
		if err := conn.SendDatagram(ctx, msg); err != nil {
			return nil, 0, fmt.Errorf("send control datagram: %w", err)
		}
		waitCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
		got, err := conn.ReceiveDatagram(waitCtx)
		cancel()
		if err == nil {
			if !bytes.Equal(got, want) {
				return nil, 0, fmt.Errorf("control datagram reply = %q, want %q", got, want)
			}
			return got, time.Since(start), nil
		}
		if ctx.Err() != nil {
			return nil, 0, ctx.Err()
		}
	}
	return nil, 0, errors.New("control datagram timed out after retries")
}
