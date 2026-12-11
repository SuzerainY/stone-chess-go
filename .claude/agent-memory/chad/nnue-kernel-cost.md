---
name: nnue-kernel-cost
description: Measured scalar vs SWAR vs archsimd vs AVX2 asm for a 1024-wide int16 accumulator add-sub and SCReLU output (2026-12-10), and why archsimd trails asm
metadata:
  type: project
---

Scratch experiment 2026-12-10 (go1.27.4, GOAMD64=v3, GOEXPERIMENT=simd, 5800X, shared machine with Defender scanning; medians of 6), L1 = 1024 int16, data in L1 cache:
- add-one-sub-one (dst = src + a − s): scalar Go 790 ns, SWAR (4×int16 in uint64) 437 ns, archsimd Int16x16 49 ns, hand AVX2 asm (4× unrolled, ABI0) 27 ns.
- SCReLU output over 2×1024 (clamp 0..255, VPMULLW then VPMADDWD, int32 sum): scalar 2,770 ns, archsimd 130 ns.
- All variants bit-identical to scalar (int32 wrap is associative); fixed-size arrays and `(*[16]int16)(a[i:i+16])` in a constant stride loop compile with zero bounds checks.
- Why archsimd trails: loads fold into VPADDW/VPSUBW, but each address is a separate LEAQ (no base+index*scale+disp folding) and there is no unrolling: 12 instructions per 16 lanes vs about 5. Unrolling 4× in source made it worse (address registers spilled to the stack, nil-check TESTBs); a `[64][16]int16` chunk layout was also slower (59 ns).

**Why:** scalar Go is ~16× slower than archsimd on the accumulator, so a scalar fallback is a correctness reference, not a playing path. Asm is ~1.8× archsimd on the memory-bound kernel.
**How to apply:** plan archsimd for Phase 5 and asm only for kernels where the gap shows in a profile; re-measure on real weight rows (1.5 MB+ table, cache misses dominate). Related: [[archsimd-nnue-coverage]], [[go-compiler-hot-code]].
