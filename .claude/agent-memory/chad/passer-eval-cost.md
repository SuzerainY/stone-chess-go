---
name: passer-eval-cost
description: Passed-pawn term cost by implementation (per-pawn mask loop 30 ns vs byte-swap White view 11 ns), bench NPS hit, and the kept-table fifty-move gap
metadata:
  type: project
---

Phase 4 passed-pawn term (feat/passed-pawns, 2026-12-10), GOAMD64=v3, BenchmarkEvaluate interleaved medians on a busy machine:
- per-pawn loop over own pawns with [colour][square] front/span masks and an `if !passes` filter: Evaluate 54 → ~85 ns, bench NPS −15%.
- byte-swap each side into White's view (bits.ReverseBytes64 selected by a colour mask), constant-shift south fills for the passer set, loop only over passers, one [64] table: 55 → 68 ns, bench NPS −7.6% (6.83 → 6.31 Mnps).
- replacing Bitboard.Shift(East/West) with constant file-mask shifts gained nothing measurable.
- passedPawnsOf is not inlined (two calls per eval); the remaining ~11 ns is fills, view flips, king squares and calls.

Fifty-move scale with a kept table: in KRK at depth 6 the warm searcher returns the clock-0 score (597) at clocks 40 and 80 while cold searches give 474 and 351, because the key leaves out the clock. Only the clock-90 distrust rule restores agreement.

**Why:** the passer term's speed cost is a big share of its SPRT; a pawn hash is the known remedy if needed.
**How to apply:** for any pawn-structure term, compute sets with fills in White's view, not per-pawn masks; measure against 54 ns. See [[eval-cost]].
