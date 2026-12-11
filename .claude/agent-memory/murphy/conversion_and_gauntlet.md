---
name: conversion-and-gauntlet
description: 2026-12-07 TB-verified conversion test FENs (R+3P v R, KPK opposition pair, Lucena, Q v B, Q v R) and the owner-approved first gauntlet set with CCRL Blitz anchors
metadata:
  type: project
---

**Conversion test (proposed for Phase 4/5, after halfmove scaling).** Verified with the Lichess online tablebase
(DTZ/DTM in plies), 2026-12-07:
- `8/6k1/7r/5p2/5p2/3K3p/7R/8 w - - 0 70` Black wins, DTZ 2 (stress game 235 of v0.1.0, drawn by 50-move rule).
- `8/8/8/4k3/8/4K3/4P3/8 b - - 0 1` White wins, DTM 40. Control: same with `w` to move is a DRAW (must never lose).
- `1K1k4/1P6/8/8/8/8/r7/2R5 w - - 0 1` Lucena, win DTZ 15 (Rd1+, bridge).
- `8/8/3k4/8/2b5/8/5K2/7Q w - - 0 1` Q v B, win DTZ 19.
- `8/8/8/8/3k4/8/2r5/4K2Q w - - 0 1` Q v R, win DTZ 41 (stretch, tracked only).
Measure: win within 50-move rule, max halfmove clock, plies between zeroing moves; bar 95% on the first four.
Pitfall I hit: hand-made Q FENs easily give "opposite check" or a rook skewer; always TB-check them.

**Gauntlet first set (owner approved, files in a gauntlet folder outside the repo, see engines.md there):**
Rustic Alpha 3.0.0 1793, Halogen 3.0 1991, MinimalChess 0.5 2212, Halogen 6 2410, Leorik 2.1 2568 (CCRL Blitz,
list of 2026-12-05). Spare: Rustic Alpha 1 (1550) / 2 (1720) in the same zip. Next for late Phase 4: Zahak 5.0 2726.
Stash has the ideal version ladder but no binaries. My pre-gauntlet guess for v0.1.0: 1600-1900 CCRL Blitz.

**Why:** baseline to check my strength guess and the conversion weakness against measurement.
**How to apply:** when the first gauntlet result arrives, record how far off my guess was. Related:
[[gauntlet-protocol]], [[release-v010-review]], [[first-search-evidence-review]], [[review-process-judgments]].
