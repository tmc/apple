#include "textflag.h"

// func reduceUint8SumNEON(dst, src []byte)
// Computes dst[i] += src[i] over 32-byte blocks. Caller guarantees equal
// lengths that are a multiple of 32.
TEXT ·reduceUint8SumNEON(SB), NOSPLIT, $0-48
	MOVD dst_base+0(FP), R0
	MOVD dst_len+8(FP), R1
	MOVD src_base+24(FP), R2

loop:
	CMP $32, R1
	BLT done
	VLD1 (R0), [V0.B16, V1.B16]
	VLD1.P 32(R2), [V2.B16, V3.B16]
	VADD V2.B16, V0.B16, V0.B16
	VADD V3.B16, V1.B16, V1.B16
	VST1.P [V0.B16, V1.B16], 32(R0)
	SUB $32, R1
	B loop

done:
	RET

// func fuseUint8SumNEON(dst, a, b []byte)
// Computes dst[i] = a[i] + b[i] over 32-byte blocks. dst may alias a or b.
// Caller guarantees equal lengths that are a multiple of 32.
TEXT ·fuseUint8SumNEON(SB), NOSPLIT, $0-72
	MOVD dst_base+0(FP), R0
	MOVD dst_len+8(FP), R1
	MOVD a_base+24(FP), R2
	MOVD b_base+48(FP), R3

loop:
	CMP $32, R1
	BLT done
	VLD1.P 32(R2), [V0.B16, V1.B16]
	VLD1.P 32(R3), [V2.B16, V3.B16]
	VADD V2.B16, V0.B16, V0.B16
	VADD V3.B16, V1.B16, V1.B16
	VST1.P [V0.B16, V1.B16], 32(R0)
	SUB $32, R1
	B loop

done:
	RET

// func reduceFloat16SumNEON(dst, src []byte)
// Computes float16 dst[i] += src[i] over 64-byte (32-element) blocks with a
// 32-byte tail using ARMv8.2-A FP16 fadd.8h. Caller guarantees equal lengths
// that are a multiple of 32.
TEXT ·reduceFloat16SumNEON(SB), NOSPLIT, $0-48
	MOVD dst_base+0(FP), R0
	MOVD dst_len+8(FP), R1
	MOVD src_base+24(FP), R2

	SUBS $64, R1
	BLT end64
loop64:
	FLDPQ (R0), (F0, F1)
	FLDPQ 32(R0), (F2, F3)
	FLDPQ (R2), (F4, F5)
	FLDPQ 32(R2), (F6, F7)
	ADD $64, R2
	WORD $0x4e441400 // fadd.8h v0, v0, v4
	WORD $0x4e451421 // fadd.8h v1, v1, v5
	WORD $0x4e461442 // fadd.8h v2, v2, v6
	WORD $0x4e471463 // fadd.8h v3, v3, v7
	FSTPQ (F0, F1), (R0)
	FSTPQ (F2, F3), 32(R0)
	ADD $64, R0
	SUBS $64, R1
	BGE loop64
end64:
	ADDS $64, R1
	BEQ done

tail32:
	CMP $32, R1
	BLT done
	FLDPQ (R0), (F0, F1)
	FLDPQ (R2), (F2, F3)
	WORD $0x4e421400 // fadd.8h v0, v0, v2
	WORD $0x4e431421 // fadd.8h v1, v1, v3
	FSTPQ (F0, F1), (R0)

done:
	RET

// func fuseFloat16SumNEON(dst, a, b []byte)
// Computes float16 dst[i] = a[i] + b[i] over 64-byte (32-element) blocks with
// a 32-byte tail. dst may alias a or b. Caller guarantees equal lengths that
// are a multiple of 32.
TEXT ·fuseFloat16SumNEON(SB), NOSPLIT, $0-72
	MOVD dst_base+0(FP), R0
	MOVD dst_len+8(FP), R1
	MOVD a_base+24(FP), R2
	MOVD b_base+48(FP), R3

	SUBS $64, R1
	BLT end64
loop64:
	FLDPQ (R2), (F0, F1)
	FLDPQ 32(R2), (F2, F3)
	FLDPQ (R3), (F4, F5)
	FLDPQ 32(R3), (F6, F7)
	ADD $64, R2
	ADD $64, R3
	WORD $0x4e441400 // fadd.8h v0, v0, v4
	WORD $0x4e451421 // fadd.8h v1, v1, v5
	WORD $0x4e461442 // fadd.8h v2, v2, v6
	WORD $0x4e471463 // fadd.8h v3, v3, v7
	FSTPQ (F0, F1), (R0)
	FSTPQ (F2, F3), 32(R0)
	ADD $64, R0
	SUBS $64, R1
	BGE loop64
end64:
	ADDS $64, R1
	BEQ done

tail32:
	CMP $32, R1
	BLT done
	FLDPQ (R2), (F0, F1)
	FLDPQ (R3), (F2, F3)
	WORD $0x4e421400 // fadd.8h v0, v0, v2
	WORD $0x4e431421 // fadd.8h v1, v1, v3
	FSTPQ (F0, F1), (R0)

done:
	RET

// func reduceFloat16MaxNEON(dst, src []byte)
// Computes float16 dst[i] = (dst[i] > src[i]) ? dst[i] : src[i] over 64-byte
// (32-element) blocks with a 32-byte tail, matching C++ NaN and signed-zero
// right-operand selection.
TEXT ·reduceFloat16MaxNEON(SB), NOSPLIT, $0-48
	MOVD dst_base+0(FP), R0
	MOVD dst_len+8(FP), R1
	MOVD src_base+24(FP), R2

loop64:
	CMP $64, R1
	BLT tail32
	VLD1 (R0), [V0.B16, V1.B16, V2.B16, V3.B16]
	VLD1.P 64(R2), [V4.B16, V5.B16, V6.B16, V7.B16]
	WORD $0x6ec42410 // fcmgt.8h v16, v0, v4
	WORD $0x6ec52431 // fcmgt.8h v17, v1, v5
	WORD $0x6ec62452 // fcmgt.8h v18, v2, v6
	WORD $0x6ec72473 // fcmgt.8h v19, v3, v7
	WORD $0x6e641c10 // bsl.16b v16, v0, v4
	WORD $0x6e651c31 // bsl.16b v17, v1, v5
	WORD $0x6e661c52 // bsl.16b v18, v2, v6
	WORD $0x6e671c73 // bsl.16b v19, v3, v7
	VST1.P [V16.B16, V17.B16, V18.B16, V19.B16], 64(R0)
	SUB $64, R1
	B loop64

tail32:
	CMP $32, R1
	BLT done
	VLD1 (R0), [V0.B16, V1.B16]
	VLD1.P 32(R2), [V2.B16, V3.B16]
	WORD $0x6ec22404 // fcmgt.8h v4, v0, v2
	WORD $0x6ec32425 // fcmgt.8h v5, v1, v3
	WORD $0x6e621c04 // bsl.16b v4, v0, v2
	WORD $0x6e631c25 // bsl.16b v5, v1, v3
	VST1.P [V4.B16, V5.B16], 32(R0)

done:
	RET

// func fuseFloat16MaxNEON(dst, a, b []byte)
// Computes float16 dst[i] = (a[i] > b[i]) ? a[i] : b[i] over 64-byte blocks
// with a 32-byte tail.
TEXT ·fuseFloat16MaxNEON(SB), NOSPLIT, $0-72
	MOVD dst_base+0(FP), R0
	MOVD dst_len+8(FP), R1
	MOVD a_base+24(FP), R2
	MOVD b_base+48(FP), R3

loop64:
	CMP $64, R1
	BLT tail32
	VLD1.P 64(R2), [V0.B16, V1.B16, V2.B16, V3.B16]
	VLD1.P 64(R3), [V4.B16, V5.B16, V6.B16, V7.B16]
	WORD $0x6ec42410 // fcmgt.8h v16, v0, v4
	WORD $0x6ec52431 // fcmgt.8h v17, v1, v5
	WORD $0x6ec62452 // fcmgt.8h v18, v2, v6
	WORD $0x6ec72473 // fcmgt.8h v19, v3, v7
	WORD $0x6e641c10 // bsl.16b v16, v0, v4
	WORD $0x6e651c31 // bsl.16b v17, v1, v5
	WORD $0x6e661c52 // bsl.16b v18, v2, v6
	WORD $0x6e671c73 // bsl.16b v19, v3, v7
	VST1.P [V16.B16, V17.B16, V18.B16, V19.B16], 64(R0)
	SUB $64, R1
	B loop64

tail32:
	CMP $32, R1
	BLT done
	VLD1.P 32(R2), [V0.B16, V1.B16]
	VLD1.P 32(R3), [V2.B16, V3.B16]
	WORD $0x6ec22404 // fcmgt.8h v4, v0, v2
	WORD $0x6ec32425 // fcmgt.8h v5, v1, v3
	WORD $0x6e621c04 // bsl.16b v4, v0, v2
	WORD $0x6e631c25 // bsl.16b v5, v1, v3
	VST1.P [V4.B16, V5.B16], 32(R0)

done:
	RET

// func reduceFloat16MinNEON(dst, src []byte)
// Computes float16 dst[i] = (dst[i] < src[i]) ? dst[i] : src[i] over 64-byte
// (32-element) blocks with a 32-byte tail, matching C++ NaN and signed-zero
// right-operand selection.
TEXT ·reduceFloat16MinNEON(SB), NOSPLIT, $0-48
	MOVD dst_base+0(FP), R0
	MOVD dst_len+8(FP), R1
	MOVD src_base+24(FP), R2

loop64:
	CMP $64, R1
	BLT tail32
	VLD1 (R0), [V0.B16, V1.B16, V2.B16, V3.B16]
	VLD1.P 64(R2), [V4.B16, V5.B16, V6.B16, V7.B16]
	WORD $0x6ec02490 // fcmgt.8h v16, v4, v0
	WORD $0x6ec124b1 // fcmgt.8h v17, v5, v1
	WORD $0x6ec224d2 // fcmgt.8h v18, v6, v2
	WORD $0x6ec324f3 // fcmgt.8h v19, v7, v3
	WORD $0x6e641c10 // bsl.16b v16, v0, v4
	WORD $0x6e651c31 // bsl.16b v17, v1, v5
	WORD $0x6e661c52 // bsl.16b v18, v2, v6
	WORD $0x6e671c73 // bsl.16b v19, v3, v7
	VST1.P [V16.B16, V17.B16, V18.B16, V19.B16], 64(R0)
	SUB $64, R1
	B loop64

tail32:
	CMP $32, R1
	BLT done
	VLD1 (R0), [V0.B16, V1.B16]
	VLD1.P 32(R2), [V2.B16, V3.B16]
	WORD $0x6ec02444 // fcmgt.8h v4, v2, v0
	WORD $0x6ec12465 // fcmgt.8h v5, v3, v1
	WORD $0x6e621c04 // bsl.16b v4, v0, v2
	WORD $0x6e631c25 // bsl.16b v5, v1, v3
	VST1.P [V4.B16, V5.B16], 32(R0)

done:
	RET

// func fuseFloat16MinNEON(dst, a, b []byte)
// Computes float16 dst[i] = (a[i] < b[i]) ? a[i] : b[i] over 64-byte blocks
// with a 32-byte tail.
TEXT ·fuseFloat16MinNEON(SB), NOSPLIT, $0-72
	MOVD dst_base+0(FP), R0
	MOVD dst_len+8(FP), R1
	MOVD a_base+24(FP), R2
	MOVD b_base+48(FP), R3

loop64:
	CMP $64, R1
	BLT tail32
	VLD1.P 64(R2), [V0.B16, V1.B16, V2.B16, V3.B16]
	VLD1.P 64(R3), [V4.B16, V5.B16, V6.B16, V7.B16]
	WORD $0x6ec02490 // fcmgt.8h v16, v4, v0
	WORD $0x6ec124b1 // fcmgt.8h v17, v5, v1
	WORD $0x6ec224d2 // fcmgt.8h v18, v6, v2
	WORD $0x6ec324f3 // fcmgt.8h v19, v7, v3
	WORD $0x6e641c10 // bsl.16b v16, v0, v4
	WORD $0x6e651c31 // bsl.16b v17, v1, v5
	WORD $0x6e661c52 // bsl.16b v18, v2, v6
	WORD $0x6e671c73 // bsl.16b v19, v3, v7
	VST1.P [V16.B16, V17.B16, V18.B16, V19.B16], 64(R0)
	SUB $64, R1
	B loop64

tail32:
	CMP $32, R1
	BLT done
	VLD1.P 32(R2), [V0.B16, V1.B16]
	VLD1.P 32(R3), [V2.B16, V3.B16]
	WORD $0x6ec02444 // fcmgt.8h v4, v2, v0
	WORD $0x6ec12465 // fcmgt.8h v5, v3, v1
	WORD $0x6e621c04 // bsl.16b v4, v0, v2
	WORD $0x6e631c25 // bsl.16b v5, v1, v3
	VST1.P [V4.B16, V5.B16], 32(R0)

done:
	RET

// func reduceBFloat16SumNEON(dst, src []byte)
// Computes bfloat16 dst[i] += src[i] over 32-byte (16-element) interleaved
// blocks with a 16-byte tail, round-to-nearest-even, and IEEE-754 ARM64 NaN
// payload propagation. Caller guarantees equal lengths that are a multiple of 16.
TEXT ·reduceBFloat16SumNEON(SB), NOSPLIT, $0-48
	MOVD dst_base+0(FP), R0
	MOVD dst_len+8(FP), R1
	MOVD src_base+24(FP), R2

	WORD $0x4f000420 // movi.4s v0, #1
	WORD $0x4f03c7e1 // movi.4s v1, #127, msl #8 (0x00007fff)

loop64:
	CMP $64, R1
	BLT loop32
	VLD1 (R0), [V2.B16, V3.B16]
	ADD $32, R0, R4
	VLD1 (R4), [V6.B16, V7.B16]
	VLD1.P 32(R2), [V4.B16, V5.B16]
	VLD1.P 32(R2), [V24.B16, V25.B16]
	WORD $0x6e613850 // shll2.4s v16, v2, #16
	WORD $0x2e613842 // shll.4s v2, v2, #16
	WORD $0x6e613891 // shll2.4s v17, v4, #16
	WORD $0x2e613884 // shll.4s v4, v4, #16
	WORD $0x6e613872 // shll2.4s v18, v3, #16
	WORD $0x2e613863 // shll.4s v3, v3, #16
	WORD $0x6e6138b3 // shll2.4s v19, v5, #16
	WORD $0x2e6138a5 // shll.4s v5, v5, #16
	WORD $0x6e6138da // shll2.4s v26, v6, #16
	WORD $0x2e6138c6 // shll.4s v6, v6, #16
	WORD $0x6e613b1b // shll2.4s v27, v24, #16
	WORD $0x2e613b18 // shll.4s v24, v24, #16
	WORD $0x6e6138fc // shll2.4s v28, v7, #16
	WORD $0x2e6138e7 // shll.4s v7, v7, #16
	WORD $0x6e613b3d // shll2.4s v29, v25, #16
	WORD $0x2e613b39 // shll.4s v25, v25, #16
	WORD $0x4e24d442 // fadd.4s v2, v2, v4
	WORD $0x4e31d610 // fadd.4s v16, v16, v17
	WORD $0x4e25d463 // fadd.4s v3, v3, v5
	WORD $0x4e33d652 // fadd.4s v18, v18, v19
	WORD $0x4e38d4c6 // fadd.4s v6, v6, v24
	WORD $0x4e3bd75a // fadd.4s v26, v26, v27
	WORD $0x4e39d4e7 // fadd.4s v7, v7, v25
	WORD $0x4e3dd79c // fadd.4s v28, v28, v29
	WORD $0x6f300444 // ushr.4s v4, v2, #16
	WORD $0x6f300611 // ushr.4s v17, v16, #16
	WORD $0x6f300465 // ushr.4s v5, v3, #16
	WORD $0x6f300653 // ushr.4s v19, v18, #16
	WORD $0x6f3004d8 // ushr.4s v24, v6, #16
	WORD $0x6f30075b // ushr.4s v27, v26, #16
	WORD $0x6f3004f9 // ushr.4s v25, v7, #16
	WORD $0x6f30079d // ushr.4s v29, v28, #16
	WORD $0x4e201c84 // and.16b v4, v4, v0
	WORD $0x4e201e31 // and.16b v17, v17, v0
	WORD $0x4e201ca5 // and.16b v5, v5, v0
	WORD $0x4e201e73 // and.16b v19, v19, v0
	WORD $0x4e201f18 // and.16b v24, v24, v0
	WORD $0x4e201f7b // and.16b v27, v27, v0
	WORD $0x4e201f39 // and.16b v25, v25, v0
	WORD $0x4e201fbd // and.16b v29, v29, v0
	WORD $0x4ea48442 // add.4s v2, v2, v4
	WORD $0x4eb18610 // add.4s v16, v16, v17
	WORD $0x4ea58463 // add.4s v3, v3, v5
	WORD $0x4eb38652 // add.4s v18, v18, v19
	WORD $0x4eb884c6 // add.4s v6, v6, v24
	WORD $0x4ebb875a // add.4s v26, v26, v27
	WORD $0x4eb984e7 // add.4s v7, v7, v25
	WORD $0x4ebd879c // add.4s v28, v28, v29
	WORD $0x0e614042 // addhn.4h v2, v2, v1
	WORD $0x4e614202 // addhn2.8h v2, v16, v1
	WORD $0x0e614063 // addhn.4h v3, v3, v1
	WORD $0x4e614243 // addhn2.8h v3, v18, v1
	WORD $0x0e6140c6 // addhn.4h v6, v6, v1
	WORD $0x4e614346 // addhn2.8h v6, v26, v1
	WORD $0x0e6140e7 // addhn.4h v7, v7, v1
	WORD $0x4e614387 // addhn2.8h v7, v28, v1
	VST1.P [V2.B16, V3.B16], 32(R0)
	VST1.P [V6.B16, V7.B16], 32(R0)
	SUB $64, R1
	B loop64

loop32:
	CMP $32, R1
	BLT tail16
	VLD1 (R0), [V2.B16, V3.B16]
	VLD1.P 32(R2), [V4.B16, V5.B16]
	WORD $0x6e613850 // shll2.4s v16, v2, #16
	WORD $0x2e613842 // shll.4s  v2,  v2, #16
	WORD $0x6e613891 // shll2.4s v17, v4, #16
	WORD $0x2e613884 // shll.4s  v4,  v4, #16
	WORD $0x6e613872 // shll2.4s v18, v3, #16
	WORD $0x2e613863 // shll.4s  v3,  v3, #16
	WORD $0x6e6138b3 // shll2.4s v19, v5, #16
	WORD $0x2e6138a5 // shll.4s  v5,  v5, #16
	WORD $0x4e24d442 // fadd.4s v2,  v2,  v4
	WORD $0x4e31d610 // fadd.4s v16, v16, v17
	WORD $0x4e25d463 // fadd.4s v3,  v3,  v5
	WORD $0x4e33d652 // fadd.4s v18, v18, v19
	WORD $0x6f300454 // ushr.4s v20, v2,  #16
	WORD $0x6f300615 // ushr.4s v21, v16, #16
	WORD $0x6f300476 // ushr.4s v22, v3,  #16
	WORD $0x6f300657 // ushr.4s v23, v18, #16
	WORD $0x4e201e94 // and.16b v20, v20, v0
	WORD $0x4e201eb5 // and.16b v21, v21, v0
	WORD $0x4e201ed6 // and.16b v22, v22, v0
	WORD $0x4e201ef7 // and.16b v23, v23, v0
	WORD $0x4eb48442 // add.4s  v2,  v2,  v20
	WORD $0x4eb58610 // add.4s  v16, v16, v21
	WORD $0x4eb68463 // add.4s  v3,  v3,  v22
	WORD $0x4eb78652 // add.4s  v18, v18, v23
	WORD $0x0e614042 // addhn.4h  v2, v2,  v1
	WORD $0x4e614202 // addhn2.8h v2, v16, v1
	WORD $0x0e614063 // addhn.4h  v3, v3,  v1
	WORD $0x4e614243 // addhn2.8h v3, v18, v1
	VST1.P [V2.B16, V3.B16], 32(R0)
	SUB $32, R1
	B loop32

tail16:
	CMP $16, R1
	BLT done
	VLD1 (R0), [V3.B16]
	VLD1.P 16(R2), [V4.B16]
	WORD $0x6e613865 // shll2.4s v5, v3, #16
	WORD $0x2e613863 // shll.4s v3, v3, #16
	WORD $0x6e613886 // shll2.4s v6, v4, #16
	WORD $0x2e613884 // shll.4s v4, v4, #16
	WORD $0x4e24d463 // fadd.4s v3, v3, v4
	WORD $0x4e26d4a4 // fadd.4s v4, v5, v6
	WORD $0x6f300467 // ushr.4s v7, v3, #16
	WORD $0x6f300486 // ushr.4s v6, v4, #16
	WORD $0x4e201ce7 // and.16b v7, v7, v0
	WORD $0x4e201cc6 // and.16b v6, v6, v0
	WORD $0x4ea78463 // add.4s v3, v3, v7
	WORD $0x4ea68484 // add.4s v4, v4, v6
	WORD $0x0e614063 // addhn.4h v3, v3, v1
	WORD $0x4e614083 // addhn2.8h v3, v4, v1
	VST1.P [V3.B16], 16(R0)

done:
	RET

// func reduceBFloat16SumBF16(dst, src []byte)
// Computes bfloat16 dst[i] += src[i] using ARMv8.6-A FEAT_BF16 BFCVTN/BFCVTN2
// narrowing (Apple M2+). Caller guarantees equal lengths multiple of 16 and
// FEAT_BF16 support.
TEXT ·reduceBFloat16SumBF16(SB), NOSPLIT, $0-48
	MOVD dst_base+0(FP), R0
	MOVD dst_len+8(FP), R1
	MOVD src_base+24(FP), R2

	SUBS $64, R1
	BLT end64
loop64:
	FLDPQ (R0), (F2, F3)
	FLDPQ 32(R0), (F6, F7)
	FLDPQ (R2), (F4, F5)
	FLDPQ 32(R2), (F24, F25)
	ADD $64, R2
	WORD $0x6e613850 // shll2.4s v16, v2, #16
	WORD $0x2e613842 // shll.4s  v2,  v2, #16
	WORD $0x6e613891 // shll2.4s v17, v4, #16
	WORD $0x2e613884 // shll.4s  v4,  v4, #16
	WORD $0x6e613872 // shll2.4s v18, v3, #16
	WORD $0x2e613863 // shll.4s  v3,  v3, #16
	WORD $0x6e6138b3 // shll2.4s v19, v5, #16
	WORD $0x2e6138a5 // shll.4s  v5,  v5, #16
	WORD $0x6e6138da // shll2.4s v26, v6, #16
	WORD $0x2e6138c6 // shll.4s  v6,  v6, #16
	WORD $0x6e613b1b // shll2.4s v27, v24, #16
	WORD $0x2e613b18 // shll.4s  v24, v24, #16
	WORD $0x6e6138fc // shll2.4s v28, v7, #16
	WORD $0x2e6138e7 // shll.4s  v7,  v7, #16
	WORD $0x6e613b3d // shll2.4s v29, v25, #16
	WORD $0x2e613b39 // shll.4s  v25, v25, #16
	WORD $0x4e24d442 // fadd.4s  v2,  v2,  v4
	WORD $0x4e31d610 // fadd.4s  v16, v16, v17
	WORD $0x4e25d463 // fadd.4s  v3,  v3,  v5
	WORD $0x4e33d652 // fadd.4s  v18, v18, v19
	WORD $0x4e38d4c6 // fadd.4s  v6,  v6,  v24
	WORD $0x4e3bd75a // fadd.4s  v26, v26, v27
	WORD $0x4e39d4e7 // fadd.4s  v7,  v7,  v25
	WORD $0x4e3dd79c // fadd.4s  v28, v28, v29
	WORD $0x0ea16842 // bfcvtn.4h  v2, v2
	WORD $0x4ea16a02 // bfcvtn2.8h v2, v16
	WORD $0x0ea16863 // bfcvtn.4h  v3, v3
	WORD $0x4ea16a43 // bfcvtn2.8h v3, v18
	WORD $0x0ea168c6 // bfcvtn.4h  v6, v6
	WORD $0x4ea16b46 // bfcvtn2.8h v6, v26
	WORD $0x0ea168e7 // bfcvtn.4h  v7, v7
	WORD $0x4ea16b87 // bfcvtn2.8h v7, v28
	FSTPQ (F2, F3), (R0)
	FSTPQ (F6, F7), 32(R0)
	ADD $64, R0
	SUBS $64, R1
	BGE loop64
end64:
	ADDS $64, R1
	BEQ done

loop32:
	CMP $32, R1
	BLT tail16
	FLDPQ (R0), (F2, F3)
	FLDPQ (R2), (F4, F5)
	ADD $32, R2
	WORD $0x6e613850 // shll2.4s v16, v2, #16
	WORD $0x2e613842 // shll.4s  v2,  v2, #16
	WORD $0x6e613891 // shll2.4s v17, v4, #16
	WORD $0x2e613884 // shll.4s  v4,  v4, #16
	WORD $0x6e613872 // shll2.4s v18, v3, #16
	WORD $0x2e613863 // shll.4s  v3,  v3, #16
	WORD $0x6e6138b3 // shll2.4s v19, v5, #16
	WORD $0x2e6138a5 // shll.4s  v5,  v5, #16
	WORD $0x4e24d442 // fadd.4s  v2,  v2,  v4
	WORD $0x4e31d610 // fadd.4s  v16, v16, v17
	WORD $0x4e25d463 // fadd.4s  v3,  v3,  v5
	WORD $0x4e33d652 // fadd.4s  v18, v18, v19
	WORD $0x0ea16842 // bfcvtn.4h  v2, v2
	WORD $0x4ea16a02 // bfcvtn2.8h v2, v16
	WORD $0x0ea16863 // bfcvtn.4h  v3, v3
	WORD $0x4ea16a43 // bfcvtn2.8h v3, v18
	FSTPQ (F2, F3), (R0)
	ADD $32, R0
	SUB $32, R1
	CBZ R1, done

tail16:
	CMP $16, R1
	BLT done
	VLD1 (R0), [V3.B16]
	VLD1.P 16(R2), [V4.B16]
	WORD $0x6e613865 // shll2.4s v5, v3, #16
	WORD $0x2e613863 // shll.4s  v3, v3, #16
	WORD $0x6e613886 // shll2.4s v6, v4, #16
	WORD $0x2e613884 // shll.4s  v4, v4, #16
	WORD $0x4e24d463 // fadd.4s  v3, v3, v4
	WORD $0x4e26d4a4 // fadd.4s  v4, v5, v6
	WORD $0x0ea16863 // bfcvtn.4h  v3, v3
	WORD $0x4ea16883 // bfcvtn2.8h v3, v4
	VST1.P [V3.B16], 16(R0)

done:
	RET

// func fuseBFloat16SumBF16(dst, a, b []byte)
// Computes bfloat16 dst[i] = a[i] + b[i] using ARMv8.6-A FEAT_BF16 BFCVTN/BFCVTN2
// narrowing (Apple M2+). dst may alias a or b. Caller guarantees equal lengths
// multiple of 16 and FEAT_BF16 support.
TEXT ·fuseBFloat16SumBF16(SB), NOSPLIT, $0-72
	MOVD dst_base+0(FP), R0
	MOVD dst_len+8(FP), R1
	MOVD a_base+24(FP), R2
	MOVD b_base+48(FP), R3

	SUBS $64, R1
	BLT end64
loop64:
	FLDPQ (R2), (F2, F3)
	FLDPQ 32(R2), (F6, F7)
	FLDPQ (R3), (F4, F5)
	FLDPQ 32(R3), (F24, F25)
	ADD $64, R2
	ADD $64, R3
	WORD $0x6e613850 // shll2.4s v16, v2, #16
	WORD $0x2e613842 // shll.4s  v2,  v2, #16
	WORD $0x6e613891 // shll2.4s v17, v4, #16
	WORD $0x2e613884 // shll.4s  v4,  v4, #16
	WORD $0x6e613872 // shll2.4s v18, v3, #16
	WORD $0x2e613863 // shll.4s  v3,  v3, #16
	WORD $0x6e6138b3 // shll2.4s v19, v5, #16
	WORD $0x2e6138a5 // shll.4s  v5,  v5, #16
	WORD $0x6e6138da // shll2.4s v26, v6, #16
	WORD $0x2e6138c6 // shll.4s  v6,  v6, #16
	WORD $0x6e613b1b // shll2.4s v27, v24, #16
	WORD $0x2e613b18 // shll.4s  v24, v24, #16
	WORD $0x6e6138fc // shll2.4s v28, v7, #16
	WORD $0x2e6138e7 // shll.4s  v7,  v7, #16
	WORD $0x6e613b3d // shll2.4s v29, v25, #16
	WORD $0x2e613b39 // shll.4s  v25, v25, #16
	WORD $0x4e24d442 // fadd.4s  v2,  v2,  v4
	WORD $0x4e31d610 // fadd.4s  v16, v16, v17
	WORD $0x4e25d463 // fadd.4s  v3,  v3,  v5
	WORD $0x4e33d652 // fadd.4s  v18, v18, v19
	WORD $0x4e38d4c6 // fadd.4s  v6,  v6,  v24
	WORD $0x4e3bd75a // fadd.4s  v26, v26, v27
	WORD $0x4e39d4e7 // fadd.4s  v7,  v7,  v25
	WORD $0x4e3dd79c // fadd.4s  v28, v28, v29
	WORD $0x0ea16842 // bfcvtn.4h  v2, v2
	WORD $0x4ea16a02 // bfcvtn2.8h v2, v16
	WORD $0x0ea16863 // bfcvtn.4h  v3, v3
	WORD $0x4ea16a43 // bfcvtn2.8h v3, v18
	WORD $0x0ea168c6 // bfcvtn.4h  v6, v6
	WORD $0x4ea16b46 // bfcvtn2.8h v6, v26
	WORD $0x0ea168e7 // bfcvtn.4h  v7, v7
	WORD $0x4ea16b87 // bfcvtn2.8h v7, v28
	FSTPQ (F2, F3), (R0)
	FSTPQ (F6, F7), 32(R0)
	ADD $64, R0
	SUBS $64, R1
	BGE loop64
end64:
	ADDS $64, R1
	BEQ done

loop32:
	CMP $32, R1
	BLT tail16
	FLDPQ (R2), (F2, F3)
	FLDPQ (R3), (F4, F5)
	ADD $32, R2
	ADD $32, R3
	WORD $0x6e613850 // shll2.4s v16, v2, #16
	WORD $0x2e613842 // shll.4s  v2,  v2, #16
	WORD $0x6e613891 // shll2.4s v17, v4, #16
	WORD $0x2e613884 // shll.4s  v4,  v4, #16
	WORD $0x6e613872 // shll2.4s v18, v3, #16
	WORD $0x2e613863 // shll.4s  v3,  v3, #16
	WORD $0x6e6138b3 // shll2.4s v19, v5, #16
	WORD $0x2e6138a5 // shll.4s  v5,  v5, #16
	WORD $0x4e24d442 // fadd.4s  v2,  v2,  v4
	WORD $0x4e31d610 // fadd.4s  v16, v16, v17
	WORD $0x4e25d463 // fadd.4s  v3,  v3,  v5
	WORD $0x4e33d652 // fadd.4s  v18, v18, v19
	WORD $0x0ea16842 // bfcvtn.4h  v2, v2
	WORD $0x4ea16a02 // bfcvtn2.8h v2, v16
	WORD $0x0ea16863 // bfcvtn.4h  v3, v3
	WORD $0x4ea16a43 // bfcvtn2.8h v3, v18
	FSTPQ (F2, F3), (R0)
	ADD $32, R0
	SUB $32, R1
	CBZ R1, done

tail16:
	CMP $16, R1
	BLT done
	VLD1.P 16(R2), [V3.B16]
	VLD1.P 16(R3), [V4.B16]
	WORD $0x6e613865 // shll2.4s v5, v3, #16
	WORD $0x2e613863 // shll.4s  v3, v3, #16
	WORD $0x6e613886 // shll2.4s v6, v4, #16
	WORD $0x2e613884 // shll.4s  v4, v4, #16
	WORD $0x4e24d463 // fadd.4s  v3, v3, v4
	WORD $0x4e26d4a4 // fadd.4s  v4, v5, v6
	WORD $0x0ea16863 // bfcvtn.4h  v3, v3
	WORD $0x4ea16883 // bfcvtn2.8h v3, v4
	VST1.P [V3.B16], 16(R0)

done:
	RET

// func fuseBFloat16SumNEON(dst, a, b []byte)
// Computes bfloat16 dst[i] = a[i] + b[i] over 32-byte (16-element) interleaved
// blocks with a 16-byte tail. dst may alias a or b. Caller guarantees equal
// lengths that are a multiple of 16.
TEXT ·fuseBFloat16SumNEON(SB), NOSPLIT, $0-72
	MOVD dst_base+0(FP), R0
	MOVD dst_len+8(FP), R1
	MOVD a_base+24(FP), R2
	MOVD b_base+48(FP), R3

	WORD $0x4f000420 // movi.4s v0, #1
	WORD $0x4f03c7e1 // movi.4s v1, #127, msl #8 (0x00007fff)

loop64:
	CMP $64, R1
	BLT loop32
	VLD1.P 32(R2), [V2.B16, V3.B16]
	VLD1.P 32(R2), [V6.B16, V7.B16]
	VLD1.P 32(R3), [V4.B16, V5.B16]
	VLD1.P 32(R3), [V24.B16, V25.B16]
	WORD $0x6e613850 // shll2.4s v16, v2, #16
	WORD $0x2e613842 // shll.4s v2, v2, #16
	WORD $0x6e613891 // shll2.4s v17, v4, #16
	WORD $0x2e613884 // shll.4s v4, v4, #16
	WORD $0x6e613872 // shll2.4s v18, v3, #16
	WORD $0x2e613863 // shll.4s v3, v3, #16
	WORD $0x6e6138b3 // shll2.4s v19, v5, #16
	WORD $0x2e6138a5 // shll.4s v5, v5, #16
	WORD $0x6e6138da // shll2.4s v26, v6, #16
	WORD $0x2e6138c6 // shll.4s v6, v6, #16
	WORD $0x6e613b1b // shll2.4s v27, v24, #16
	WORD $0x2e613b18 // shll.4s v24, v24, #16
	WORD $0x6e6138fc // shll2.4s v28, v7, #16
	WORD $0x2e6138e7 // shll.4s v7, v7, #16
	WORD $0x6e613b3d // shll2.4s v29, v25, #16
	WORD $0x2e613b39 // shll.4s v25, v25, #16
	WORD $0x4e24d442 // fadd.4s v2, v2, v4
	WORD $0x4e31d610 // fadd.4s v16, v16, v17
	WORD $0x4e25d463 // fadd.4s v3, v3, v5
	WORD $0x4e33d652 // fadd.4s v18, v18, v19
	WORD $0x4e38d4c6 // fadd.4s v6, v6, v24
	WORD $0x4e3bd75a // fadd.4s v26, v26, v27
	WORD $0x4e39d4e7 // fadd.4s v7, v7, v25
	WORD $0x4e3dd79c // fadd.4s v28, v28, v29
	WORD $0x6f300444 // ushr.4s v4, v2, #16
	WORD $0x6f300611 // ushr.4s v17, v16, #16
	WORD $0x6f300465 // ushr.4s v5, v3, #16
	WORD $0x6f300653 // ushr.4s v19, v18, #16
	WORD $0x6f3004d8 // ushr.4s v24, v6, #16
	WORD $0x6f30075b // ushr.4s v27, v26, #16
	WORD $0x6f3004f9 // ushr.4s v25, v7, #16
	WORD $0x6f30079d // ushr.4s v29, v28, #16
	WORD $0x4e201c84 // and.16b v4, v4, v0
	WORD $0x4e201e31 // and.16b v17, v17, v0
	WORD $0x4e201ca5 // and.16b v5, v5, v0
	WORD $0x4e201e73 // and.16b v19, v19, v0
	WORD $0x4e201f18 // and.16b v24, v24, v0
	WORD $0x4e201f7b // and.16b v27, v27, v0
	WORD $0x4e201f39 // and.16b v25, v25, v0
	WORD $0x4e201fbd // and.16b v29, v29, v0
	WORD $0x4ea48442 // add.4s v2, v2, v4
	WORD $0x4eb18610 // add.4s v16, v16, v17
	WORD $0x4ea58463 // add.4s v3, v3, v5
	WORD $0x4eb38652 // add.4s v18, v18, v19
	WORD $0x4eb884c6 // add.4s v6, v6, v24
	WORD $0x4ebb875a // add.4s v26, v26, v27
	WORD $0x4eb984e7 // add.4s v7, v7, v25
	WORD $0x4ebd879c // add.4s v28, v28, v29
	WORD $0x0e614042 // addhn.4h v2, v2, v1
	WORD $0x4e614202 // addhn2.8h v2, v16, v1
	WORD $0x0e614063 // addhn.4h v3, v3, v1
	WORD $0x4e614243 // addhn2.8h v3, v18, v1
	WORD $0x0e6140c6 // addhn.4h v6, v6, v1
	WORD $0x4e614346 // addhn2.8h v6, v26, v1
	WORD $0x0e6140e7 // addhn.4h v7, v7, v1
	WORD $0x4e614387 // addhn2.8h v7, v28, v1
	VST1.P [V2.B16, V3.B16], 32(R0)
	VST1.P [V6.B16, V7.B16], 32(R0)
	SUB $64, R1
	B loop64

loop32:
	CMP $32, R1
	BLT tail16
	VLD1.P 32(R2), [V2.B16, V3.B16]
	VLD1.P 32(R3), [V4.B16, V5.B16]
	WORD $0x6e613850 // shll2.4s v16, v2, #16
	WORD $0x2e613842 // shll.4s  v2,  v2, #16
	WORD $0x6e613891 // shll2.4s v17, v4, #16
	WORD $0x2e613884 // shll.4s  v4,  v4, #16
	WORD $0x6e613872 // shll2.4s v18, v3, #16
	WORD $0x2e613863 // shll.4s  v3,  v3, #16
	WORD $0x6e6138b3 // shll2.4s v19, v5, #16
	WORD $0x2e6138a5 // shll.4s  v5,  v5, #16
	WORD $0x4e24d442 // fadd.4s v2,  v2,  v4
	WORD $0x4e31d610 // fadd.4s v16, v16, v17
	WORD $0x4e25d463 // fadd.4s v3,  v3,  v5
	WORD $0x4e33d652 // fadd.4s v18, v18, v19
	WORD $0x6f300454 // ushr.4s v20, v2,  #16
	WORD $0x6f300615 // ushr.4s v21, v16, #16
	WORD $0x6f300476 // ushr.4s v22, v3,  #16
	WORD $0x6f300657 // ushr.4s v23, v18, #16
	WORD $0x4e201e94 // and.16b v20, v20, v0
	WORD $0x4e201eb5 // and.16b v21, v21, v0
	WORD $0x4e201ed6 // and.16b v22, v22, v0
	WORD $0x4e201ef7 // and.16b v23, v23, v0
	WORD $0x4eb48442 // add.4s  v2,  v2,  v20
	WORD $0x4eb58610 // add.4s  v16, v16, v21
	WORD $0x4eb68463 // add.4s  v3,  v3,  v22
	WORD $0x4eb78652 // add.4s  v18, v18, v23
	WORD $0x0e614042 // addhn.4h  v2, v2,  v1
	WORD $0x4e614202 // addhn2.8h v2, v16, v1
	WORD $0x0e614063 // addhn.4h  v3, v3,  v1
	WORD $0x4e614243 // addhn2.8h v3, v18, v1
	VST1.P [V2.B16, V3.B16], 32(R0)
	SUB $32, R1
	B loop32

tail16:
	CMP $16, R1
	BLT done
	VLD1.P 16(R2), [V3.B16]
	VLD1.P 16(R3), [V4.B16]
	WORD $0x6e613865 // shll2.4s v5, v3, #16
	WORD $0x2e613863 // shll.4s v3, v3, #16
	WORD $0x6e613886 // shll2.4s v6, v4, #16
	WORD $0x2e613884 // shll.4s v4, v4, #16
	WORD $0x4e24d463 // fadd.4s v3, v3, v4
	WORD $0x4e26d4a4 // fadd.4s v4, v5, v6
	WORD $0x6f300467 // ushr.4s v7, v3, #16
	WORD $0x6f300486 // ushr.4s v6, v4, #16
	WORD $0x4e201ce7 // and.16b v7, v7, v0
	WORD $0x4e201cc6 // and.16b v6, v6, v0
	WORD $0x4ea78463 // add.4s v3, v3, v7
	WORD $0x4ea68484 // add.4s v4, v4, v6
	WORD $0x0e614063 // addhn.4h v3, v3, v1
	WORD $0x4e614083 // addhn2.8h v3, v4, v1
	VST1.P [V3.B16], 16(R0)

done:
	RET

// func reduceBFloat16MaxNEON(dst, src []byte)
// Computes bfloat16 dst[i] = (dst[i] > src[i]) ? dst[i] : src[i] over 32-byte
// (16-element) interleaved blocks with a 16-byte tail, preserving raw bit
// patterns on NaN and signed-zero ties.
TEXT ·reduceBFloat16MaxNEON(SB), NOSPLIT, $0-48
	MOVD dst_base+0(FP), R0
	MOVD dst_len+8(FP), R1
	MOVD src_base+24(FP), R2

loop32:
	CMP $32, R1
	BLT tail16
	VLD1 (R0), [V2.B16, V3.B16]
	VLD1.P 32(R2), [V4.B16, V5.B16]
	WORD $0x2e613850 // shll.4s  v16, v2, #16
	WORD $0x6e613851 // shll2.4s v17, v2, #16
	WORD $0x2e613892 // shll.4s  v18, v4, #16
	WORD $0x6e613893 // shll2.4s v19, v4, #16
	WORD $0x2e613874 // shll.4s  v20, v3, #16
	WORD $0x6e613875 // shll2.4s v21, v3, #16
	WORD $0x2e6138b6 // shll.4s  v22, v5, #16
	WORD $0x6e6138b7 // shll2.4s v23, v5, #16
	WORD $0x6eb2e610 // fcmgt.4s v16, v16, v18
	WORD $0x6eb3e631 // fcmgt.4s v17, v17, v19
	WORD $0x6eb6e694 // fcmgt.4s v20, v20, v22
	WORD $0x6eb7e6b5 // fcmgt.4s v21, v21, v23
	WORD $0x4e511a00 // uzp1.8h v0, v16, v17
	WORD $0x4e551a81 // uzp1.8h v1, v20, v21
	WORD $0x6e641c40 // bsl.16b v0, v2, v4
	WORD $0x6e651c61 // bsl.16b v1, v3, v5
	VST1.P [V0.B16, V1.B16], 32(R0)
	SUB $32, R1
	B loop32

tail16:
	CMP $16, R1
	BLT done
	VLD1 (R0), [V3.B16]
	VLD1.P 16(R2), [V4.B16]
	WORD $0x2e613865 // shll.4s v5, v3, #16
	WORD $0x6e613866 // shll2.4s v6, v3, #16
	WORD $0x2e613880 // shll.4s v0, v4, #16
	WORD $0x6e613881 // shll2.4s v1, v4, #16
	WORD $0x6ea0e4a0 // fcmgt.4s v0, v5, v0
	WORD $0x6ea1e4c1 // fcmgt.4s v1, v6, v1
	WORD $0x4e411800 // uzp1.8h v0, v0, v1
	WORD $0x6e641c60 // bsl.16b v0, v3, v4
	VST1.P [V0.B16], 16(R0)

done:
	RET

// func fuseBFloat16MaxNEON(dst, a, b []byte)
// Computes bfloat16 dst[i] = (a[i] > b[i]) ? a[i] : b[i] over 32-byte
// interleaved blocks with a 16-byte tail.
TEXT ·fuseBFloat16MaxNEON(SB), NOSPLIT, $0-72
	MOVD dst_base+0(FP), R0
	MOVD dst_len+8(FP), R1
	MOVD a_base+24(FP), R2
	MOVD b_base+48(FP), R3

loop32:
	CMP $32, R1
	BLT tail16
	VLD1.P 32(R2), [V2.B16, V3.B16]
	VLD1.P 32(R3), [V4.B16, V5.B16]
	WORD $0x2e613850 // shll.4s  v16, v2, #16
	WORD $0x6e613851 // shll2.4s v17, v2, #16
	WORD $0x2e613892 // shll.4s  v18, v4, #16
	WORD $0x6e613893 // shll2.4s v19, v4, #16
	WORD $0x2e613874 // shll.4s  v20, v3, #16
	WORD $0x6e613875 // shll2.4s v21, v3, #16
	WORD $0x2e6138b6 // shll.4s  v22, v5, #16
	WORD $0x6e6138b7 // shll2.4s v23, v5, #16
	WORD $0x6eb2e610 // fcmgt.4s v16, v16, v18
	WORD $0x6eb3e631 // fcmgt.4s v17, v17, v19
	WORD $0x6eb6e694 // fcmgt.4s v20, v20, v22
	WORD $0x6eb7e6b5 // fcmgt.4s v21, v21, v23
	WORD $0x4e511a00 // uzp1.8h v0, v16, v17
	WORD $0x4e551a81 // uzp1.8h v1, v20, v21
	WORD $0x6e641c40 // bsl.16b v0, v2, v4
	WORD $0x6e651c61 // bsl.16b v1, v3, v5
	VST1.P [V0.B16, V1.B16], 32(R0)
	SUB $32, R1
	B loop32

tail16:
	CMP $16, R1
	BLT done
	VLD1.P 16(R2), [V3.B16]
	VLD1.P 16(R3), [V4.B16]
	WORD $0x2e613865 // shll.4s v5, v3, #16
	WORD $0x6e613866 // shll2.4s v6, v3, #16
	WORD $0x2e613880 // shll.4s v0, v4, #16
	WORD $0x6e613881 // shll2.4s v1, v4, #16
	WORD $0x6ea0e4a0 // fcmgt.4s v0, v5, v0
	WORD $0x6ea1e4c1 // fcmgt.4s v1, v6, v1
	WORD $0x4e411800 // uzp1.8h v0, v0, v1
	WORD $0x6e641c60 // bsl.16b v0, v3, v4
	VST1.P [V0.B16], 16(R0)

done:
	RET

// func reduceBFloat16MinNEON(dst, src []byte)
// Computes bfloat16 dst[i] = (dst[i] < src[i]) ? dst[i] : src[i] over 32-byte
// (16-element) interleaved blocks with a 16-byte tail, preserving raw bit
// patterns on NaN and signed-zero ties.
TEXT ·reduceBFloat16MinNEON(SB), NOSPLIT, $0-48
	MOVD dst_base+0(FP), R0
	MOVD dst_len+8(FP), R1
	MOVD src_base+24(FP), R2

loop32:
	CMP $32, R1
	BLT tail16
	VLD1 (R0), [V2.B16, V3.B16]
	VLD1.P 32(R2), [V4.B16, V5.B16]
	WORD $0x2e613850 // shll.4s  v16, v2, #16
	WORD $0x6e613851 // shll2.4s v17, v2, #16
	WORD $0x2e613892 // shll.4s  v18, v4, #16
	WORD $0x6e613893 // shll2.4s v19, v4, #16
	WORD $0x2e613874 // shll.4s  v20, v3, #16
	WORD $0x6e613875 // shll2.4s v21, v3, #16
	WORD $0x2e6138b6 // shll.4s  v22, v5, #16
	WORD $0x6e6138b7 // shll2.4s v23, v5, #16
	WORD $0x6eb0e650 // fcmgt.4s v16, v18, v16
	WORD $0x6eb1e671 // fcmgt.4s v17, v19, v17
	WORD $0x6eb4e6d4 // fcmgt.4s v20, v22, v20
	WORD $0x6eb5e6f5 // fcmgt.4s v21, v23, v21
	WORD $0x4e511a00 // uzp1.8h v0, v16, v17
	WORD $0x4e551a81 // uzp1.8h v1, v20, v21
	WORD $0x6e641c40 // bsl.16b v0, v2, v4
	WORD $0x6e651c61 // bsl.16b v1, v3, v5
	VST1.P [V0.B16, V1.B16], 32(R0)
	SUB $32, R1
	B loop32

tail16:
	CMP $16, R1
	BLT done
	VLD1 (R0), [V3.B16]
	VLD1.P 16(R2), [V4.B16]
	WORD $0x2e613865 // shll.4s v5, v3, #16
	WORD $0x6e613866 // shll2.4s v6, v3, #16
	WORD $0x2e613880 // shll.4s v0, v4, #16
	WORD $0x6e613881 // shll2.4s v1, v4, #16
	WORD $0x6ea5e400 // fcmgt.4s v0, v0, v5
	WORD $0x6ea6e421 // fcmgt.4s v1, v1, v6
	WORD $0x4e411800 // uzp1.8h v0, v0, v1
	WORD $0x6e641c60 // bsl.16b v0, v3, v4
	VST1.P [V0.B16], 16(R0)

done:
	RET

// func fuseBFloat16MinNEON(dst, a, b []byte)
// Computes bfloat16 dst[i] = (a[i] < b[i]) ? a[i] : b[i] over 32-byte
// interleaved blocks with a 16-byte tail.
TEXT ·fuseBFloat16MinNEON(SB), NOSPLIT, $0-72
	MOVD dst_base+0(FP), R0
	MOVD dst_len+8(FP), R1
	MOVD a_base+24(FP), R2
	MOVD b_base+48(FP), R3

loop32:
	CMP $32, R1
	BLT tail16
	VLD1.P 32(R2), [V2.B16, V3.B16]
	VLD1.P 32(R3), [V4.B16, V5.B16]
	WORD $0x2e613850 // shll.4s  v16, v2, #16
	WORD $0x6e613851 // shll2.4s v17, v2, #16
	WORD $0x2e613892 // shll.4s  v18, v4, #16
	WORD $0x6e613893 // shll2.4s v19, v4, #16
	WORD $0x2e613874 // shll.4s  v20, v3, #16
	WORD $0x6e613875 // shll2.4s v21, v3, #16
	WORD $0x2e6138b6 // shll.4s  v22, v5, #16
	WORD $0x6e6138b7 // shll2.4s v23, v5, #16
	WORD $0x6eb0e650 // fcmgt.4s v16, v18, v16
	WORD $0x6eb1e671 // fcmgt.4s v17, v19, v17
	WORD $0x6eb4e6d4 // fcmgt.4s v20, v22, v20
	WORD $0x6eb5e6f5 // fcmgt.4s v21, v23, v21
	WORD $0x4e511a00 // uzp1.8h v0, v16, v17
	WORD $0x4e551a81 // uzp1.8h v1, v20, v21
	WORD $0x6e641c40 // bsl.16b v0, v2, v4
	WORD $0x6e651c61 // bsl.16b v1, v3, v5
	VST1.P [V0.B16, V1.B16], 32(R0)
	SUB $32, R1
	B loop32

tail16:
	CMP $16, R1
	BLT done
	VLD1.P 16(R2), [V3.B16]
	VLD1.P 16(R3), [V4.B16]
	WORD $0x2e613865 // shll.4s v5, v3, #16
	WORD $0x6e613866 // shll2.4s v6, v3, #16
	WORD $0x2e613880 // shll.4s v0, v4, #16
	WORD $0x6e613881 // shll2.4s v1, v4, #16
	WORD $0x6ea5e400 // fcmgt.4s v0, v0, v5
	WORD $0x6ea6e421 // fcmgt.4s v1, v1, v6
	WORD $0x4e411800 // uzp1.8h v0, v0, v1
	WORD $0x6e641c60 // bsl.16b v0, v3, v4
	VST1.P [V0.B16], 16(R0)

done:
	RET

// func reduceFloat32SumNEON(dst, src []byte)
// Computes float32 dst[i] += src[i] over 64-byte (16-element) blocks with a
// 32-byte tail. Caller guarantees equal lengths that are a multiple of 32.
TEXT ·reduceFloat32SumNEON(SB), NOSPLIT, $0-48
	MOVD dst_base+0(FP), R0
	MOVD dst_len+8(FP), R1
	MOVD src_base+24(FP), R2

	SUBS $64, R1
	BLT end64
loop64:
	FLDPQ (R0), (F0, F1)
	FLDPQ 32(R0), (F2, F3)
	FLDPQ (R2), (F4, F5)
	FLDPQ 32(R2), (F6, F7)
	ADD $64, R2
	WORD $0x4e24d400 // fadd.4s v0, v0, v4
	WORD $0x4e25d421 // fadd.4s v1, v1, v5
	WORD $0x4e26d442 // fadd.4s v2, v2, v6
	WORD $0x4e27d463 // fadd.4s v3, v3, v7
	FSTPQ (F0, F1), (R0)
	FSTPQ (F2, F3), 32(R0)
	ADD $64, R0
	SUBS $64, R1
	BGE loop64
end64:
	ADDS $64, R1
	BEQ done

tail32:
	CMP $32, R1
	BLT done
	FLDPQ (R0), (F0, F1)
	FLDPQ (R2), (F2, F3)
	WORD $0x4e22d400 // fadd.4s v0, v0, v2
	WORD $0x4e23d421 // fadd.4s v1, v1, v3
	FSTPQ (F0, F1), (R0)

done:
	RET

// func fuseFloat32SumNEON(dst, a, b []byte)
// Computes float32 dst[i] = a[i] + b[i] over 64-byte (16-element) blocks with
// a 32-byte tail. dst may alias a or b. Caller guarantees equal lengths that
// are a multiple of 32.
TEXT ·fuseFloat32SumNEON(SB), NOSPLIT, $0-72
	MOVD dst_base+0(FP), R0
	MOVD dst_len+8(FP), R1
	MOVD a_base+24(FP), R2
	MOVD b_base+48(FP), R3

	SUBS $64, R1
	BLT end64
loop64:
	FLDPQ (R2), (F0, F1)
	FLDPQ 32(R2), (F2, F3)
	FLDPQ (R3), (F4, F5)
	FLDPQ 32(R3), (F6, F7)
	ADD $64, R2
	ADD $64, R3
	WORD $0x4e24d400 // fadd.4s v0, v0, v4
	WORD $0x4e25d421 // fadd.4s v1, v1, v5
	WORD $0x4e26d442 // fadd.4s v2, v2, v6
	WORD $0x4e27d463 // fadd.4s v3, v3, v7
	FSTPQ (F0, F1), (R0)
	FSTPQ (F2, F3), 32(R0)
	ADD $64, R0
	SUBS $64, R1
	BGE loop64
end64:
	ADDS $64, R1
	BEQ done

tail32:
	CMP $32, R1
	BLT done
	FLDPQ (R2), (F0, F1)
	FLDPQ (R3), (F2, F3)
	WORD $0x4e22d400 // fadd.4s v0, v0, v2
	WORD $0x4e23d421 // fadd.4s v1, v1, v3
	FSTPQ (F0, F1), (R0)

done:
	RET

// func reduceFloat32MaxNEON(dst, src []byte)
// Computes float32 dst[i] = (dst[i] > src[i]) ? dst[i] : src[i] over 64-byte
// (16-element) blocks with a 32-byte tail, matching C++ NaN and signed-zero
// right-operand selection.
TEXT ·reduceFloat32MaxNEON(SB), NOSPLIT, $0-48
	MOVD dst_base+0(FP), R0
	MOVD dst_len+8(FP), R1
	MOVD src_base+24(FP), R2

loop64:
	CMP $64, R1
	BLT tail32
	VLD1 (R0), [V0.S4, V1.S4, V2.S4, V3.S4]
	VLD1.P 64(R2), [V4.S4, V5.S4, V6.S4, V7.S4]
	WORD $0x6ea4e410 // fcmgt.4s v16, v0, v4
	WORD $0x6ea5e431 // fcmgt.4s v17, v1, v5
	WORD $0x6ea6e452 // fcmgt.4s v18, v2, v6
	WORD $0x6ea7e473 // fcmgt.4s v19, v3, v7
	WORD $0x6e641c10 // bsl.16b v16, v0, v4
	WORD $0x6e651c31 // bsl.16b v17, v1, v5
	WORD $0x6e661c52 // bsl.16b v18, v2, v6
	WORD $0x6e671c73 // bsl.16b v19, v3, v7
	VST1.P [V16.S4, V17.S4, V18.S4, V19.S4], 64(R0)
	SUB $64, R1
	B loop64

tail32:
	CMP $32, R1
	BLT done
	VLD1 (R0), [V0.S4, V1.S4]
	VLD1.P 32(R2), [V2.S4, V3.S4]
	WORD $0x6ea2e404 // fcmgt.4s v4, v0, v2
	WORD $0x6ea3e425 // fcmgt.4s v5, v1, v3
	WORD $0x6e621c04 // bsl.16b v4, v0, v2
	WORD $0x6e631c25 // bsl.16b v5, v1, v3
	VST1.P [V4.S4, V5.S4], 32(R0)

done:
	RET

// func fuseFloat32MaxNEON(dst, a, b []byte)
// Computes float32 dst[i] = (a[i] > b[i]) ? a[i] : b[i] over 64-byte blocks
// with a 32-byte tail.
TEXT ·fuseFloat32MaxNEON(SB), NOSPLIT, $0-72
	MOVD dst_base+0(FP), R0
	MOVD dst_len+8(FP), R1
	MOVD a_base+24(FP), R2
	MOVD b_base+48(FP), R3

loop64:
	CMP $64, R1
	BLT tail32
	VLD1.P 64(R2), [V0.S4, V1.S4, V2.S4, V3.S4]
	VLD1.P 64(R3), [V4.S4, V5.S4, V6.S4, V7.S4]
	WORD $0x6ea4e410 // fcmgt.4s v16, v0, v4
	WORD $0x6ea5e431 // fcmgt.4s v17, v1, v5
	WORD $0x6ea6e452 // fcmgt.4s v18, v2, v6
	WORD $0x6ea7e473 // fcmgt.4s v19, v3, v7
	WORD $0x6e641c10 // bsl.16b v16, v0, v4
	WORD $0x6e651c31 // bsl.16b v17, v1, v5
	WORD $0x6e661c52 // bsl.16b v18, v2, v6
	WORD $0x6e671c73 // bsl.16b v19, v3, v7
	VST1.P [V16.S4, V17.S4, V18.S4, V19.S4], 64(R0)
	SUB $64, R1
	B loop64

tail32:
	CMP $32, R1
	BLT done
	VLD1.P 32(R2), [V0.S4, V1.S4]
	VLD1.P 32(R3), [V2.S4, V3.S4]
	WORD $0x6ea2e404 // fcmgt.4s v4, v0, v2
	WORD $0x6ea3e425 // fcmgt.4s v5, v1, v3
	WORD $0x6e621c04 // bsl.16b v4, v0, v2
	WORD $0x6e631c25 // bsl.16b v5, v1, v3
	VST1.P [V4.S4, V5.S4], 32(R0)

done:
	RET

// func reduceFloat32MinNEON(dst, src []byte)
// Computes float32 dst[i] = (dst[i] < src[i]) ? dst[i] : src[i] over 64-byte
// (16-element) blocks with a 32-byte tail, matching C++ NaN and signed-zero
// right-operand selection.
TEXT ·reduceFloat32MinNEON(SB), NOSPLIT, $0-48
	MOVD dst_base+0(FP), R0
	MOVD dst_len+8(FP), R1
	MOVD src_base+24(FP), R2

loop64:
	CMP $64, R1
	BLT tail32
	VLD1 (R0), [V0.S4, V1.S4, V2.S4, V3.S4]
	VLD1.P 64(R2), [V4.S4, V5.S4, V6.S4, V7.S4]
	WORD $0x6ea0e490 // fcmgt.4s v16, v4, v0
	WORD $0x6ea1e4b1 // fcmgt.4s v17, v5, v1
	WORD $0x6ea2e4d2 // fcmgt.4s v18, v6, v2
	WORD $0x6ea3e4f3 // fcmgt.4s v19, v7, v3
	WORD $0x6e641c10 // bsl.16b v16, v0, v4
	WORD $0x6e651c31 // bsl.16b v17, v1, v5
	WORD $0x6e661c52 // bsl.16b v18, v2, v6
	WORD $0x6e671c73 // bsl.16b v19, v3, v7
	VST1.P [V16.S4, V17.S4, V18.S4, V19.S4], 64(R0)
	SUB $64, R1
	B loop64

tail32:
	CMP $32, R1
	BLT done
	VLD1 (R0), [V0.S4, V1.S4]
	VLD1.P 32(R2), [V2.S4, V3.S4]
	WORD $0x6ea0e444 // fcmgt.4s v4, v2, v0
	WORD $0x6ea1e465 // fcmgt.4s v5, v3, v1
	WORD $0x6e621c04 // bsl.16b v4, v0, v2
	WORD $0x6e631c25 // bsl.16b v5, v1, v3
	VST1.P [V4.S4, V5.S4], 32(R0)

done:
	RET

// func fuseFloat32MinNEON(dst, a, b []byte)
// Computes float32 dst[i] = (a[i] < b[i]) ? a[i] : b[i] over 64-byte blocks
// with a 32-byte tail.
TEXT ·fuseFloat32MinNEON(SB), NOSPLIT, $0-72
	MOVD dst_base+0(FP), R0
	MOVD dst_len+8(FP), R1
	MOVD a_base+24(FP), R2
	MOVD b_base+48(FP), R3

loop64:
	CMP $64, R1
	BLT tail32
	VLD1.P 64(R2), [V0.S4, V1.S4, V2.S4, V3.S4]
	VLD1.P 64(R3), [V4.S4, V5.S4, V6.S4, V7.S4]
	WORD $0x6ea0e490 // fcmgt.4s v16, v4, v0
	WORD $0x6ea1e4b1 // fcmgt.4s v17, v5, v1
	WORD $0x6ea2e4d2 // fcmgt.4s v18, v6, v2
	WORD $0x6ea3e4f3 // fcmgt.4s v19, v7, v3
	WORD $0x6e641c10 // bsl.16b v16, v0, v4
	WORD $0x6e651c31 // bsl.16b v17, v1, v5
	WORD $0x6e661c52 // bsl.16b v18, v2, v6
	WORD $0x6e671c73 // bsl.16b v19, v3, v7
	VST1.P [V16.S4, V17.S4, V18.S4, V19.S4], 64(R0)
	SUB $64, R1
	B loop64

tail32:
	CMP $32, R1
	BLT done
	VLD1.P 32(R2), [V0.S4, V1.S4]
	VLD1.P 32(R3), [V2.S4, V3.S4]
	WORD $0x6ea0e444 // fcmgt.4s v4, v2, v0
	WORD $0x6ea1e465 // fcmgt.4s v5, v3, v1
	WORD $0x6e621c04 // bsl.16b v4, v0, v2
	WORD $0x6e631c25 // bsl.16b v5, v1, v3
	VST1.P [V4.S4, V5.S4], 32(R0)

done:
	RET

// func reduceUint32SumNEON(dst, src []byte)
// Computes uint32/int32 dst[i] += src[i] over 32-byte (8-element) blocks.
TEXT ·reduceUint32SumNEON(SB), NOSPLIT, $0-48
	MOVD dst_base+0(FP), R0
	MOVD dst_len+8(FP), R1
	MOVD src_base+24(FP), R2

loop:
	CMP $32, R1
	BLT done
	VLD1 (R0), [V0.S4, V1.S4]
	VLD1.P 32(R2), [V2.S4, V3.S4]
	WORD $0x4ea28400 // add.4s v0, v0, v2
	WORD $0x4ea38421 // add.4s v1, v1, v3
	VST1.P [V0.S4, V1.S4], 32(R0)
	SUB $32, R1
	B loop

done:
	RET

// func fuseUint32SumNEON(dst, a, b []byte)
// Computes uint32/int32 dst[i] = a[i] + b[i] over 32-byte (8-element) blocks.
TEXT ·fuseUint32SumNEON(SB), NOSPLIT, $0-72
	MOVD dst_base+0(FP), R0
	MOVD dst_len+8(FP), R1
	MOVD a_base+24(FP), R2
	MOVD b_base+48(FP), R3

loop:
	CMP $32, R1
	BLT done
	VLD1.P 32(R2), [V0.S4, V1.S4]
	VLD1.P 32(R3), [V2.S4, V3.S4]
	WORD $0x4ea28400 // add.4s v0, v0, v2
	WORD $0x4ea38421 // add.4s v1, v1, v3
	VST1.P [V0.S4, V1.S4], 32(R0)
	SUB $32, R1
	B loop

done:
	RET

// func reduceInt32MaxNEON(dst, src []byte)
// Computes signed int32 dst[i] = max(dst[i], src[i]) over 32-byte blocks.
TEXT ·reduceInt32MaxNEON(SB), NOSPLIT, $0-48
	MOVD dst_base+0(FP), R0
	MOVD dst_len+8(FP), R1
	MOVD src_base+24(FP), R2

loop:
	CMP $32, R1
	BLT done
	VLD1 (R0), [V0.S4, V1.S4]
	VLD1.P 32(R2), [V2.S4, V3.S4]
	WORD $0x4ea26400 // smax.4s v0, v0, v2
	WORD $0x4ea36421 // smax.4s v1, v1, v3
	VST1.P [V0.S4, V1.S4], 32(R0)
	SUB $32, R1
	B loop

done:
	RET

// func fuseInt32MaxNEON(dst, a, b []byte)
// Computes signed int32 dst[i] = max(a[i], b[i]) over 32-byte blocks.
TEXT ·fuseInt32MaxNEON(SB), NOSPLIT, $0-72
	MOVD dst_base+0(FP), R0
	MOVD dst_len+8(FP), R1
	MOVD a_base+24(FP), R2
	MOVD b_base+48(FP), R3

loop:
	CMP $32, R1
	BLT done
	VLD1.P 32(R2), [V0.S4, V1.S4]
	VLD1.P 32(R3), [V2.S4, V3.S4]
	WORD $0x4ea26400 // smax.4s v0, v0, v2
	WORD $0x4ea36421 // smax.4s v1, v1, v3
	VST1.P [V0.S4, V1.S4], 32(R0)
	SUB $32, R1
	B loop

done:
	RET

// func reduceInt32MinNEON(dst, src []byte)
// Computes signed int32 dst[i] = min(dst[i], src[i]) over 32-byte blocks.
TEXT ·reduceInt32MinNEON(SB), NOSPLIT, $0-48
	MOVD dst_base+0(FP), R0
	MOVD dst_len+8(FP), R1
	MOVD src_base+24(FP), R2

loop:
	CMP $32, R1
	BLT done
	VLD1 (R0), [V0.S4, V1.S4]
	VLD1.P 32(R2), [V2.S4, V3.S4]
	WORD $0x4ea26c00 // smin.4s v0, v0, v2
	WORD $0x4ea36c21 // smin.4s v1, v1, v3
	VST1.P [V0.S4, V1.S4], 32(R0)
	SUB $32, R1
	B loop

done:
	RET

// func fuseInt32MinNEON(dst, a, b []byte)
// Computes signed int32 dst[i] = min(a[i], b[i]) over 32-byte blocks.
TEXT ·fuseInt32MinNEON(SB), NOSPLIT, $0-72
	MOVD dst_base+0(FP), R0
	MOVD dst_len+8(FP), R1
	MOVD a_base+24(FP), R2
	MOVD b_base+48(FP), R3

loop:
	CMP $32, R1
	BLT done
	VLD1.P 32(R2), [V0.S4, V1.S4]
	VLD1.P 32(R3), [V2.S4, V3.S4]
	WORD $0x4ea26c00 // smin.4s v0, v0, v2
	WORD $0x4ea36c21 // smin.4s v1, v1, v3
	VST1.P [V0.S4, V1.S4], 32(R0)
	SUB $32, R1
	B loop

done:
	RET

// func reduceUint32MaxNEON(dst, src []byte)
// Computes unsigned uint32 dst[i] = max(dst[i], src[i]) over 32-byte blocks.
TEXT ·reduceUint32MaxNEON(SB), NOSPLIT, $0-48
	MOVD dst_base+0(FP), R0
	MOVD dst_len+8(FP), R1
	MOVD src_base+24(FP), R2

loop:
	CMP $32, R1
	BLT done
	VLD1 (R0), [V0.S4, V1.S4]
	VLD1.P 32(R2), [V2.S4, V3.S4]
	WORD $0x6ea26400 // umax.4s v0, v0, v2
	WORD $0x6ea36421 // umax.4s v1, v1, v3
	VST1.P [V0.S4, V1.S4], 32(R0)
	SUB $32, R1
	B loop

done:
	RET

// func fuseUint32MaxNEON(dst, a, b []byte)
// Computes unsigned uint32 dst[i] = max(a[i], b[i]) over 32-byte blocks.
TEXT ·fuseUint32MaxNEON(SB), NOSPLIT, $0-72
	MOVD dst_base+0(FP), R0
	MOVD dst_len+8(FP), R1
	MOVD a_base+24(FP), R2
	MOVD b_base+48(FP), R3

loop:
	CMP $32, R1
	BLT done
	VLD1.P 32(R2), [V0.S4, V1.S4]
	VLD1.P 32(R3), [V2.S4, V3.S4]
	WORD $0x6ea26400 // umax.4s v0, v0, v2
	WORD $0x6ea36421 // umax.4s v1, v1, v3
	VST1.P [V0.S4, V1.S4], 32(R0)
	SUB $32, R1
	B loop

done:
	RET

// func reduceUint32MinNEON(dst, src []byte)
// Computes unsigned uint32 dst[i] = min(dst[i], src[i]) over 32-byte blocks.
TEXT ·reduceUint32MinNEON(SB), NOSPLIT, $0-48
	MOVD dst_base+0(FP), R0
	MOVD dst_len+8(FP), R1
	MOVD src_base+24(FP), R2

loop:
	CMP $32, R1
	BLT done
	VLD1 (R0), [V0.S4, V1.S4]
	VLD1.P 32(R2), [V2.S4, V3.S4]
	WORD $0x6ea26c00 // umin.4s v0, v0, v2
	WORD $0x6ea36c21 // umin.4s v1, v1, v3
	VST1.P [V0.S4, V1.S4], 32(R0)
	SUB $32, R1
	B loop

done:
	RET

// func fuseUint32MinNEON(dst, a, b []byte)
// Computes unsigned uint32 dst[i] = min(a[i], b[i]) over 32-byte blocks.
TEXT ·fuseUint32MinNEON(SB), NOSPLIT, $0-72
	MOVD dst_base+0(FP), R0
	MOVD dst_len+8(FP), R1
	MOVD a_base+24(FP), R2
	MOVD b_base+48(FP), R3

loop:
	CMP $32, R1
	BLT done
	VLD1.P 32(R2), [V0.S4, V1.S4]
	VLD1.P 32(R3), [V2.S4, V3.S4]
	WORD $0x6ea26c00 // umin.4s v0, v0, v2
	WORD $0x6ea36c21 // umin.4s v1, v1, v3
	VST1.P [V0.S4, V1.S4], 32(R0)
	SUB $32, R1
	B loop

done:
	RET

// func reduceUint64SumNEON(dst, src []byte)
// Computes uint64/int64 dst[i] += src[i] over 32-byte (4-element) blocks.
TEXT ·reduceUint64SumNEON(SB), NOSPLIT, $0-48
	MOVD dst_base+0(FP), R0
	MOVD dst_len+8(FP), R1
	MOVD src_base+24(FP), R2

loop:
	CMP $32, R1
	BLT done
	VLD1 (R0), [V0.D2, V1.D2]
	VLD1.P 32(R2), [V2.D2, V3.D2]
	WORD $0x4ee28400 // add.2d v0, v0, v2
	WORD $0x4ee38421 // add.2d v1, v1, v3
	VST1.P [V0.D2, V1.D2], 32(R0)
	SUB $32, R1
	B loop

done:
	RET

// func fuseUint64SumNEON(dst, a, b []byte)
// Computes uint64/int64 dst[i] = a[i] + b[i] over 32-byte (4-element) blocks.
TEXT ·fuseUint64SumNEON(SB), NOSPLIT, $0-72
	MOVD dst_base+0(FP), R0
	MOVD dst_len+8(FP), R1
	MOVD a_base+24(FP), R2
	MOVD b_base+48(FP), R3

loop:
	CMP $32, R1
	BLT done
	VLD1.P 32(R2), [V0.D2, V1.D2]
	VLD1.P 32(R3), [V2.D2, V3.D2]
	WORD $0x4ee28400 // add.2d v0, v0, v2
	WORD $0x4ee38421 // add.2d v1, v1, v3
	VST1.P [V0.D2, V1.D2], 32(R0)
	SUB $32, R1
	B loop

done:
	RET

// func reduceInt64MaxNEON(dst, src []byte)
// Computes signed int64 dst[i] = max(dst[i], src[i]) over 32-byte blocks.
TEXT ·reduceInt64MaxNEON(SB), NOSPLIT, $0-48
	MOVD dst_base+0(FP), R0
	MOVD dst_len+8(FP), R1
	MOVD src_base+24(FP), R2

loop:
	CMP $32, R1
	BLT done
	VLD1 (R0), [V0.D2, V1.D2]
	VLD1.P 32(R2), [V2.D2, V3.D2]
	WORD $0x4ee23404 // cmgt.2d v4, v0, v2
	WORD $0x4ee33425 // cmgt.2d v5, v1, v3
	WORD $0x6e621c04 // bsl.16b v4, v0, v2
	WORD $0x6e631c25 // bsl.16b v5, v1, v3
	VST1.P [V4.D2, V5.D2], 32(R0)
	SUB $32, R1
	B loop

done:
	RET

// func fuseInt64MaxNEON(dst, a, b []byte)
// Computes signed int64 dst[i] = max(a[i], b[i]) over 32-byte blocks.
TEXT ·fuseInt64MaxNEON(SB), NOSPLIT, $0-72
	MOVD dst_base+0(FP), R0
	MOVD dst_len+8(FP), R1
	MOVD a_base+24(FP), R2
	MOVD b_base+48(FP), R3

loop:
	CMP $32, R1
	BLT done
	VLD1.P 32(R2), [V0.D2, V1.D2]
	VLD1.P 32(R3), [V2.D2, V3.D2]
	WORD $0x4ee23404 // cmgt.2d v4, v0, v2
	WORD $0x4ee33425 // cmgt.2d v5, v1, v3
	WORD $0x6e621c04 // bsl.16b v4, v0, v2
	WORD $0x6e631c25 // bsl.16b v5, v1, v3
	VST1.P [V4.D2, V5.D2], 32(R0)
	SUB $32, R1
	B loop

done:
	RET

// func reduceInt64MinNEON(dst, src []byte)
// Computes signed int64 dst[i] = min(dst[i], src[i]) over 32-byte blocks.
TEXT ·reduceInt64MinNEON(SB), NOSPLIT, $0-48
	MOVD dst_base+0(FP), R0
	MOVD dst_len+8(FP), R1
	MOVD src_base+24(FP), R2

loop:
	CMP $32, R1
	BLT done
	VLD1 (R0), [V0.D2, V1.D2]
	VLD1.P 32(R2), [V2.D2, V3.D2]
	WORD $0x4ee03444 // cmgt.2d v4, v2, v0
	WORD $0x4ee13465 // cmgt.2d v5, v3, v1
	WORD $0x6e621c04 // bsl.16b v4, v0, v2
	WORD $0x6e631c25 // bsl.16b v5, v1, v3
	VST1.P [V4.D2, V5.D2], 32(R0)
	SUB $32, R1
	B loop

done:
	RET

// func fuseInt64MinNEON(dst, a, b []byte)
// Computes signed int64 dst[i] = min(a[i], b[i]) over 32-byte blocks.
TEXT ·fuseInt64MinNEON(SB), NOSPLIT, $0-72
	MOVD dst_base+0(FP), R0
	MOVD dst_len+8(FP), R1
	MOVD a_base+24(FP), R2
	MOVD b_base+48(FP), R3

loop:
	CMP $32, R1
	BLT done
	VLD1.P 32(R2), [V0.D2, V1.D2]
	VLD1.P 32(R3), [V2.D2, V3.D2]
	WORD $0x4ee03444 // cmgt.2d v4, v2, v0
	WORD $0x4ee13465 // cmgt.2d v5, v3, v1
	WORD $0x6e621c04 // bsl.16b v4, v0, v2
	WORD $0x6e631c25 // bsl.16b v5, v1, v3
	VST1.P [V4.D2, V5.D2], 32(R0)
	SUB $32, R1
	B loop

done:
	RET

// func reduceUint64MaxNEON(dst, src []byte)
// Computes unsigned uint64 dst[i] = max(dst[i], src[i]) over 32-byte blocks.
TEXT ·reduceUint64MaxNEON(SB), NOSPLIT, $0-48
	MOVD dst_base+0(FP), R0
	MOVD dst_len+8(FP), R1
	MOVD src_base+24(FP), R2

loop:
	CMP $32, R1
	BLT done
	VLD1 (R0), [V0.D2, V1.D2]
	VLD1.P 32(R2), [V2.D2, V3.D2]
	WORD $0x6ee23404 // cmhi.2d v4, v0, v2
	WORD $0x6ee33425 // cmhi.2d v5, v1, v3
	WORD $0x6e621c04 // bsl.16b v4, v0, v2
	WORD $0x6e631c25 // bsl.16b v5, v1, v3
	VST1.P [V4.D2, V5.D2], 32(R0)
	SUB $32, R1
	B loop

done:
	RET

// func fuseUint64MaxNEON(dst, a, b []byte)
// Computes unsigned uint64 dst[i] = max(a[i], b[i]) over 32-byte blocks.
TEXT ·fuseUint64MaxNEON(SB), NOSPLIT, $0-72
	MOVD dst_base+0(FP), R0
	MOVD dst_len+8(FP), R1
	MOVD a_base+24(FP), R2
	MOVD b_base+48(FP), R3

loop:
	CMP $32, R1
	BLT done
	VLD1.P 32(R2), [V0.D2, V1.D2]
	VLD1.P 32(R3), [V2.D2, V3.D2]
	WORD $0x6ee23404 // cmhi.2d v4, v0, v2
	WORD $0x6ee33425 // cmhi.2d v5, v1, v3
	WORD $0x6e621c04 // bsl.16b v4, v0, v2
	WORD $0x6e631c25 // bsl.16b v5, v1, v3
	VST1.P [V4.D2, V5.D2], 32(R0)
	SUB $32, R1
	B loop

done:
	RET

// func reduceUint64MinNEON(dst, src []byte)
// Computes unsigned uint64 dst[i] = min(dst[i], src[i]) over 32-byte blocks.
TEXT ·reduceUint64MinNEON(SB), NOSPLIT, $0-48
	MOVD dst_base+0(FP), R0
	MOVD dst_len+8(FP), R1
	MOVD src_base+24(FP), R2

loop:
	CMP $32, R1
	BLT done
	VLD1 (R0), [V0.D2, V1.D2]
	VLD1.P 32(R2), [V2.D2, V3.D2]
	WORD $0x6ee03444 // cmhi.2d v4, v2, v0
	WORD $0x6ee13465 // cmhi.2d v5, v3, v1
	WORD $0x6e621c04 // bsl.16b v4, v0, v2
	WORD $0x6e631c25 // bsl.16b v5, v1, v3
	VST1.P [V4.D2, V5.D2], 32(R0)
	SUB $32, R1
	B loop

done:
	RET

// func fuseUint64MinNEON(dst, a, b []byte)
// Computes unsigned uint64 dst[i] = min(a[i], b[i]) over 32-byte blocks.
TEXT ·fuseUint64MinNEON(SB), NOSPLIT, $0-72
	MOVD dst_base+0(FP), R0
	MOVD dst_len+8(FP), R1
	MOVD a_base+24(FP), R2
	MOVD b_base+48(FP), R3

loop:
	CMP $32, R1
	BLT done
	VLD1.P 32(R2), [V0.D2, V1.D2]
	VLD1.P 32(R3), [V2.D2, V3.D2]
	WORD $0x6ee03444 // cmhi.2d v4, v2, v0
	WORD $0x6ee13465 // cmhi.2d v5, v3, v1
	WORD $0x6e621c04 // bsl.16b v4, v0, v2
	WORD $0x6e631c25 // bsl.16b v5, v1, v3
	VST1.P [V4.D2, V5.D2], 32(R0)
	SUB $32, R1
	B loop

done:
	RET
