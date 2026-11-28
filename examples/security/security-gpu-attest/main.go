//go:build darwin

// Command security-gpu-attest executes an inline Metal compute kernel, attests
// real Apple Silicon GPU execution via x/engineattest, signs the attestation
// receipt with a Secure Enclave P-256 key (x/enclave), verifies it with stdlib
// crypto/ecdsa, and proves that a CPU-forged impostor is rejected.
package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"math/big"
	"os"
	"time"
	"unsafe"

	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/objectivec"
	"github.com/tmc/apple/x/enclave"
	"github.com/tmc/apple/x/engineattest"
)

const kernelMSL = `
#include <metal_stdlib>
using namespace metal;

kernel void affine_mix(device const float *in [[buffer(0)]],
                       device float *out [[buffer(1)]],
                       uint gid [[thread_position_in_grid]]) {
    float v = in[gid];
    for (uint i = 0; i < 16; i++) {
        v = fma(v, 1.0001f, 0.25f);
    }
    out[gid] = v;
}
`

func release(obj objectivec.IObject) {
	if obj != nil && obj.GetID() != 0 {
		objectivec.ObjectFromID(obj.GetID()).Release()
	}
}

func main() {
	n := flag.Int("n", 1<<20, "float32 elements to process on GPU")
	requireHW := flag.Bool("require-hardware", false, "fail closed if Secure Enclave is unavailable")
	flag.Parse()

	if err := run(*n, *requireHW); err != nil {
		fmt.Fprintf(os.Stderr, "security-gpu-attest: %v\n", err)
		os.Exit(1)
	}
}

func run(n int, requireHW bool) error {
	dev := metal.MTLCreateSystemDefaultDevice()
	if dev.GetID() == 0 {
		return fmt.Errorf("no Metal device available")
	}

	lib, err := dev.NewLibraryWithSourceOptionsError(kernelMSL, nil)
	if err != nil {
		return fmt.Errorf("compile MSL: %w", err)
	}
	defer release(lib)

	fn := lib.NewFunctionWithName("affine_mix")
	pso, err := dev.NewComputePipelineStateWithFunctionError(fn)
	release(fn)
	if err != nil {
		return fmt.Errorf("pipeline: %w", err)
	}
	defer release(pso)

	rawQ := dev.NewCommandQueue()
	defer release(rawQ)
	aq := engineattest.NewQueue(rawQ)

	byteLen := uint(n * 4)
	inBuf := dev.NewBufferWithLengthOptions(byteLen, metal.MTLResourceStorageModeShared)
	outBuf := dev.NewBufferWithLengthOptions(byteLen, metal.MTLResourceStorageModeShared)
	defer func() { release(inBuf); release(outBuf) }()

	inSlice := unsafe.Slice((*float32)(inBuf.Contents()), n)
	outSlice := unsafe.Slice((*float32)(outBuf.Contents()), n)
	for i := range n {
		inSlice[i] = float32(i%1024) * 0.01
	}

	// 1. Attested GPU execution via x/engineattest.Queue.GPU.
	var gpuDur time.Duration
	err = aq.GPU(func() error {
		cb := aq.CommandBuffer()
		enc := cb.ComputeCommandEncoder()
		enc.SetComputePipelineState(pso)
		enc.SetBufferWithOffsetAtIndex(inBuf, 0, 0)
		enc.SetBufferWithOffsetAtIndex(outBuf, 0, 1)
		enc.DispatchThreadsThreadsPerThreadgroup(
			metal.MTLSize{Width: uint(n), Height: 1, Depth: 1},
			metal.MTLSize{Width: 256, Height: 1, Depth: 1},
		)
		enc.EndEncoding()
		cb.Commit()
		cb.WaitUntilCompleted()
		gpuDur = time.Duration((cb.GPUEndTime() - cb.GPUStartTime()) * float64(time.Second))
		return nil
	})
	if err != nil {
		return fmt.Errorf("GPU attestation failed: %w", err)
	}
	outHash := sha256.Sum256(unsafe.Slice((*byte)(outBuf.Contents()), int(byteLen)))

	// 2. Negative control: CPU-forged impostor computes output without GPU dispatch.
	impostorErr := aq.GPU(func() error {
		for i := range min(n, 4096) {
			v := inSlice[i]
			for range 16 {
				v = v*1.0001 + 0.25
			}
			outSlice[i] = v
		}
		return nil
	})
	if !errors.Is(impostorErr, engineattest.ErrDidNotRun) {
		return fmt.Errorf("impostor was not rejected with ErrDidNotRun: %v", impostorErr)
	}

	// 3. Sign attestation receipt with ephemeral Secure Enclave P-256 key.
	probe := enclave.Probe()
	key, err := enclave.Generate(enclave.Options{
		RequireHardware: requireHW,
		ApplicationTag:  []byte("com.tmc.apple.security-gpu-attest"),
	})
	if err != nil {
		return fmt.Errorf("generate enclave key: %w", err)
	}
	defer key.Close()

	receipt := fmt.Sprintf("device=%s;kernel=affine_mix;n=%d;gpu_us=%d;out_sha256=%x;attested=gpu;ts=%s",
		dev.Name(), n, gpuDur.Microseconds(), outHash[:8], time.Now().UTC().Format(time.RFC3339))
	digest := sha256.Sum256([]byte(receipt))

	sig, err := key.Sign(digest[:])
	if err != nil {
		return fmt.Errorf("enclave sign: %w", err)
	}

	// 4. Verify signature with Go stdlib crypto/ecdsa + tamper check.
	pubBytes := key.PublicKeyBytes()
	ecPub := &ecdsa.PublicKey{
		Curve: elliptic.P256(),
		X:     new(big.Int).SetBytes(pubBytes[1:33]),
		Y:     new(big.Int).SetBytes(pubBytes[33:65]),
	}
	if !ecdsa.VerifyASN1(ecPub, digest[:], sig) {
		return fmt.Errorf("stdlib crypto/ecdsa rejected enclave signature")
	}
	tampered := digest
	tampered[0] ^= 0xff
	tamperRejected := !ecdsa.VerifyASN1(ecPub, tampered[:], sig)

	fmt.Printf("=== GPU Execution Attestation (%s) ===\n", dev.Name())
	fmt.Printf("  GPU dispatch:    PASS (kernel=affine_mix, n=%d, gpu=%s)\n", n, gpuDur.Round(time.Microsecond))
	fmt.Printf("  Output SHA-256:  %x\n", outHash)
	fmt.Printf("  CPU impostor:    REJECTED (%v)\n\n", impostorErr)

	fmt.Printf("=== Secure Enclave Receipt Signature ===\n")
	fmt.Printf("  Probe available: %t\n", probe.Available)
	fmt.Printf("  Hardware-backed: %t (ephemeral key cleaned up on exit)\n", key.IsHardwareBacked())
	fmt.Printf("  Public key:      %s... (%dB X9.63)\n", hex.EncodeToString(pubBytes[:16]), len(pubBytes))
	fmt.Printf("  Receipt:         %s\n", receipt)
	fmt.Printf("  ECDSA ASN.1 sig: %d bytes\n", len(sig))
	fmt.Printf("  stdlib verify:   PASS (crypto/ecdsa.VerifyASN1)\n")
	fmt.Printf("  Tamper check:    REJECTED=%t\n", tamperRejected)
	return nil
}
