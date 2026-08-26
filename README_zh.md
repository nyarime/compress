# nyarime/compress

Nyarime 栈的纯 Go **自研**压缩组件库。**Apache-2.0**（与 [GoFEC](https://github.com/nyarime/GoFEC) 同级）。

[English](README.md)

## 定位

**自研为主。** 学习 [klauspost/compress](https://github.com/klauspost/compress)、libzstd、xz/7-Zip
的算法与测试方法，实现并持续打磨 **自家** zstd / LZMA2，而不是长期绑死 klauspost。

| 包 | 作用 |
| --- | --- |
| `zstd/` | RFC 8878 自研编解码（NYA CompressionID 1–5） |
| `lzma2/` | raw LZMA2 + XZ/LZMA 解压辅助（CompressionID 6） |

[NYA](https://github.com/nyarime/nya)（GPL-3.0）通过 `go get` 依赖本库。

## 状态

**v0.2.6** — LZMA2 level-9 optimal parse + 7-Zip 对比测试。

近期 LZMA2 进展（v0.2.3–v0.2.6）：

| 版本 | 要点 |
| --- | --- |
| **v0.2.3** | dual-encode：level 9 同时跑 greedy + optimal，取更小输出 |
| **v0.2.4** | optimal DP 长度价格缓存表 |
| **v0.2.5** | BT4 树遍历修复；optimal 对四个 rep 槽估价 |
| **v0.2.6** | JSON/log 语料 optimal 密集长度切分（17–80 字节带） |

### Level-9 vs 7-Zip `-mx9`（2026-08）

`go test ./lzma2 -run TestBenchVs7zCorpora -count=1 -timeout 15m`。详见 [docs/BENCHMARK-7Z.md](docs/BENCHMARK-7Z.md)。

| 语料 | nya% | 7z% | gap |
| --- | ---: | ---: | ---: |
| structured_text | 1.1 | 1.6 | **−0.5pp** |
| pseudo_enwik | 0.7 | 1.1 | **−0.5pp** |
| mixed_json_log | 7.1 | 5.0 | +2.1pp |
| silesia_dickens（1 MiB） | 38.3 | 29.6 | +8.8pp |

负 gap 表示本库 LZMA2 小于 7z。Phase-4 目标见 [ROADMAP.md](ROADMAP.md)。

## 快速开始

```bash
go get github.com/nyarime/compress@v0.2.6
```

## 相关

- [GoFEC](https://github.com/nyarime/GoFEC) — FEC
- [NYA](https://github.com/nyarime/nya) — 归档 + CLI
- [ROADMAP.md](ROADMAP.md) — 比率里程碑
- [docs/BENCHMARK-7Z.md](docs/BENCHMARK-7Z.md) — 7z 对比测试
