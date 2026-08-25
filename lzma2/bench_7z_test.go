package lzma2

import (
	"bytes"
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
	require7z(t)

	data := benchStructuredCorpus(6000)
	nyaPct, sevenPct := benchVs7z(t, "structured_text", data)
	if nyaPct > sevenPct+5 {
		t.Fatalf("LZMA2 worse than 7z+5pp on structured corpus: nya %.1f%% vs 7z %.1f%%", nyaPct, sevenPct)
	}
}

func TestBenchVs7zBinary(t *testing.T) {
	if testing.Short() {
		t.Skip("short mode")
	}
	require7z(t)

	data := bytes.Repeat([]byte{0x00, 0x01, 0x02, 0x03, 0xCC, 0xE8, 0xFF}, 80000)
	benchVs7z(t, "randomish_binary", data)
}

// TestBenchVs7zCorpora runs each ROADMAP phase-1 corpus against 7z -mx9 and logs
// compressed-size gap in percentage points. Optional Silesia dickens slice is
// included when a public mirror is reachable.
func TestBenchVs7zCorpora(t *testing.T) {
	if testing.Short() {
		t.Skip("short mode")
	}
	require7z(t)

	t.Log("corpus            raw        nya%     7z%      gap(pp)")
	t.Log("-------------------------------------------------------")
	for _, c := range BenchCorpora() {
		t.Run(c.Name, func(t *testing.T) {
			data := c.Data()
			nyaPct, sevenPct := benchVs7z(t, c.Name, data)
			gap := nyaPct - sevenPct
			t.Logf("%-16s %8d %8.1f %8.1f %+8.1f", c.Name, len(data), nyaPct, sevenPct, gap)
		})
	}

	t.Run("silesia_dickens_slice", func(t *testing.T) {
		data, err := fetchSilesiaDickensSlice()
		if err != nil {
			t.Skipf("silesia dickens unavailable: %v", err)
		}
		nyaPct, sevenPct := benchVs7z(t, "silesia_dickens_slice", data)
		gap := nyaPct - sevenPct
		t.Logf("%-16s %8d %8.1f %8.1f %+8.1f", "silesia_dickens_slice", len(data), nyaPct, sevenPct, gap)
	})
}

func require7z(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("7z"); err != nil {
		t.Skip("7z not installed")
	}
}

func benchVs7z(t *testing.T, name string, data []byte) (nyaPct, sevenPct float64) {
	t.Helper()

	dir := t.TempDir()
	src := filepath.Join(dir, name+".bin")
	if err := os.WriteFile(src, data, 0o644); err != nil {
		t.Fatal(err)
	}

	comp, err := Lzma2CompressOpts(data, BenchLevel9Opts())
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

	nyaPct = float64(len(comp)) / float64(len(data)) * 100
	sevenPct = float64(fi.Size()) / float64(len(data)) * 100
	t.Logf("%s raw=%d nya_lzma2=%d (%.1f%%) 7z_mx9=%d (%.1f%%) gap=%+.1fpp",
		name, len(data), len(comp), nyaPct, fi.Size(), sevenPct, nyaPct-sevenPct)
	return nyaPct, sevenPct
}

func TestBenchCorpusSizes(t *testing.T) {
	for _, c := range BenchCorpora() {
		data := c.Data()
		if len(data) < 1024 {
			t.Fatalf("%s too small: %d", c.Name, len(data))
		}
		t.Logf("%s: %d bytes", c.Name, len(data))
	}
}
