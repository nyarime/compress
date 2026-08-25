//go:build !amd64 && !arm64

package lzma2

func lzmaMatchLen(src []byte, pos, cpos, limit int) int {
	maxL := limit
	if r := len(src) - pos; r < maxL {
		maxL = r
	}
	if r := len(src) - cpos; r < maxL {
		maxL = r
	}
	l := 0
	for l < maxL && src[pos+l] == src[cpos+l] {
		l++
	}
	return l
}
