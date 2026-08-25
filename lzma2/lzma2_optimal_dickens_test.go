package lzma2

import (
	"os"
	"testing"
)

func TestOptimalBeatsGreedyOnDickensSlice(t *testing.T) {
	if testing.Short() {
		t.Skip("short mode")
	}
	data, err := fetchSilesiaDickensSlice()
	if err != nil {
		t.Skip(err)
	}
	greedy := Lzma2Options{DictSize: 64 << 20, Depth: 256, NiceLen: 128, OptimalParse: false}
	optimal := greedy
	optimal.OptimalParse = true
	g, err := Lzma2CompressOpts(data, greedy)
	if err != nil {
		t.Fatal(err)
	}
	o, err := Lzma2CompressOpts(data, optimal)
	if err != nil {
		t.Fatal(err)
	}
	if len(o) > len(g) {
		t.Fatalf("optimal %d should be <= greedy %d on dickens slice", len(o), len(g))
	}
	t.Logf("dickens slice greedy=%d optimal=%d (%.1f%% / %.1f%%)",
		len(g), len(o), pct(len(g), len(data)), pct(len(o), len(data)))
}

func pct(comp, raw int) float64 {
	return float64(comp) / float64(raw) * 100
}
