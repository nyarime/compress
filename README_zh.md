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

**v0.1.0** — 从 `nya` 根包迁出 codec；NYA 已 `require github.com/nyarime/compress`。
