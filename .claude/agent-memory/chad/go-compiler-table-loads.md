---
name: go-compiler-table-loads
description: Go 1.27 does not fold package-level var table entries to immediates even with a constant index; seen in chess Bitboard.Shift
metadata:
  type: project
---

go1.27.4: `Bitboard.Shift(d)` reads `shifts[d]` from a package-level var array. With a constant `d` the call inlines and the bounds check goes away, but the rotation and mask are still loaded from memory: two MOVQ from `shifts+off(SB)`, then ANDQ and ROLQ by CL. A variable `d` adds a bounds check. Checked with `-gcflags=-S` and `-d=ssa/check_bce/debug=1` on 2026-12-06.

**Why:** Go treats a var array as mutable, so it never folds the entries to constants. Only `const` expressions fold.
**How to apply:** if movegen profiles show Shift matters, fold the direction parameters into constant expressions of `d` (for example rotation bytes packed into an untyped const and a mask built from per-edge bit flags), so that an inlined constant `d` compiles to an immediate AND and ROL. Benchmark against the table version first. Colour-indexed directions are variables anyway.
