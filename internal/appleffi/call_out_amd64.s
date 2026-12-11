//go:build amd64 && (darwin || freebsd || linux || netbsd)

#include "textflag.h"
#include "go_asm.h"

// Zero-allocation amd64 out-parameter trampolines entered on g0 via
// runtime_cgocall. Frame ($32):
//   0(SP)  = 7th stack arg slot (CallOut7)
//   8(SP)  = uint64 out
//   16(SP) = PTR_ADDRESS (*syscallArgs)

GLOBL ·callOut1ABI0(SB), NOPTR|RODATA, $8
DATA ·callOut1ABI0(SB)/8, $appleffi_callOut1(SB)
TEXT appleffi_callOut1(SB), NOSPLIT, $32
	MOVQ DI, 16(SP)
	MOVQ DI, R11
	MOVQ $0, 8(SP)
	LEAQ 8(SP), AX
	MOVQ AX, DI
	XORL AX, AX
	MOVQ syscallArgs_fn(R11), R10
	CALL R10
	MOVQ 16(SP), DI
	MOVQ AX, syscallArgs_a1(DI)
	MOVQ 8(SP), R10
	MOVQ R10, syscallArgs_a2(DI)
	XORL AX, AX
	RET

GLOBL ·callOut2ABI0(SB), NOPTR|RODATA, $8
DATA ·callOut2ABI0(SB)/8, $appleffi_callOut2(SB)
TEXT appleffi_callOut2(SB), NOSPLIT, $32
	MOVQ DI, 16(SP)
	MOVQ DI, R11
	MOVQ $0, 8(SP)
	LEAQ 8(SP), AX
	MOVQ syscallArgs_a1(R11), DI
	MOVQ AX, SI
	XORL AX, AX
	MOVQ syscallArgs_fn(R11), R10
	CALL R10
	MOVQ 16(SP), DI
	MOVQ AX, syscallArgs_a1(DI)
	MOVQ 8(SP), R10
	MOVQ R10, syscallArgs_a2(DI)
	XORL AX, AX
	RET

GLOBL ·callOut3ABI0(SB), NOPTR|RODATA, $8
DATA ·callOut3ABI0(SB)/8, $appleffi_callOut3(SB)
TEXT appleffi_callOut3(SB), NOSPLIT, $32
	MOVQ DI, 16(SP)
	MOVQ DI, R11
	MOVQ $0, 8(SP)
	LEAQ 8(SP), AX
	MOVQ syscallArgs_a1(R11), DI
	MOVQ syscallArgs_a2(R11), SI
	MOVQ AX, DX
	XORL AX, AX
	MOVQ syscallArgs_fn(R11), R10
	CALL R10
	MOVQ 16(SP), DI
	MOVQ AX, syscallArgs_a1(DI)
	MOVQ 8(SP), R10
	MOVQ R10, syscallArgs_a2(DI)
	XORL AX, AX
	RET

GLOBL ·callOut4ABI0(SB), NOPTR|RODATA, $8
DATA ·callOut4ABI0(SB)/8, $appleffi_callOut4(SB)
TEXT appleffi_callOut4(SB), NOSPLIT, $32
	MOVQ DI, 16(SP)
	MOVQ DI, R11
	MOVQ $0, 8(SP)
	LEAQ 8(SP), AX
	MOVQ syscallArgs_a1(R11), DI
	MOVQ syscallArgs_a2(R11), SI
	MOVQ syscallArgs_a3(R11), DX
	MOVQ AX, CX
	XORL AX, AX
	MOVQ syscallArgs_fn(R11), R10
	CALL R10
	MOVQ 16(SP), DI
	MOVQ AX, syscallArgs_a1(DI)
	MOVQ 8(SP), R10
	MOVQ R10, syscallArgs_a2(DI)
	XORL AX, AX
	RET

GLOBL ·callOut5ABI0(SB), NOPTR|RODATA, $8
DATA ·callOut5ABI0(SB)/8, $appleffi_callOut5(SB)
TEXT appleffi_callOut5(SB), NOSPLIT, $32
	MOVQ DI, 16(SP)
	MOVQ DI, R11
	MOVQ $0, 8(SP)
	LEAQ 8(SP), AX
	MOVQ syscallArgs_a1(R11), DI
	MOVQ syscallArgs_a2(R11), SI
	MOVQ syscallArgs_a3(R11), DX
	MOVQ syscallArgs_a4(R11), CX
	MOVQ AX, R8
	XORL AX, AX
	MOVQ syscallArgs_fn(R11), R10
	CALL R10
	MOVQ 16(SP), DI
	MOVQ AX, syscallArgs_a1(DI)
	MOVQ 8(SP), R10
	MOVQ R10, syscallArgs_a2(DI)
	XORL AX, AX
	RET

GLOBL ·callOut6ABI0(SB), NOPTR|RODATA, $8
DATA ·callOut6ABI0(SB)/8, $appleffi_callOut6(SB)
TEXT appleffi_callOut6(SB), NOSPLIT, $32
	MOVQ DI, 16(SP)
	MOVQ DI, R11
	MOVQ $0, 8(SP)
	LEAQ 8(SP), AX
	MOVQ syscallArgs_a1(R11), DI
	MOVQ syscallArgs_a2(R11), SI
	MOVQ syscallArgs_a3(R11), DX
	MOVQ syscallArgs_a4(R11), CX
	MOVQ syscallArgs_a5(R11), R8
	MOVQ AX, R9
	XORL AX, AX
	MOVQ syscallArgs_fn(R11), R10
	CALL R10
	MOVQ 16(SP), DI
	MOVQ AX, syscallArgs_a1(DI)
	MOVQ 8(SP), R10
	MOVQ R10, syscallArgs_a2(DI)
	XORL AX, AX
	RET

GLOBL ·callOut7ABI0(SB), NOPTR|RODATA, $8
DATA ·callOut7ABI0(SB)/8, $appleffi_callOut7(SB)
TEXT appleffi_callOut7(SB), NOSPLIT, $32
	MOVQ DI, 16(SP)
	MOVQ DI, R11
	MOVQ $0, 8(SP)
	LEAQ 8(SP), AX
	MOVQ syscallArgs_a1(R11), DI
	MOVQ syscallArgs_a2(R11), SI
	MOVQ syscallArgs_a3(R11), DX
	MOVQ syscallArgs_a4(R11), CX
	MOVQ syscallArgs_a5(R11), R8
	MOVQ syscallArgs_a6(R11), R9
	MOVQ AX, 0(SP)
	XORL AX, AX
	MOVQ syscallArgs_fn(R11), R10
	CALL R10
	MOVQ 16(SP), DI
	MOVQ AX, syscallArgs_a1(DI)
	MOVQ 8(SP), R10
	MOVQ R10, syscallArgs_a2(DI)
	XORL AX, AX
	RET
