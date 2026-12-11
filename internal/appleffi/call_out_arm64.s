//go:build arm64 && (darwin || freebsd || linux || netbsd || windows)

#include "textflag.h"
#include "go_asm.h"

// Zero-allocation arm64 out-parameter trampolines entered on g0 via
// runtime_cgocall. Frame (32 bytes, 16-byte aligned):
//   0(RSP)  = R29
//   8(RSP)  = R30
//   16(RSP) = uint64 out
//   24(RSP) = PTR_ADDRESS (*syscallArgs)

GLOBL ·callOut1ABI0(SB), NOPTR|RODATA, $8
DATA ·callOut1ABI0(SB)/8, $appleffi_callOut1(SB)
TEXT appleffi_callOut1(SB), NOSPLIT|NOFRAME, $0
	STP.W (R29, R30), -32(RSP)
	MOVD  RSP, R29
	MOVD  R0, 24(RSP)
	MOVD  ZR, 16(RSP)
	MOVD  syscallArgs_fn(R0), R9
	ADD   $16, RSP, R0
	BL    (R9)
	MOVD  24(RSP), R2
	MOVD  R0, syscallArgs_a1(R2)
	MOVD  16(RSP), R3
	MOVD  R3, syscallArgs_a2(R2)
	LDP.P 32(RSP), (R29, R30)
	RET

GLOBL ·callOut2ABI0(SB), NOPTR|RODATA, $8
DATA ·callOut2ABI0(SB)/8, $appleffi_callOut2(SB)
TEXT appleffi_callOut2(SB), NOSPLIT|NOFRAME, $0
	STP.W (R29, R30), -32(RSP)
	MOVD  RSP, R29
	MOVD  R0, 24(RSP)
	MOVD  ZR, 16(RSP)
	MOVD  R0, R10
	MOVD  syscallArgs_fn(R10), R9
	MOVD  syscallArgs_a1(R10), R0
	ADD   $16, RSP, R1
	BL    (R9)
	MOVD  24(RSP), R2
	MOVD  R0, syscallArgs_a1(R2)
	MOVD  16(RSP), R3
	MOVD  R3, syscallArgs_a2(R2)
	LDP.P 32(RSP), (R29, R30)
	RET

GLOBL ·callOut3ABI0(SB), NOPTR|RODATA, $8
DATA ·callOut3ABI0(SB)/8, $appleffi_callOut3(SB)
TEXT appleffi_callOut3(SB), NOSPLIT|NOFRAME, $0
	STP.W (R29, R30), -32(RSP)
	MOVD  RSP, R29
	MOVD  R0, 24(RSP)
	MOVD  ZR, 16(RSP)
	MOVD  R0, R10
	MOVD  syscallArgs_fn(R10), R9
	MOVD  syscallArgs_a1(R10), R0
	MOVD  syscallArgs_a2(R10), R1
	ADD   $16, RSP, R2
	BL    (R9)
	MOVD  24(RSP), R2
	MOVD  R0, syscallArgs_a1(R2)
	MOVD  16(RSP), R3
	MOVD  R3, syscallArgs_a2(R2)
	LDP.P 32(RSP), (R29, R30)
	RET

GLOBL ·callOut4ABI0(SB), NOPTR|RODATA, $8
DATA ·callOut4ABI0(SB)/8, $appleffi_callOut4(SB)
TEXT appleffi_callOut4(SB), NOSPLIT|NOFRAME, $0
	STP.W (R29, R30), -32(RSP)
	MOVD  RSP, R29
	MOVD  R0, 24(RSP)
	MOVD  ZR, 16(RSP)
	MOVD  R0, R10
	MOVD  syscallArgs_fn(R10), R9
	MOVD  syscallArgs_a1(R10), R0
	MOVD  syscallArgs_a2(R10), R1
	MOVD  syscallArgs_a3(R10), R2
	ADD   $16, RSP, R3
	BL    (R9)
	MOVD  24(RSP), R2
	MOVD  R0, syscallArgs_a1(R2)
	MOVD  16(RSP), R3
	MOVD  R3, syscallArgs_a2(R2)
	LDP.P 32(RSP), (R29, R30)
	RET

GLOBL ·callOut5ABI0(SB), NOPTR|RODATA, $8
DATA ·callOut5ABI0(SB)/8, $appleffi_callOut5(SB)
TEXT appleffi_callOut5(SB), NOSPLIT|NOFRAME, $0
	STP.W (R29, R30), -32(RSP)
	MOVD  RSP, R29
	MOVD  R0, 24(RSP)
	MOVD  ZR, 16(RSP)
	MOVD  R0, R10
	MOVD  syscallArgs_fn(R10), R9
	MOVD  syscallArgs_a1(R10), R0
	MOVD  syscallArgs_a2(R10), R1
	MOVD  syscallArgs_a3(R10), R2
	MOVD  syscallArgs_a4(R10), R3
	ADD   $16, RSP, R4
	BL    (R9)
	MOVD  24(RSP), R2
	MOVD  R0, syscallArgs_a1(R2)
	MOVD  16(RSP), R3
	MOVD  R3, syscallArgs_a2(R2)
	LDP.P 32(RSP), (R29, R30)
	RET

GLOBL ·callOut6ABI0(SB), NOPTR|RODATA, $8
DATA ·callOut6ABI0(SB)/8, $appleffi_callOut6(SB)
TEXT appleffi_callOut6(SB), NOSPLIT|NOFRAME, $0
	STP.W (R29, R30), -32(RSP)
	MOVD  RSP, R29
	MOVD  R0, 24(RSP)
	MOVD  ZR, 16(RSP)
	MOVD  R0, R10
	MOVD  syscallArgs_fn(R10), R9
	MOVD  syscallArgs_a1(R10), R0
	MOVD  syscallArgs_a2(R10), R1
	MOVD  syscallArgs_a3(R10), R2
	MOVD  syscallArgs_a4(R10), R3
	MOVD  syscallArgs_a5(R10), R4
	ADD   $16, RSP, R5
	BL    (R9)
	MOVD  24(RSP), R2
	MOVD  R0, syscallArgs_a1(R2)
	MOVD  16(RSP), R3
	MOVD  R3, syscallArgs_a2(R2)
	LDP.P 32(RSP), (R29, R30)
	RET

GLOBL ·callOut7ABI0(SB), NOPTR|RODATA, $8
DATA ·callOut7ABI0(SB)/8, $appleffi_callOut7(SB)
TEXT appleffi_callOut7(SB), NOSPLIT|NOFRAME, $0
	STP.W (R29, R30), -32(RSP)
	MOVD  RSP, R29
	MOVD  R0, 24(RSP)
	MOVD  ZR, 16(RSP)
	MOVD  R0, R10
	MOVD  syscallArgs_fn(R10), R9
	MOVD  syscallArgs_a1(R10), R0
	MOVD  syscallArgs_a2(R10), R1
	MOVD  syscallArgs_a3(R10), R2
	MOVD  syscallArgs_a4(R10), R3
	MOVD  syscallArgs_a5(R10), R4
	MOVD  syscallArgs_a6(R10), R5
	ADD   $16, RSP, R6
	BL    (R9)
	MOVD  24(RSP), R2
	MOVD  R0, syscallArgs_a1(R2)
	MOVD  16(RSP), R3
	MOVD  R3, syscallArgs_a2(R2)
	LDP.P 32(RSP), (R29, R30)
	RET
