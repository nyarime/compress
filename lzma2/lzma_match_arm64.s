#include "textflag.h"

// func lzmaMatchLenSIMD(src []byte, pos, cpos, maxL int) int
//
// Returns the number of matching bytes starting at src[pos] vs src[cpos],
// bounded by maxL. Uses ARM64 NEON to compare 16 bytes at a time.
TEXT ·lzmaMatchLenSIMD(SB), NOSPLIT, $0-56
	MOVD src_base+0(FP), R0   // R0 = &src[0]
	MOVD pos+24(FP), R2       // R2 = pos
	MOVD cpos+32(FP), R3      // R3 = cpos
	MOVD maxL+40(FP), R4      // R4 = maxL

	ADD R0, R2, R6            // R6 = &src[pos]
	ADD R0, R3, R7            // R7 = &src[cpos]
	MOVD ZR, R8               // R8 = matched count

	CMP $16, R4
	BLT scalar

neon_loop:
	ADD R6, R8, R9
	ADD R7, R8, R10

	VLD1 (R9), [V0.B16]
	VLD1 (R10), [V1.B16]
	VCMEQ V0.B16, V1.B16, V2.B16
	WORD $0x6E31AA50            // UMINV B16, V2.16B
	VMOV V16.B[0], R9

	CMP $0xFF, R9
	BNE neon_mismatch

	ADD $16, R8
	SUB R8, R4, R10
	CMP $16, R10
	BGE neon_loop
	B scalar

neon_mismatch:
	ADD R6, R8, R9
	ADD R7, R8, R10
	SUB R8, R4, R11
	MOVD $16, R12
	CMP R11, R12
	CSEL LT, R11, R12, R12
	MOVD ZR, R13

find_byte:
	CMP R13, R12
	BEQ found_end
	MOVBU (R9)(R13), R14
	MOVBU (R10)(R13), R15
	CMP R14, R15
	BNE found_end
	ADD $1, R13
	B find_byte

found_end:
	ADD R13, R8
	B done

scalar:
	CMP R8, R4
	BGE done
	ADD R6, R8, R9
	ADD R7, R8, R10
	MOVBU (R9), R11
	MOVBU (R10), R12
	CMP R11, R12
	BNE done
	ADD $1, R8
	B scalar

done:
	MOVD R8, ret+48(FP)
	RET
