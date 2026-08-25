//go:build amd64

package zstd

//go:noescape
func zstdMatchLen(src []byte, pos, matchPos int) int
