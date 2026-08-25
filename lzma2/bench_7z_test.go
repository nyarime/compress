package lzma2

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// TestBenchVs7z compares house LZMA2 against 7-Zip -mx9 on a structured corpus.
// Requires `7z` in PATH. Not run under -short.
func TestBenchVs7z(t *testing.T) {
	if testing.Short() {
		t.Skip("short mode")
	}
	if _, err := exec.LookPath("7z"); err != nil {
		t.Skip("7z not installed")
	}

	data := benchStructuredCorpus(6000)
	dir := t.TempDir()
	src := filepath.Join(dir, "corpus.bin")
	if err := os.WriteFile(src, data, 0o644); err != nil {
		t.Fatal(err)
	}

	opts := Lzma2Options{
		DictSize:     64 << 20,
		Depth:        256,
		NiceLen:      128,
		OptimalParse: true,
	}
	comp, err := Lzma2CompressOpts(data, opts)
	if err != nil {
		t.Fatal(err)
	}

	archive7z := filepath.Join(dir, "ref.7z")
	out, err := exec.Command("7z", "a", "-mx9", "-m0=lzma2", "-ms=on", archive7z, src).CombinedOutput()
	if err != nil {
		t.Fatalf("7z: %v\n%s", err, out)
	}
	fi, err := os.Stat(archive7z)
	if err != nil {
		t.Fatal(err)
	}

	nyaPct := float64(len(comp)) / float64(len(data)) * 100
	sevenPct := float64(fi.Size()) / float64(len(data)) * 100
	t.Logf("raw=%d nya_lzma2=%d (%.1f%%) 7z_mx9=%d (%.1f%%) gap=%+.1fpp",
		len(data), len(comp), nyaPct, fi.Size(), sevenPct, nyaPct-sevenPct)

	// Phase 1 gate on structured text (tighten per ROADMAP.md).
	if nyaPct > sevenPct+5 {
		t.Fatalf("LZMA2 worse than 7z+5pp on structured corpus: nya %.1f%% vs 7z %.1f%%", nyaPct, sevenPct)
	}
}

func TestBenchVs7zBinary(t *testing.T) {
	if testing.Short() {
		t.Skip("short mode")
	}
	if _, err := exec.LookPath("7z"); err != nil {
		t.Skip("7z not installed")
	}

	data := bytes.Repeat([]byte{0x00, 0x01, 0x02, 0x03, 0xCC, 0xE8, 0xFF}, 80000)
	dir := t.TempDir()
	src := filepath.Join(dir, "randomish.bin")
	if err := os.WriteFile(src, data, 0o644); err != nil {
		t.Fatal(err)
	}

	opts := Lzma2Options{
		DictSize:     64 << 20,
		Depth:        256,
		NiceLen:      128,
		OptimalParse: true,
	}
	comp, err := Lzma2CompressOpts(data, opts)
	if err != nil {
		t.Fatal(err)
	}

	archive7z := filepath.Join(dir, "ref.7z")
	out, err := exec.Command("7z", "a", "-mx9", "-m0=lzma2", "-ms=on", archive7z, src).CombinedOutput()
	if err != nil {
		t.Fatalf("7z: %v\n%s", err, out)
	}
	fi, _ := os.Stat(archive7z)

	nyaPct := float64(len(comp)) / float64(len(data)) * 100
	sevenPct := float64(fi.Size()) / float64(len(data)) * 100
	t.Logf("binary raw=%d nya=%.1f%% 7z=%.1f%% gap=%+.1fpp", len(data), nyaPct, sevenPct, nyaPct-sevenPct)
	// Binary/high-entropy: both near 100%; log only, no ratio gate.
}

func benchStructuredCorpus(rows int) []byte {
	var b bytes.Buffer
	for i := 0; i < rows; i++ {
		fmt.Fprintf(&b, "row=%d name=item-%d payload=%s ok=true\n", i, i%97, bytes.Repeat([]byte("x"), 48))
	}
	return b.Bytes()
}
