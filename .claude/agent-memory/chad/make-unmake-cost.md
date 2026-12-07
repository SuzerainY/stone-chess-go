---
name: make-unmake-cost
description: Measured make/unmake vs copy-make, Position copy cost, and why padding Zobrist piece rows to 256 was rejected (PR 7, 2026-12-06)
metadata:
  type: project
---

Measured on 2026-12-06 (PR 7, Ryzen 7 5800X, GOAMD64=v3). Medians of 5 runs over every legal move of Murphy's 23 perft positions:
- make + unmake: 17.9 ns/move. A later run gave 17.1.
- copy-make without the ring (all fields except the ring copied, then Make): 20.1 ns/move, 12% slower.
- copy-make of the full Position (2256 B including the 2 KB key ring): 48.8 ns/move.
- a bare Position copy: about 30 ns. Undo is 16 B.

Padding the Zobrist piece-key rows from 64 to 256 entries: 17.66 against 17.11 ns/move, slightly slower, and the bounds-check count in makemove.go stayed at 29. The remaining checks are on the Piece index into the 13-entry arrays and on the Square index into `board` and the castling tables, so padding the key rows removes nothing that matters. Rejected.

**Why:** the key ring inside Position rules out copy-make. Bounds checks in Make are not where the time goes at about 17 ns/move.
**How to apply:** don't revisit copy-make unless the ring moves out of Position. To remove bounds checks in Make, measure padding `board` to `[256]Piece` (Position +192 B) together with the Square tables, and only after a profile shows Make is hot. See [[go-compiler-table-loads]].

Clock saturation (fix/saturate-move-clocks, 2026-12-06, same machine, alternating prebuilt test binaries, medians of 5): make+unmake went from 17.23 to 18.51 ns/move. Perft NPS over the fast set did not change (118.2 vs 118.3 Mnps), because bulk counting never makes the leaves. Isolating variants: the extra `fullmove` field in Undo alone cost about 0.8 ns, and the two branchless saturating adds alone about 0.6 ns. The asm shows the adds are about 7 ALU ops. The cost is Undo being built field by field on the stack (one MOVB/MOVW per field) and passed as one register per field.

**How to apply:** packing Undo as {ringKey, one uint64 of the small state} is the candidate to win this back. Measure it after the PR 12 baseline, not before. A make/unmake microbenchmark move does not show in perft NPS, so judge make/unmake changes on BenchmarkMakeUnmake or a leaf-making perft.
