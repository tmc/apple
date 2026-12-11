//go:build arm64 && (darwin || freebsd || linux || netbsd || windows)

#include "textflag.h"
#include "go_asm.h"
#include "funcdata.h"

#define SIMD_STACK_SIZE 32
#define SIMD_PTR_ADDRESS 16

GLOBL ·simdCallABI0(SB), NOPTR|RODATA, $8
DATA ·simdCallABI0(SB)/8, $appleffi_simdCall(SB)
TEXT appleffi_simdCall(SB), NOSPLIT|NOFRAME, $0
	SUB  $SIMD_STACK_SIZE, RSP
	STP  (R29, R30), 0(RSP)
	MOVD RSP, R29
	MOVD R0, SIMD_PTR_ADDRESS(RSP)
	MOVD R0, R9

	ADD  $simdCallArgs_v0, R9, R10
	VLD1 (R10), [V0.B16]

	MOVD (simdCallArgs_args+0)(R9), R0
	MOVD (simdCallArgs_args+8)(R9), R1
	MOVD (simdCallArgs_args+16)(R9), R2
	MOVD (simdCallArgs_args+24)(R9), R3
	MOVD (simdCallArgs_args+32)(R9), R4
	MOVD (simdCallArgs_args+40)(R9), R5
	MOVD (simdCallArgs_args+48)(R9), R6
	MOVD (simdCallArgs_args+56)(R9), R7

	MOVD simdCallArgs_fn(R9), R10
	BL   (R10)

	MOVD SIMD_PTR_ADDRESS(RSP), R9
	MOVD R0, simdCallArgs_r1(R9)
	ADD  $simdCallArgs_retV0, R9, R10
	VST1 [V0.B16], (R10)

	LDP  0(RSP), (R29, R30)
	ADD  $SIMD_STACK_SIZE, RSP
	RET
