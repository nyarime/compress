package lzma2

import (
	"bytes"
	"io"
	"testing"
)

func TestGreedyLazy2StepRoundtrip(t *testing.T) {
	data := bytes.Repeat([]byte("abc"), 1000)
	opts := Lzma2Options{DictSize: 1 << 20, Depth: 128, NiceLen: 64}
	comp, err := Lzma2CompressOpts(data, opts)
	if err != nil {
		t.Fatal(err)
	}
	dec, err := io.ReadAll(newLzma2Reader(bytes.NewReader(comp), 1<<22))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(dec, data) {
		t.Fatalf("roundtrip mismatch")
	}
}

func TestGreedyLazy2StepRatio(t *testing.T) {
	if testing.Short() {
		t.Skip("short mode")
	}
	data := benchStructuredCorpus(6000)
	opts := Lzma2Options{DictSize: 64 << 20, Depth: 128, NiceLen: 128}
	comp, err := Lzma2CompressOpts(data, opts)
	if err != nil {
		t.Fatal(err)
	}
	pct := float64(len(comp)) / float64(len(data)) * 100
	t.Logf("greedy depth=128: %d bytes (%.2f%%)", len(comp), pct)
	// Must not regress vs 1-step baseline (~5802 bytes on this corpus).
	if len(comp) > 5850 {
		t.Fatalf("greedy 2-step lazy regressed: %d bytes", len(comp))
	}
}
