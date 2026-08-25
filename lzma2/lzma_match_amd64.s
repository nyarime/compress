#include "textflag.h"

// func lzmaMatchLenSIMD(src []byte, pos, cpos, maxL int) int
//
// Returns the number of matching bytes starting at src[pos] vs src[cpos],
// bounded by maxL. Uses AVX2 VPCMPEQB to compare 32 bytes at a time.
TEXT ·lzmaMatchLenSIMD(SB), NOSPLIT, $0-56
	MOVQ src_base+0(FP), SI   // SI = &src[0]
	MOVQ pos+24(FP), R8       // R8 = pos
	MOVQ cpos+32(FP), R9      // R9 = cpos
	MOVQ maxL+40(FP), CX      // CX = maxL

	LEAQ (SI)(R8*1), R11      // R11 = &src[pos]
	LEAQ (SI)(R9*1), R12      // R12 = &src[cpos]
	XORQ AX, AX               // AX = matched count = 0

	CMPQ CX, $32
	JB scalar

avx2_loop:
	VMOVDQU (R11)(AX*1), Y0
	VMOVDQU (R12)(AX*1), Y1
	VPCMPEQB Y0, Y1, Y2
	VPMOVMSKB Y2, R13
	CMPL R13, $0xFFFFFFFF
	JNE avx2_mismatch

	ADDQ $32, AX
	LEAQ -32(CX), R14
	CMPQ AX, R14
	JBE avx2_loop
	JMP scalar

avx2_mismatch:
	NOTL R13
	BSFL R13, R13
	ADDQ R13, AX
	CMPQ AX, CX
	CMOVQGT CX, AX
	MOVQ AX, ret+48(FP)
	VZEROUPPER
	RET

scalar:
	CMPQ AX, CX
	JGE done
	MOVB (R11)(AX*1), R13
	CMPB R13, (R12)(AX*1)
	JNE done
	INCQ AX
	JMP scalar

done:
	MOVQ AX, ret+48(FP)
	VZEROUPPER
	RET
