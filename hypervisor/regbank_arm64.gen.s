//go:build darwin && arm64

// Code generated from Apple documentation for Hypervisor. DO NOT EDIT.

#include "textflag.h"

// Batched arm64 Hypervisor register-bank trampolines entered on g0 via
// purego.SyscallN in C ABI (AAPCS64). Each trampoline maintains a 16-byte
// aligned stack frame, preserves FP (R29), LR (R30), and callee-saved
// R19..R24, and never touches R18 (Apple platform register) or R28 (Go g).

GLOBL ·hvSaveGPRegsTrampolineABI0(SB), NOPTR|RODATA, $8
DATA ·hvSaveGPRegsTrampolineABI0(SB)/8, $hvSaveGPRegsTrampoline(SB)

GLOBL ·hvLoadGPRegsTrampolineABI0(SB), NOPTR|RODATA, $8
DATA ·hvLoadGPRegsTrampolineABI0(SB)/8, $hvLoadGPRegsTrampoline(SB)

GLOBL ·hvSaveFPRegsTrampolineABI0(SB), NOPTR|RODATA, $8
DATA ·hvSaveFPRegsTrampolineABI0(SB)/8, $hvSaveFPRegsTrampoline(SB)

GLOBL ·hvLoadFPRegsTrampolineABI0(SB), NOPTR|RODATA, $8
DATA ·hvLoadFPRegsTrampolineABI0(SB)/8, $hvLoadFPRegsTrampoline(SB)

// hvSaveGPRegsTrampoline(getRegFn, vcpu, regsPtr) -> hv_return_t
//   R0 = getRegFn (hv_vcpu_get_reg)
//   R1 = vcpu     (hv_vcpu_t)
//   R2 = regsPtr  (*[31]uint64)
// Frame (64B): 0(RSP)=R29, 8(RSP)=R30, 16..56(RSP)=R19..R24.
TEXT hvSaveGPRegsTrampoline(SB), NOSPLIT|NOFRAME, $0
	STP.W (R29, R30), -64(RSP)
	MOVD  RSP, R29
	STP   (R19, R20), 16(RSP)
	STP   (R21, R22), 32(RSP)
	STP   (R23, R24), 48(RSP)

	MOVD R0, R19 // getRegFn
	MOVD R1, R20 // vcpu
	MOVD R2, R21 // regsPtr
	MOVD $0, R22 // reg = HV_REG_X0 (0)

loop:
	MOVD  R20, R0
	MOVD  R22, R1
	MOVD  R21, R2
	BL    (R19)
	CBNZW R0, done
	ADD   $8, R21
	ADD   $1, R22
	CMP   $31, R22
	BLO   loop

done:
	LDP   48(RSP), (R23, R24)
	LDP   32(RSP), (R21, R22)
	LDP   16(RSP), (R19, R20)
	LDP.P 64(RSP), (R29, R30)
	RET

// hvLoadGPRegsTrampoline(setRegFn, vcpu, regsPtr) -> hv_return_t
//   R0 = setRegFn (hv_vcpu_set_reg)
//   R1 = vcpu     (hv_vcpu_t)
//   R2 = regsPtr  (*[31]uint64)
// Frame (64B): 0(RSP)=R29, 8(RSP)=R30, 16..56(RSP)=R19..R24.
TEXT hvLoadGPRegsTrampoline(SB), NOSPLIT|NOFRAME, $0
	STP.W (R29, R30), -64(RSP)
	MOVD  RSP, R29
	STP   (R19, R20), 16(RSP)
	STP   (R21, R22), 32(RSP)
	STP   (R23, R24), 48(RSP)

	MOVD R0, R19 // setRegFn
	MOVD R1, R20 // vcpu
	MOVD R2, R21 // regsPtr
	MOVD $0, R22 // reg = HV_REG_X0 (0)

loop:
	MOVD  R20, R0
	MOVD  R22, R1
	MOVD  (R21), R2
	BL    (R19)
	CBNZW R0, done
	ADD   $8, R21
	ADD   $1, R22
	CMP   $31, R22
	BLO   loop

done:
	LDP   48(RSP), (R23, R24)
	LDP   32(RSP), (R21, R22)
	LDP   16(RSP), (R19, R20)
	LDP.P 64(RSP), (R29, R30)
	RET

// hvSaveFPRegsTrampoline(getRegFn, getSIMDFn, vcpu, statePtr) -> hv_return_t
//   R0 = getRegFn  (hv_vcpu_get_reg)
//   R1 = getSIMDFn (hv_vcpu_get_simd_fp_reg)
//   R2 = vcpu      (hv_vcpu_t)
//   R3 = statePtr  (*FPState: Q at 0..511, FPSR at 512, FPCR at 516)
// Frame (80B): 0(RSP)=R29, 8(RSP)=R30, 16..56(RSP)=R19..R24, 64(RSP)=uint64 scratch.
TEXT hvSaveFPRegsTrampoline(SB), NOSPLIT|NOFRAME, $0
	STP.W (R29, R30), -80(RSP)
	MOVD  RSP, R29
	STP   (R19, R20), 16(RSP)
	STP   (R21, R22), 32(RSP)
	STP   (R23, R24), 48(RSP)

	MOVD R0, R19 // getRegFn
	MOVD R1, R20 // getSIMDFn
	MOVD R2, R21 // vcpu
	MOVD R3, R22 // statePtr

	// Save FPSR (HV_REG_FPSR = 33) via 8-byte stack scratch at 64(RSP).
	MOVD  R21, R0
	MOVD  $33, R1
	ADD   $64, RSP, R2
	BL    (R19)
	CBNZW R0, done
	MOVW  64(RSP), R9
	MOVW  R9, 512(R22)

	// Save FPCR (HV_REG_FPCR = 32) via 8-byte stack scratch at 64(RSP).
	MOVD  R21, R0
	MOVD  $32, R1
	ADD   $64, RSP, R2
	BL    (R19)
	CBNZW R0, done
	MOVW  64(RSP), R9
	MOVW  R9, 516(R22)

	// Save Q0..Q31 (HV_SIMD_FP_REG_Q0 = 0 .. HV_SIMD_FP_REG_Q31 = 31).
	MOVD R22, R23 // qPtr = &state.Q[0]
	MOVD $0, R24  // q = 0

loop:
	MOVD  R21, R0
	MOVD  R24, R1
	MOVD  R23, R2
	BL    (R20)
	CBNZW R0, done
	ADD   $16, R23
	ADD   $1, R24
	CMP   $32, R24
	BLO   loop

done:
	LDP   48(RSP), (R23, R24)
	LDP   32(RSP), (R21, R22)
	LDP   16(RSP), (R19, R20)
	LDP.P 80(RSP), (R29, R30)
	RET

// hvLoadFPRegsTrampoline(setRegFn, setSIMDFn, vcpu, statePtr) -> hv_return_t
//   R0 = setRegFn  (hv_vcpu_set_reg)
//   R1 = setSIMDFn (hv_vcpu_set_simd_fp_reg)
//   R2 = vcpu      (hv_vcpu_t)
//   R3 = statePtr  (*FPState: Q at 0..511, FPSR at 512, FPCR at 516)
// Frame (80B): 0(RSP)=R29, 8(RSP)=R30, 16..56(RSP)=R19..R24.
TEXT hvLoadFPRegsTrampoline(SB), NOSPLIT|NOFRAME, $0
	STP.W (R29, R30), -80(RSP)
	MOVD  RSP, R29
	STP   (R19, R20), 16(RSP)
	STP   (R21, R22), 32(RSP)
	STP   (R23, R24), 48(RSP)

	MOVD R0, R19 // setRegFn
	MOVD R1, R20 // setSIMDFn
	MOVD R2, R21 // vcpu
	MOVD R3, R22 // statePtr

	// Load FPSR (HV_REG_FPSR = 33), zero-extending uint32 to uint64.
	MOVD  R21, R0
	MOVD  $33, R1
	MOVWU 512(R22), R2
	BL    (R19)
	CBNZW R0, done

	// Load FPCR (HV_REG_FPCR = 32), zero-extending uint32 to uint64.
	MOVD  R21, R0
	MOVD  $32, R1
	MOVWU 516(R22), R2
	BL    (R19)
	CBNZW R0, done

	// Load Q0..Q31 (HV_SIMD_FP_REG_Q0 = 0 .. HV_SIMD_FP_REG_Q31 = 31) in V0.
	MOVD R22, R23 // qPtr = &state.Q[0]
	MOVD $0, R24  // q = 0

loop:
	MOVD  R21, R0
	MOVD  R24, R1
	VLD1  (R23), [V0.B16]
	BL    (R20)
	CBNZW R0, done
	ADD   $16, R23
	ADD   $1, R24
	CMP   $32, R24
	BLO   loop

done:
	LDP   48(RSP), (R23, R24)
	LDP   32(RSP), (R21, R22)
	LDP   16(RSP), (R19, R20)
	LDP.P 80(RSP), (R29, R30)
	RET

