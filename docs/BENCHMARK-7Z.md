# LZMA2 vs 7-Zip benchmark harness

House LZMA2 encoder comparisons against **7-Zip `-mx9` solid LZMA2** live in
`lzma2/bench_7z_test.go` and `lzma2/bench_corpus.go`. This supports
[ROADMAP.md](../ROADMAP.md) phases 1–4 (optimal parse tuning through Silesia gates).

## Prerequisites

- Go toolchain (see `go.mod`)
- `7z` on `PATH` (p7zip-full on Debian/Ubuntu)
- `curl` and `unzip` for the optional Silesia dickens slice

## Run

```bash
# All corpora (synthetic + optional Silesia slice)
go test ./lzma2 -run TestBenchVs7zCorpora -count=1 -timeout 15m -v

# Original structured-text gate (phase 1)
go test ./lzma2 -run TestBenchVs7z -count=1 -timeout 10m -v

# Skip slow benches in CI short mode
go test ./lzma2 -short ./...
```

Tests are skipped when `7z` is missing or `-short` is set. The Silesia dickens
subtest is skipped when no public mirror is reachable.

## Corpora

| Name | Description |
| --- | --- |
| `structured_text` | Tabular key/value rows (existing phase-1 gate) |
| `repeating_pattern` | Alphanumeric line repeated thousands of times |
| `pseudo_enwik` | Large wiki-like markup with repetitive article bodies |
| `mixed_json_log` | Alternating JSON lines and syslog-style text |
| `low_entropy_binary` | Sparse counters in a mostly-zero byte stream |
| `silesia_dickens_slice` | First 1 MiB of Silesia `dickens` when downloadable |

Encoder settings use **level-9 optimal parse**: 64 MiB dictionary, depth 256,
nice length 128 (`BenchLevel9Opts()`).

## Interpret results

Metrics are **compressed size as % of raw**:

```text
structured_text raw=420000 nya_lzma2=51840 (12.3%) 7z_mx9=46620 (11.1%) gap=+1.2pp
```

- **nya%** — `len(Lzma2CompressOpts(...)) / len(raw) * 100`
- **7z%** — `stat(archive.7z).Size / len(raw) * 100` (single-file solid archive)
- **gap** — `nya% - 7z%` in **percentage points** (pp). Negative means house
  LZMA2 is smaller than 7z on that corpus.

7z baseline command (same as the test):

```text
7z a -mx9 -m0=lzma2 -ms=on archive.7z corpus.bin
```

### Reading gaps

| Gap | Meaning |
| --- | --- |
| `≤ 0 pp` | House encoder matches or beats 7z on this corpus |
| `0–5 pp` | Acceptable for phase-1 structured text; tighten toward phase 4 |
| `> 5 pp` | Fails the structured-text gate in `TestBenchVs7z` |

Phase 4 target: `gap ≤ 0` on Silesia slices and enwik9-style corpora at level 9.

## Snapshot (Aug 2026, v0.2.6)

| corpus | raw | nya% | 7z% | gap |
| --- | ---: | ---: | ---: | ---: |
| structured_text | 520270 | 1.1 | 1.6 | −0.5pp |
| repeating_pattern | 252000 | 0.1 | 0.1 | −0.1pp |
| pseudo_enwik | 2430686 | 0.7 | 1.1 | −0.5pp |
| mixed_json_log | 448585 | 7.1 | 5.0 | +2.1pp |
| low_entropy_binary | 120000 | 0.2 | 0.4 | −0.1pp |
| silesia_dickens_slice | 1048576 | 38.3 | 29.6 | +8.8pp |

Regenerate: `go test ./lzma2 -run TestBenchVs7zCorpora -count=1 -timeout 15m -v`

## Silesia download

`fetchSilesiaDickensSlice()` tries direct mirrors, then downloads
[corpus-collection/silesia.zip](https://github.com/DataCompression/corpus-collection/raw/main/Silesia-Corpus/silesia.zip)
and extracts the first 1 MiB of `dickens`. The slice is cached under
`$TMPDIR/compress-bench-dickens-1m.bin` to avoid repeated large downloads.
