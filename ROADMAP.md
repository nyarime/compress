# compress roadmap — chase 7-Zip LZMA2 ratio

Target: **match or beat 7z `-mx9` solid LZMA2** on public corpora (Silesia,
enwik9 slices, game/firmware trees) while staying pure Go and Apache-2.0.

NYA depends on this repo (`github.com/nyarime/compress`); encoder upgrades ship
here as **v0.x** bumps without changing NYA CompressionID 6 payloads.

## Milestones

| Phase | Goal | Status |
| --- | --- | --- |
| **0** | Migrate house zstd + lzma2 from nya (v0.1.0) | Done |
| **1** | Level 8–9 optimal parse + public `bench_7z` harness | Done |
| **2** | SIMD match extend (amd64/arm64), lazy depth tuned per level | Done |
| **3** | BT4 navigation, length price tables, rep chain, JSON/log cut-offs | **In progress** (v0.2.3–v0.2.6) |
| **4** | Corpus gates: ≤7z ratio on Silesia + enwik9 @ level 9 solid | Target |

## Releases (LZMA2 track)

| Tag | Notes |
| --- | --- |
| v0.2.3 | Dual-encode optimal/greedy min-size guard |
| v0.2.4 | Cached length prices for optimal DP |
| v0.2.5 | BT4 left/right tree navigation; optimal all-rep scan |
| v0.2.6 | `candidateMatchLengths` for JSON/log optimal (17–80 B band) |

## How we measure

```bash
# In this repo
go test ./lzma2 -run TestBenchVs7zCorpora -count=1 -timeout 15m -v

# In nya (archive solid path)
go test -run TestSolidArchiveVs7z -count=1 -timeout 10m -v
```

Compare **compressed size % of raw** on the same corpus; 7z command baseline:

```text
7z a -mx9 -m0=lzma2 -ms=on archive.7z corpus/
```

### Current gaps (level-9 optimal + dual-encode, Aug 2026)

| Corpus | nya% | 7z% | gap |
| --- | ---: | ---: | ---: |
| structured_text | 1.1 | 1.6 | −0.5pp |
| pseudo_enwik | 0.7 | 1.1 | −0.5pp |
| mixed_json_log | 7.1 | 5.0 | **+2.1pp** |
| silesia_dickens 1 MiB | 38.3 | 29.6 | **+8.8pp** |

## Known issues

- **Optimal parse** lookahead must not leave the match finder indexed past
  `enc.pos`; `rewindMatchFinder` restores before encode (fixed dickens regression).
- **Optimal vs greedy**: `lzma2CompressSegment` keeps dual-encode min-size pick
  when `OptimalParse` is set — greedy still wins on some mixed solid corpora.
- **Full length enumeration** in optimal DP without a better price model regresses
  dickens (~39.6%) — do not merge naive “enumerate every length” patches.
- **Silesia dickens** still ~8.8pp behind 7z single-file LZMA2 — needs match-finder
  quality (more BT4 candidates after niceLen, distance-aware frontier), not
  parameter sweeps alone.
- **mixed_json_log** +2.1pp — needs optimal path selection beyond dense cut-offs.

- On-disk NYA LZMA2 stream format unchanged (raw LZMA2, xz-compatible decode).
- Learn from 7-Zip / xz / klauspost **algorithms and benches**, not copy source.
- Ratio work lives in `lzma2/`; zstd ratio is a parallel track in `zstd/`.
