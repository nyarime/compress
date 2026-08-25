package lzma2

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

// BenchCorpus is a named input for 7-Zip comparison benchmarks.
type BenchCorpus struct {
	Name string
	Data func() []byte
}

// BenchLevel9Opts returns encoder settings for ROADMAP phase-1 level-9 optimal parse.
func BenchLevel9Opts() Lzma2Options {
	return Lzma2Options{
		DictSize:     64 << 20,
		Depth:        256,
		NiceLen:      128,
		OptimalParse: true,
	}
}

// BenchCorpora returns synthetic corpora used by TestBenchVs7zCorpora.
func BenchCorpora() []BenchCorpus {
	return []BenchCorpus{
		{Name: "structured_text", Data: func() []byte { return benchStructuredCorpus(6000) }},
		{Name: "repeating_pattern", Data: benchRepeatingPattern},
		{Name: "pseudo_enwik", Data: benchPseudoEnwik},
		{Name: "mixed_json_log", Data: benchMixedJSONLog},
		{Name: "low_entropy_binary", Data: benchLowEntropyBinary},
	}
}

func benchStructuredCorpus(rows int) []byte {
	var b bytes.Buffer
	for i := 0; i < rows; i++ {
		fmt.Fprintf(&b, "row=%d name=item-%d payload=%s ok=true\n", i, i%97, bytes.Repeat([]byte("x"), 48))
	}
	return b.Bytes()
}

func benchRepeatingPattern() []byte {
	unit := []byte("ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789abcdefghijklmnopqrstuvwxyz\n")
	return bytes.Repeat(unit, 4000)
}

func benchPseudoEnwik() []byte {
	var b bytes.Buffer
	article := "The quick brown fox jumps over the lazy dog. " +
		"In mathematics, a function is a relation between a set of inputs and a set of permissible outputs. " +
		"Compression algorithms exploit redundancy in natural language and structured markup. "
	for i := 0; i < 8000; i++ {
		fmt.Fprintf(&b, "<page id=%d title=\"Topic_%d\">\n", i, i%500)
		b.WriteString(article)
		fmt.Fprintf(&b, "[[Category:Benchmark]] [[ref:%d]] </page>\n", i%137)
	}
	return b.Bytes()
}

func benchMixedJSONLog() []byte {
	var b bytes.Buffer
	for i := 0; i < 5000; i++ {
		if i%3 == 0 {
			rec := map[string]any{
				"ts":   fmt.Sprintf("2024-06-%02dT12:%02d:%02dZ", (i%28)+1, i%60, i%60),
				"lvl":  []string{"info", "warn", "error"}[i%3],
				"svc":  fmt.Sprintf("svc-%d", i%17),
				"msg":  "request handled",
				"code": 200 + (i % 5),
				"ms":   i % 400,
			}
			enc, _ := json.Marshal(rec)
			b.Write(enc)
			b.WriteByte('\n')
		} else {
			fmt.Fprintf(&b, "%s %s component=%s user=u%d action=%s duration_ms=%d\n",
				fmt.Sprintf("2024-06-%02dT12:%02d:%02dZ", (i%28)+1, i%60, i%60),
				[]string{"INFO", "WARN", "ERROR"}[i%3],
				fmt.Sprintf("worker-%d", i%11),
				i%1000,
				[]string{"login", "fetch", "write", "sync"}[i%4],
				i%500,
			)
		}
	}
	return b.Bytes()
}

func benchLowEntropyBinary() []byte {
	const size = 120_000
	out := make([]byte, size)
	for i := range out {
		switch {
		case i%4096 < 32:
			out[i] = byte(i >> 4)
		case i%97 == 0:
			out[i] = 0xFF
		default:
			out[i] = 0
		}
	}
	return out
}

const silesiaDickensSliceSize = 1 << 20 // 1 MiB slice for CI-friendly benches

// silesiaDickensMirrorURLs lists public mirrors tried before falling back to silesia.zip.
var silesiaDickensMirrorURLs = []string{
	"https://sun.aei.polsl.pl/~sdeor/silesia/dickens",
	"https://raw.githubusercontent.com/DataCompression/corpus-collection/main/Silesia-Corpus/dickens",
}

const silesiaZipURL = "https://github.com/DataCompression/corpus-collection/raw/main/Silesia-Corpus/silesia.zip"

// fetchSilesiaDickensSlice downloads up to silesiaDickensSliceSize bytes of the Silesia
// dickens file. It caches the slice under the system temp directory. Returns an error
// when network or extraction fails (callers should t.Skip).
func fetchSilesiaDickensSlice() ([]byte, error) {
	cache := filepath.Join(os.TempDir(), "compress-bench-dickens-1m.bin")
	if b, err := os.ReadFile(cache); err == nil && len(b) > 0 {
		return b, nil
	}

	for _, url := range silesiaDickensMirrorURLs {
		if b, err := curlBytes(url, silesiaDickensSliceSize); err == nil && len(b) >= 64<<10 {
			_ = os.WriteFile(cache, b, 0o644)
			return b, nil
		}
	}

	zipPath := filepath.Join(os.TempDir(), "compress-bench-silesia.zip")
	if err := curlToFile(silesiaZipURL, zipPath); err != nil {
		return nil, err
	}
	out, err := exec.Command("unzip", "-p", zipPath, "dickens").Output()
	if err != nil {
		return nil, err
	}
	if len(out) > silesiaDickensSliceSize {
		out = out[:silesiaDickensSliceSize]
	}
	if len(out) < 64<<10 {
		return nil, fmt.Errorf("dickens slice too small: %d bytes", len(out))
	}
	_ = os.WriteFile(cache, out, 0o644)
	return out, nil
}

func curlBytes(url string, max int) ([]byte, error) {
	end := max - 1
	if end < 0 {
		end = 0
	}
	out, err := exec.Command("curl", "-fsSL", "--max-time", "120", "-r", fmt.Sprintf("0-%d", end), url).Output()
	if err != nil {
		return nil, err
	}
	return out, nil
}

func curlToFile(url, dest string) error {
	return exec.Command("curl", "-fsSL", "--max-time", "300", "-o", dest, url).Run()
}
