//go:build darwin

package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"math/big"
)

const (
	ringCapacity = 64
	ringSlotSize = 64
)

const (
	opInfer       uint32 = 1
	opVerifyAlias uint32 = 2
	opShutdown    uint32 = 3
)

const (
	statusOK  uint32 = 0
	statusErr uint32 = 1
)

const (
	flagAttested  uint32 = 1 << 0
	flagPCoreQoS  uint32 = 1 << 1
	flagWorkgroup uint32 = 1 << 2
)

// jobDesc is a fixed 64-byte job descriptor passed from broker to worker over
// an x/ossync Shared mmap ring.
type jobDesc struct {
	Op          uint32
	JobID       uint32
	Offset      uint64
	Length      uint64
	SentNS      int64
	SentinelOff uint64
	SentinelVal uint64
	WriteBack   uint32
	_           [12]byte
}

func (j jobDesc) encode(dst []byte) {
	binary.LittleEndian.PutUint32(dst[0:4], j.Op)
	binary.LittleEndian.PutUint32(dst[4:8], j.JobID)
	binary.LittleEndian.PutUint64(dst[8:16], j.Offset)
	binary.LittleEndian.PutUint64(dst[16:24], j.Length)
	binary.LittleEndian.PutUint64(dst[24:32], uint64(j.SentNS))
	binary.LittleEndian.PutUint64(dst[32:40], j.SentinelOff)
	binary.LittleEndian.PutUint64(dst[40:48], j.SentinelVal)
	binary.LittleEndian.PutUint32(dst[48:52], j.WriteBack)
	clear(dst[52:64])
}

func decodeJobDesc(src []byte) jobDesc {
	return jobDesc{
		Op:          binary.LittleEndian.Uint32(src[0:4]),
		JobID:       binary.LittleEndian.Uint32(src[4:8]),
		Offset:      binary.LittleEndian.Uint64(src[8:16]),
		Length:      binary.LittleEndian.Uint64(src[16:24]),
		SentNS:      int64(binary.LittleEndian.Uint64(src[24:32])),
		SentinelOff: binary.LittleEndian.Uint64(src[32:40]),
		SentinelVal: binary.LittleEndian.Uint64(src[40:48]),
		WriteBack:   binary.LittleEndian.Uint32(src[48:52]),
	}
}

// jobResult is a fixed 64-byte result descriptor returned from worker to broker
// over an x/ossync Shared mmap ring.
type jobResult struct {
	JobID       uint32
	WorkerID    uint32
	Status      uint32
	QoSClass    uint32
	Checksum    uint64
	SentinelVal uint64
	ComputeNS   int64
	WakeNS      int64
	AttachNS    int64
	Flags       uint32
	MaxThreads  uint32
}

func (r jobResult) encode(dst []byte) {
	binary.LittleEndian.PutUint32(dst[0:4], r.JobID)
	binary.LittleEndian.PutUint32(dst[4:8], r.WorkerID)
	binary.LittleEndian.PutUint32(dst[8:12], r.Status)
	binary.LittleEndian.PutUint32(dst[12:16], r.QoSClass)
	binary.LittleEndian.PutUint64(dst[16:24], r.Checksum)
	binary.LittleEndian.PutUint64(dst[24:32], r.SentinelVal)
	binary.LittleEndian.PutUint64(dst[32:40], uint64(r.ComputeNS))
	binary.LittleEndian.PutUint64(dst[40:48], uint64(r.WakeNS))
	binary.LittleEndian.PutUint64(dst[48:56], uint64(r.AttachNS))
	binary.LittleEndian.PutUint32(dst[56:60], r.Flags)
	binary.LittleEndian.PutUint32(dst[60:64], r.MaxThreads)
}

func decodeJobResult(src []byte) jobResult {
	return jobResult{
		JobID:       binary.LittleEndian.Uint32(src[0:4]),
		WorkerID:    binary.LittleEndian.Uint32(src[4:8]),
		Status:      binary.LittleEndian.Uint32(src[8:12]),
		QoSClass:    binary.LittleEndian.Uint32(src[12:16]),
		Checksum:    binary.LittleEndian.Uint64(src[16:24]),
		SentinelVal: binary.LittleEndian.Uint64(src[24:32]),
		ComputeNS:   int64(binary.LittleEndian.Uint64(src[32:40])),
		WakeNS:      int64(binary.LittleEndian.Uint64(src[40:48])),
		AttachNS:    int64(binary.LittleEndian.Uint64(src[48:56])),
		Flags:       binary.LittleEndian.Uint32(src[56:60]),
		MaxThreads:  binary.LittleEndian.Uint32(src[60:64]),
	}
}

// workerConfig holds startup metadata written by the broker and loaded by each
// worker subprocess. All inference job dispatch and results flow exclusively
// over the x/ossync Shared mmap rings.
type workerConfig struct {
	WorkerID     int    `json:"worker_id"`
	SurfaceID    uint32 `json:"surface_id"`
	WeightBytes  int64  `json:"weight_bytes"`
	ReqRingPath  string `json:"req_ring_path"`
	RespRingPath string `json:"resp_ring_path"`
	TenantID     string `json:"tenant_id"`
	PubKey       []byte `json:"pub_key"`
	Attestation  []byte `json:"attestation"`
	Signature    []byte `json:"signature"`
}

// verifyAttestation verifies an x/enclave ECDSA-SHA256 ASN.1 DER signature over
// attestation using the 65-byte uncompressed ANSI X9.63 P-256 public key.
func verifyAttestation(pubBytes, attestation, sig []byte) error {
	if len(pubBytes) != 65 || pubBytes[0] != 0x04 {
		return errors.New("invalid uncompressed P-256 public key")
	}
	if len(attestation) == 0 || len(sig) == 0 {
		return errors.New("empty attestation or signature")
	}
	pub := &ecdsa.PublicKey{
		Curve: elliptic.P256(),
		X:     new(big.Int).SetBytes(pubBytes[1:33]),
		Y:     new(big.Int).SetBytes(pubBytes[33:65]),
	}
	if !pub.Curve.IsOnCurve(pub.X, pub.Y) {
		return errors.New("public key point not on P-256 curve")
	}
	digest := sha256.Sum256(attestation)
	if !ecdsa.VerifyASN1(pub, digest[:], sig) {
		return errors.New("ecdsa signature verification failed")
	}
	return nil
}

// weightSliceChecksum computes a fast 64-bit FNV-1a-style checksum over an
// 8-byte-aligned stride of a shared weight tensor slice. Both broker and worker
// compute the same checksum directly over their zero-copy MTLBuffer mappings.
func weightSliceChecksum(b []byte) uint64 {
	const (
		offset64 uint64 = 14695981039346656037
		prime64  uint64 = 1099511628211
	)
	h := offset64
	n := len(b)
	i := 0
	for ; i+8 <= n; i += 8 {
		v := binary.LittleEndian.Uint64(b[i : i+8])
		h ^= v
		h *= prime64
	}
	for ; i < n; i++ {
		h ^= uint64(b[i])
		h *= prime64
	}
	return h
}

func formatAttestation(tenantID string, surfaceID uint32, weightBytes int64, weightDigest, dekHash [32]byte) []byte {
	return []byte(fmt.Sprintf(
		"tenant=%s;surface=%d;bytes=%d;weights=%x;dek=%x",
		tenantID, surfaceID, weightBytes, weightDigest[:8], dekHash[:8],
	))
}
