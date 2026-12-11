---
name: regression-suite-facts
description: Regression suite (cmd/regression) run cost, determinism, baselines 13/38 pre-TT and 9/38 with the TT
metadata:
  type: project
---

The suite's 38 entries at `go nodes 5000000` take 28 s for a default (GOAMD64 v1, PGO) build on the 5800X: about 0.7 s per entry. Baseline on main 35e2304: 13/38, and every played move was identical to murphy's vetting run on 0bb21f4, so the run is reproducible across commits that keep the bench count (2026-12-10).

**Why it is deterministic today:** main has no TT, history or killers, and `ucinewgame` only resets the position. Every search starts cold, so entry order does not matter.

**How to apply:** when the TT (or any table that persists between searches) lands, `ucinewgame` must clear it, with a test in uci; otherwise suite results depend on entry order and on the previous entry. Check this in the TT PR's review. Entry 38's result (Kd4 at clock 93) depends on whether murphy's am list should include Kd4; that was still open with Angela on 2026-12-10.

On the TT branch merged with main (bench 5,103,694) the suite scores 9/38, and the fifty-move draw scaling (bench 5,075,709) plays every entry identically: still 9/38 (2026-12-10). The TT made the score drop from 13 to 9, so compare suite results only against a base with the same TT.

At `go depth 7` main (no TT) and the TT build give the same score and move on 37 of 38 entries (kkf49hBT 41 differs by 7 cp), so the 13 → 9 drop is search depth, not a TT bug. At 5M nodes the TT build reaches depth 6–17 (median 7). The passed-pawn term (bench 4,995,204) scores 14/38. cmd/regression prints no depth; a throwaway driver on internal/uciclient (built from an uncommitted cmd/ dir, then deleted) gives depth and score per entry.
