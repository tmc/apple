//go:build amd64 && (darwin || freebsd || linux || netbsd)

#include "textflag.h"
#include "go_asm.h"
#include "funcdata.h"

#define SIMD_STACK_SIZE 32
#define SIMD_PTR_ADDRESS 16

GLOBL ·simdCallABI0(SB), NOPTR|RODATA, $8
DATA ·simdCallABI0(SB)/8, $appleffi_simdCall(SB)
TEXT appleffi_simdCall(SB), NOSPLIT, $SIMD_STACK_SIZE
	MOVQ  DI, SIMD_PTR_ADDRESS(SP)
	MOVQ  DI, R11

	MOVOU simdCallArgs_v0(R11), X0

	MOVQ (simdCallArgs_args+0)(R11), DI
	MOVQ (simdCallArgs_args+8)(R11), SI
	MOVQ (simdCallArgs_args+16)(R11), DX
	MOVQ (simdCallArgs_args+24)(R11), CX
	MOVQ (simdCallArgs_args+32)(R11), R8
	MOVQ (simdCallArgs_args+40)(R11), R9

	XORL AX, AX
	MOVQ simdCallArgs_fn(R11), R10
	CALL R10

	MOVQ  SIMD_PTR_ADDRESS(SP), DI
	MOVQ  AX, simdCallArgs_r1(DI)
	MOVOU X0, simdCallArgs_retV0(DI)

	XORL AX, AX
	RET
