---
name: archsimd-nnue-coverage
description: Which NNUE AVX2 instructions go1.27.4 simd/archsimd exposes (pmaddwd, pmaddubsw yes; packs, VNNI no), read from source 2026-12-09
metadata:
  type: reference
---

Read from `C:\Program Files\Go\src\simd\archsimd` (go1.27.4) on 2026-12-09. The package needs the `goexperiment.simd` build tag and is still "not subject to the Go 1 compatibility promise". The API changed between 1.26 and 1.27.
- **Present, as intrinsics:** VPMADDWD (`Int16x16.DotProductPairs` → Int32x8), VPMADDUBSW (`Uint8x32.DotProductPairsSaturated(Int8x32)` → Int16x16), VPADDW/VPSUBW, VPMULLW, VPMAXSW/VPMINSW (clamp), VPSRAW, VPHADDD. That covers the accumulator update and a single-layer SCReLU or CReLU output.
- **Absent:** VPACKSSWB/VPACKUSWB (int16→int8 pack) and VPDPBUSD (VNNI). Without them a multi-layer quantised net (int8 L1, sparse input) needs emulation or a Go assembly kernel. Zen 3 (5800X) has no VNNI anyway; the Zen 4 mini PC has AVX-512 VNNI.

**How to apply:** for an NNUE design, plan archsimd for the accumulator and output, and Go assembly behind a build tag for the int8 L1 if the net goes multi-layer. Re-read the package on each Go upgrade. See [[eval-cost]].

Recheck 2026-12-10: AVX-512 int16→int8 narrowing exists (`Int16x16.SaturateToInt8` = VPMOVSWB, unsigned VPMOVUSWB), so the Zen 4 box can pack; AVX2 VPACKSSWB/VPACKUSWB still absent, VPACKSSDW/VPACKUSDW present. VNNI: CPU detection only (`X86.AVX512VNNI()`, `AVXVNNI()`), no VPDPBUSD op. Go 1.27 also adds a portable, size-agnostic `simd` package (Int16s Add/Sub/Min/Max/Mul; `ToArch()` for the rest). Slice loads (`LoadInt16x16(s)`) carry a length check; array-pointer loads from fixed arrays don't. Measured costs: [[nnue-kernel-cost]].
