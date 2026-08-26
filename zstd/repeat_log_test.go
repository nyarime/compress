package zstd

import (
	"bytes"
	"testing"
)

func repeatLogLike(n int) []byte {
	pat := []byte("Are you sure? (y/n)")
	var buf []byte
	for len(buf) < n {
		buf = append(buf, pat...)
	}
	return buf[:n]
}

func TestRepeatLogLikeCompression(t *testing.T) {
	data := repeatLogLike(512 * 1024)
	compFrame := ZstdCompress(data, 3)
	compWin := ZstdCompressWithWindow(data, 3)
	t.Logf("512KB frame=%d (%.4f) window=%d (%.4f)", len(compFrame), float64(len(compFrame))/float64(len(data)), len(compWin), float64(len(compWin))/float64(len(data)))

	if len(compWin) >= len(data)/2 {
		t.Fatalf("windowed compression ineffective: %d", len(compWin))
	}

	dec, err := ZstdDecompress(compWin)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(dec, data) {
		t.Fatal("roundtrip mismatch")
	}
}

func TestRepeatLogLike8MB(t *testing.T) {
	data := repeatLogLike(8 << 20)
	comp := ZstdCompressWithWindow(data, 3)
	ratio := float64(len(comp)) / float64(len(data))
	t.Logf("8MB window ratio=%.4f (%d bytes)", ratio, len(comp))
	if ratio > 0.01 {
		t.Fatalf("expected ratio < 1%%, got %.4f", ratio)
	}
	dec, err := ZstdDecompress(comp)
	if err != nil {
		t.Fatal(err)
}
	if !bytes.Equal(dec, data) {
		t.Fatal("roundtrip mismatch")
	}
}
