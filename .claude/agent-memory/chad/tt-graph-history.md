---
name: tt-graph-history
description: TT cutoffs broke the perpetual-check test through the root's own entry; fixes tried (no root store vs no cutoff on a repeated position), costs, and the IsDraw refactor that cost 1 ns
metadata:
  type: project
---

Found 2026-12-10 integrating the TT (feat/transposition-table): with Murphy's rules as written (cutoff when deep enough, none at clock >= 90), `5r1k/8/6Q1/8/8/3K4/1p6/q7 w` scored -645 at depth 5 instead of 0. Cause: the root position recurs at ply 4 (g6h6 h8g8 h6g6 g8h8). A root occurrence counts as game history, so that is not yet a draw, and the node took a cutoff from the root's own entry, stored in the previous iteration on a path with no repetition.

Both fixes pass depths 5-12 at nearly equal node counts (depth 12: 330k with no root store, 321k with no cutoff on a repeated position). Chosen: no cutoff when `board.Repeated()` (any earlier occurrence within reach), checked last, so it scans only when an entry would otherwise cut. It also covers game-history positions from earlier roots, which skipping the root store does not. Flagged to Murphy for sign-off.

Refactoring `repetition` into a shared `earlierOccurrence` helper (called twice) cost +1.0-1.2 ns on IsDraw's typical node (6.06 vs 7.26 ns, interleaved test binaries), even with the second scan skipped. Kept the original loop; `Repeated` calls `repetition(HistoryKeys)`, where any earlier occurrence counts as inside the tree.

Bench after the TT: 13,333,455 -> 5,103,694 nodes; the same count at 16 MB and 256 MB (depth 5 does not fill 16 MB).

**How to apply:** any new cutoff source (null move, RFP, etc.) also sees path-dependent scores. Keep the repetition check before any cutoff, and re-run the perpetual test at depths 5-12 with one Searcher. Related: [[history-ring-phase2-constraints]], [[tt-prefetch-cost]].
