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
| **3** | BT4 navigation, length prices, rep chain, JSON/log cut-offs | Done |
| **4** | Corpus gates: ≤7z ratio on Silesia + enwik9 @ level 9 | **Near target** (v0.2.7) |

## Releases (LZMA2 track)

| Tag | Notes |
| --- | --- |
| v0.2.7 | **Hash-chain overlay optimal** — dickens +0.6pp, mixed_json beats 7z |
| v0.2.6 | JSON/log dense optimal cut-offs |
| v0.2.5 | BT4 tree navigation; optimal all-rep scan |
| v0.2.4 | Cached length prices for optimal DP |
| v0.2.3 | Dual-encode optimal/greedy min-size guard |

## How we measure

```bash
go test ./lzma2 -run TestBenchVs7zCorpora -count=1 -timeout 15m -v
go test -run TestSolidArchiveVs7z -count=1 -timeout 10m -v  # in nya
```

### Current gaps (level-9 optimal + dual-encode, v0.2.7)

| Corpus | nya% | 7z% | gap |
| --- | ---: | ---: | ---: |
| structured_text | 0.9 | 1.6 | **−0.7pp** |
| pseudo_enwik | 0.7 | 1.1 | **−0.5pp** |
| mixed_json_log | 4.8 | 5.0 | **−0.1pp** |
| silesia_dickens 1 MiB | 30.2 | 29.6 | **+0.6pp** |

## Known issues

- **Greedy path** still uses BT4; optimal path uses hash chain + overlay.
- Full-file Silesia dickens / enwik9 solid gates still to run in CI.
- On-disk NYA LZMA2 stream format unchanged (raw LZMA2, xz-compatible decode).
