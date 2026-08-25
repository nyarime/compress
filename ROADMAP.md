# compress roadmap — chase 7-Zip LZMA2 ratio

Target: **match or beat 7z `-mx9` solid LZMA2** on public corpora (Silesia,
enwik9 slices, game/firmware trees) while staying pure Go and Apache-2.0.

NYA depends on this repo (`github.com/nyarime/compress`); encoder upgrades ship
here as **v0.x** bumps without changing NYA CompressionID 6 payloads.

## Milestones

| Phase | Goal | Status |
| --- | --- | --- |
| **0** | Migrate house zstd + lzma2 from nya (v0.1.0) | Done |
| **1** | Level 8–9 optimal parse + public `bench_7z` harness | Done (optimal guarded: pick min vs greedy) |
| **2** | SIMD match extend (amd64/arm64), lazy depth tuned per level | Done |
| **3** | Solid-aware dict + rep chain polish (7z-style price model) | In progress (greedy all-rep) |
| **4** | Corpus gates: ≤7z ratio on Silesia + enwik9 @ level 9 solid | Target |

## How we measure

```bash
# In this repo
go test ./lzma2 -run TestBenchVs7z -count=1 -timeout 10m

# In nya (archive solid path)
go test -run TestCompressComparisonReport -count=1 -timeout 10m
```

Compare **compressed size % of raw** on the same corpus; 7z command baseline:

```text
7z a -mx9 -m0=lzma2 -ms=on archive.7z corpus/
```

## Known issues

- **Optimal parse** lookahead must not leave the match finder indexed past
  `enc.pos`; `rewindMatchFinder` restores before encode (fixed dickens regression).
- **Optimal vs greedy**: `lzma2CompressSegment` keeps dual-encode min-size pick
  when `OptimalParse` is set — greedy still wins on some mixed solid corpora.
- **Silesia dickens** still ~9pp behind 7z single-file LZMA2 — gap is encoder
  model quality vs xz/7z (depth/niceLen sweeps plateau); needs match-finder and
  optimal length enumeration work, not parameter tuning alone.

- On-disk NYA LZMA2 stream format unchanged (raw LZMA2, xz-compatible decode).
- Learn from 7-Zip / xz / klauspost **algorithms and benches**, not copy source.
- Ratio work lives in `lzma2/`; zstd ratio is a parallel track in `zstd/`.
