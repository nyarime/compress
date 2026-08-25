//go:build amd64

package lzma2

const lzmaMatchSIMDThreshold = 64

//go:noescape
func lzmaMatchLenSIMD(src []byte, pos, cpos, maxL int) int

func lzmaMatchLen(src []byte, pos, cpos, limit int) int {
	maxL := limit
	if r := len(src) - pos; r < maxL {
		maxL = r
	}
	if r := len(src) - cpos; r < maxL {
		maxL = r
	}
	if maxL <= 0 {
		return 0
	}
	if maxL >= lzmaMatchSIMDThreshold {
		return lzmaMatchLenSIMD(src, pos, cpos, maxL)
	}
	return lzmaMatchLenScalar(src, pos, cpos, maxL)
}

func lzmaMatchLenScalar(src []byte, pos, cpos, maxL int) int {
	l := 0
	for l < maxL && src[pos+l] == src[cpos+l] {
		l++
	}
	return l
}
