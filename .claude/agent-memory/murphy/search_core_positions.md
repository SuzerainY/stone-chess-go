---
name: search-core-positions
description: Phase 2 PR 5 (search core, no qsearch) test-position review 2026-12-06 - verdicts on Chad's 10 rows, 8 extra rows I verified on Stone and SF, depth rules without qsearch
metadata:
  type: project
---

Depth rule with no qsearch (leaf = static eval, mate only seen at a node with depth >= 1): mate in N needs depth 2N;
being mated in N needs 2N+1; stalemate after own move needs depth 2; a mate the opponent gives after our move needs 3.

Chad's 10 rows (feat/search-core 57051a5) all held: legal, chess-correct, pass. Facts found:
- Mated-in-1 `k7/8/1K6/8/8/8/8/7R b` has ONE legal move (a8b8): tests the score, not move choice.
- Perpetual `5r1k/8/6Q1/8/8/3K4/1p6/q7 w`: replies forced (Kg8, Kh8, SF perft 1), but SF19 shows g6h5 ALSO draws
  (a longer king-walk perpetual). Stone: d4 best g6h5 -645, d5-d7 g6h6 0. Its depth-4 < 0 assertion is what pins the
  root convention (return to the root at ply 4 is not a draw).
- Threefold row: f8e8 is a true third occurrence (start, after move 4, after move 8); counts via earlier==2, so it
  does not exercise the root convention at all.

Extra rows I proposed, each run on Stone (scratch copy) and the chess fact checked with SF:
- Twofold only: `4k3/8/8/8/8/8/8/3QK3 w - - 0 1` + `d1d2 e8f8 d2d1`, d2: f8e7 -1061 (f8e8 is NOT 0). Pins convention.
- Winner avoids threefold: `4k3/8/8/8/3Q4/8/8/4K3 b - - 0 1` + `e8f8 d4d2 f8e8 d2d4 e8f8 d4d2 f8e8`, d1: d2d5 1073;
  same with only `e8f8 d4d2 f8e8` -> d2d4 (d2d4/d2d5 tie at 1073, d2d4 first). Depth 1 is the discriminating depth.
- Stalemate trap: `7k/7p/7P/6r1/8/8/2K5/6Q1 w - - 0 1` d1 g1g5 (stalemates), d2-4 g1d4 ~+505; SF g1d4 +20.
- Back-rank avoid: `1r4k1/5ppp/8/8/8/8/1N3PPP/4R1K1 b - - 0 1` d1,d2 b8b2 (then e1e8#), d3 f7f5, d4 g7g5.
- Fifty reset: `4k3/8/8/8/8/8/4P3/R3K3 w - - 99 80` d1-3 e2e4 ~+750. Mate on 100th ply: back-rank FEN at 99 80,
  d2 a1a8 31999. Root at clock 100 (`R3K3`) d2 scores exactly 0.
- Quiet mate in 2 `3k4/8/4K3/8/8/8/8/7R w` d3 h1h7 683, d4 h1c1 31997. Underpromotion `6bn/5Ppk/6pp/8/8/8/8/K7 w`
  d1 f7g8q, d2 f7f8n 31999. Mate-in-1 stays 31999 at d2-5; mated-in-1 stays -31998 at d3-6.

**Why:** a verified position set for search-semantics regressions before qsearch and pruning land.
**How to apply:** when qsearch arrives (PR 6?) the depth numbers above shift (mate in N at 2N-1); re-derive, do not
copy. Related: [[draw-test-positions]], [[mate-suite-positions]], [[phase2-design-judgments]].
