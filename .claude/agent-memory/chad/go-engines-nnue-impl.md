---
name: go-engines-nnue-impl
description: How Zahak and Counter implemented NNUE inference in Go (float32 nets, asm kernels, -B), read from GitHub 2026-12-10
metadata:
  type: reference
---

Read 2026-12-10 from GitHub master branches:
- **Zahak** (amanjpro/zahak): float32 net; `engine/nnue_instructions_amd64.s` generated from `clib/avx.c` (C compiled to Go asm), called with `unsafe.Pointer` args; pure-Go fallback behind `!amd64`; builds with `-gcflags "-B"` (all bounds checks off); `prefetcher_amd64.s` PREFETCHNTA stub.
- **Counter** (ChizhovVadim/CounterGo, `pkg/evalnn`): float32 768→512→1; hand-written AVX, AVX-512 and arm64 asm (dot product with 4 FMA accumulators, addScaled, relu) in `internal/simd`, Go fallback for other arches; plain `go build`.
- Neither quantises to int16/int8, so an int16 accumulator gets twice their lanes per vector.
- No reliable published NPS comparison against C++ engines found.

**How to apply:** precedent that Go top engines needed asm for NNUE; Stone's rules forbid `-B` and `unsafe` is unused so far. Related: [[nnue-kernel-cost]].
