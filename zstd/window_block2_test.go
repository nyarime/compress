package zstd

import (
	"bytes"
	"testing"
)

// TestWindowedMultiBlockAPI verifies large repeating inputs compress through the
// public API (512KB independent blocks inside one frame).
func TestWindowedMultiBlockAPI(t *testing.T) {
	data := repeatLogLike(1024 * 1024)
	comp := ZstdCompressWithWindow(data, 3)
	ratio := float64(len(comp)) / float64(len(data))
	t.Logf("1MB ratio=%.6f (%d bytes)", ratio, len(comp))
	if ratio > 0.01 {
		t.Fatalf("expected strong compression, got ratio %.4f", ratio)
	}
	dec, err := ZstdDecompress(comp)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(dec, data) {
		t.Fatal("roundtrip mismatch")
	}
}
