// Package lzma2 implements Nyarime house raw LZMA2 streams (NYA CompressionID 6).
// Encoder design references xz/7-Zip and klauspost/compress benchmarks; implementation is in-house.
package lzma2

// DefaultDictSize matches NYA writer default (4 MiB).
const DefaultDictSize = 4 * 1024 * 1024
