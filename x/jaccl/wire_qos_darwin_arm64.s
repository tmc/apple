//go:build darwin && arm64

#include "textflag.h"

// func currentThreadToken() uintptr
//
// Reads ARM64 TPIDRRO_EL0 (the Darwin/libpthread per-thread TSD base), which
// uniquely identifies the current OS thread in a single unprivileged instruction
// without a runtime.cgocall transition. Used only as a cache key for sticky-M
// QoS promotion; never passed to Apple pthread ABIs.
TEXT ·currentThreadToken(SB), NOSPLIT|NOFRAME, $0-8
	MRS	TPIDRRO_EL0, R0
	MOVD	R0, ret+0(FP)
	RET
