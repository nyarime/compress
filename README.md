# nyarime/compress

[![Go Reference](https://pkg.go.dev/badge/github.com/nyarime/compress.svg)](https://pkg.go.dev/github.com/nyarime/compress)

Pure Go **house** compression codecs for the Nyarime stack. **Apache-2.0**
(same family as [GoFEC](https://github.com/nyarime/GoFEC)).

[简体中文](README_zh.md)

## Philosophy

**In-house first.** We study [klauspost/compress](https://github.com/klauspost/compress),
libzstd, xz/7-Zip, and public corpora — then implement and tune our own encoders.
This is not a long-term wrapper around klauspost.

| Package | Role |
| --- | --- |
| `zstd/` | RFC 8878 house encoder/decoder (NYA CompressionID 1–5) |
| `lzma2/` | Raw LZMA2 streams + XZ/LZMA decode helpers (CompressionID 6) |

[NYA](https://github.com/nyarime/nya) (GPL-3.0) links this library for archive payloads.

## Status

**v0.1.0** — codecs migrated from `github.com/nyarime/nya`; NYA uses `require github.com/nyarime/compress`.

## Related

- [GoFEC](https://github.com/nyarime/GoFEC) — FEC (Apache-2.0)
- [NYA](https://github.com/nyarime/nya) — archive + CLI
