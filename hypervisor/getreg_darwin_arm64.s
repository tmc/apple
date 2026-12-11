//go:build darwin && arm64

#include "textflag.h"

// Zero-allocation arm64 Hypervisor register-read trampoline entered on g0 via
// appleffi.Call in C ABI (AAPCS64). Using a stack slot on g0 for the uint64
// out-parameter avoids passing any Go pointer across the C boundary, so
// callers do not force heap escape of a local out variable.

GLOBL ·hvGetRegU64TrampolineABI0(SB), NOPTR|RODATA, $8
DATA ·hvGetRegU64TrampolineABI0(SB)/8, $hvGetRegU64Trampoline(SB)

// hvGetRegU64Trampoline(getFn, vcpu, reg) -> (R0=hv_return_t, R1=value)
//   R0 = getFn (hv_vcpu_get_reg or hv_vcpu_get_sys_reg)
//   R1 = vcpu  (hv_vcpu_t)
//   R2 = reg   (hv_reg_t or hv_sys_reg_t)
// Frame (32B): 0(RSP)=R29, 8(RSP)=R30, 16(RSP)=uint64 out.
TEXT hvGetRegU64Trampoline(SB), NOSPLIT|NOFRAME, $0
	STP.W (R29, R30), -32(RSP)
	MOVD  RSP, R29
	MOVD  R0, R9         // getFn
	MOVD  R1, R0         // vcpu
	MOVD  R2, R1         // reg
	ADD   $16, RSP, R2   // &out on g0 stack
	MOVD  ZR, 16(RSP)
	BL    (R9)
	MOVD  16(RSP), R1    // return value in R1 (r2)
	LDP.P 32(RSP), (R29, R30)
	RET
