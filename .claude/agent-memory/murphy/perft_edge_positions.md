---
name: perft-edge-positions
description: Hand-derived perft edge positions (double check, ep evasion, ep with pinned capturer, double push blocking check, pinned promotion capture, castling past attacked b1, 218-move position), all verified by Stockfish 19
metadata:
  type: project
---

Hand-derived for the Phase 1 perft suite, confirmed by Stockfish 19 `go perft`. First two on 2026-12-06 (PR 7 era), the rest for the PR 8 movegen review the same day.

- Double check + king x-ray: `k7/8/8/8/8/3n4/8/r3K2R w K - 0 1`, d1 = 2 (Kf1 illegal: rook ray continues through e1), d5 = 228142.
- Ep answers check: `8/8/8/2k5/3Pp3/8/8/4K3 b - d3 0 1`, d1 = 9 (8 if ep is ANDed with checkMask), d6 = 111840.
- Double push blocks a rank check: `8/8/8/8/r6K/8/4P3/k7 w - - 0 1`, d1 = 5, d5 = 52446. Catches checkMask applied to the single-push set before the double push.
- Two ep capturers, one pinned on a file: `3k4/8/8/8/3pPp2/8/8/3RK3 b - e3 0 1`, d1 = 8, d5 = 64706.
- Ep capturer pinned on the capture diagonal (ep legal, push illegal): `8/8/8/6k1/4Pp2/8/8/2B1K3 b - e3 0 1`, d1 = 7, d5 = 35652.
- Two capturers, diagonal-pinned one illegal: `8/8/5B2/8/3pPp2/2k5/8/7K b - e3 0 1`, d1 = 9, d5 = 87885.
- Pinned pawn promotes by capturing the pinner: `4k2b/6P1/8/8/8/8/8/K7 w - - 0 1`, d1 = 7, d5 = 31810.
- O-O-O with b1 attacked is legal: `1r2k3/8/8/8/8/8/8/R3K2R w KQ - 0 1`, d1 = 26, d4 = 142850.
- 218-move position: `R6R/3Q4/1Q4Q1/4Q3/2Q4Q/Q4Q2/pp1Q4/kBNN1KB1 w - - 0 1`, d1 218, d2 99, d3 19073, d4 85043.
- Stalemate `7k/5Q2/6K1/8/8/8/8/8 b - - 0 1` and mate `7k/6Q1/6K1/8/8/8/8/8 b - - 0 1`: d1 = 0.

The Sedlak/TalkChess 14-position suite counts in perftFENs all matched Stockfish at their published depths.

Insight: with legal-only ep (see [[ep-hashing-rule]]), p.ep is set only if some capture is legal, so the generator's per-capturer ep test is exercised only by two-capturer positions where one is illegal. Those must be in the suite explicitly.

Insight (PR 8a review, 2026-12-06): an ep capture can never answer a double check, even in a FEN-only position. It removes one checker (the pushed pawn) and blocks at most one ray at the ep square. No line from d5/f5 (the squares a pawn on e4 checks) passes through e3, and one square cannot block two rays. A double push also cannot give double check: no line from d5/f5 passes through e2. So the "check mask = 0 in double check" design needs no early return, and ep may skip the masks safely because it runs its own full king test. Random playouts produced only ~158 ep moves in 95k positions, so the explicit ep FENs above carry the ep coverage.

PR 8b review (2026-12-06): all 38 counts in perft_test.go matched this list, CPW and Sedlak tables, and Stockfish spot-checks. The deep set (~1.45B nodes) passed locally in 9.8 s without -race, so it is cheap enough to run in CI. Watch that a CI step actually sets STONE_PERFT_DEEP=1; at 8b none did.

**Why:** these target bugs the standard suites cover only indirectly.
**How to apply:** if Stone fails one, the generator is wrong, not the count.
