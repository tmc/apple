//go:build darwin && arm64

// Code generated from Apple documentation for Hypervisor. DO NOT EDIT.

#include "textflag.h"

// hvSetSIMDFPRegTrampoline calls hv_vcpu_set_simd_fp_reg(vcpu, reg, value)
// using the arm64 AAPCS64 calling convention, where hv_simd_fp_uchar16_t
// (16-byte SIMD vector) is passed by value in Q0/V0.
//
// purego.SyscallN enters this trampoline on the g0 stack in C ABI:
//   R0 = fn     (address of hv_vcpu_set_simd_fp_reg)
//   R1 = vcpu   (hv_vcpu_t)
//   R2 = reg    (hv_simd_fp_reg_t)
//   R3 = valPtr (*[16]byte)
//
// It rearranges arguments and tail-calls fn(vcpu, reg, *valPtr):
//   R0 = vcpu
//   R1 = reg
//   V0 = *(uint8x16_t *)valPtr
// Return value (hv_return_t) comes back in R0.
GLOBL ·hvSetSIMDFPRegTrampolineABI0(SB), NOPTR|RODATA, $8
DATA ·hvSetSIMDFPRegTrampolineABI0(SB)/8, $hvSetSIMDFPRegTrampoline(SB)

TEXT hvSetSIMDFPRegTrampoline(SB), NOSPLIT|NOFRAME, $0
	MOVD R0, R9
	MOVD R1, R0
	MOVD R2, R1
	VLD1 (R3), [V0.B16]
	JMP  (R9)

