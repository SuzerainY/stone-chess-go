---
name: test-loops-in-poplsb-order
description: Test cases for "any/all of these pieces" loops must account for PopLSB iteration order, or a first-element-only mutant survives
metadata:
  type: project
---

Bitboard loops iterate with PopLSB, so the lowest square is tried first. A test of an "any element qualifies" loop where the qualifying element is the LSB passes even if the loop only judges the first element.

Seen on 2026-12-06 in 6b. Murphy's case `4r1k1/8/8/2PpP3/8/8/8/4K3 w - d6` has the legal capturer c5 popped before the pinned e5. A "first capturer only" mutant of `anyEPCaptureKeepsKingSafe` survived it. Only the mirror case `2r3k1/8/8/2PpP3/8/8/8/2K5 w - d6`, where the pinned pawn is the LSB, caught it.

**Why:** the iteration order is invisible in the FEN, so a case can look complete and still leave the loop untested.
**How to apply:** for any loop over a bitboard that returns early, write two cases: the deciding element at the LSB, and at a higher square. Confirm with a mutant that returns after the first iteration. The same applies to movegen and SEE later (see [[dev-machine-toolchain]] for running mutants under SAC).
