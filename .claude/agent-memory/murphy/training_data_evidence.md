---
name: training-data-evidence
description: Outside evidence behind the Phase 5 data plan, and what to check when labels, node limits or the result weight are debated
metadata:
  type: reference
---

The plan is in the roadmap (P4, Phase 5). This is the evidence behind it, read on 2026-12-09.

- **Depth of labels.** The nnue-pytorch wiki calls depth 9 "the sweet spot" and reports its best nets from 5,000 nodes a move. That is about another engine's labels: "depth 8" changes meaning with every pruning rule, so Stone uses nodes. At 100-200M positions compute doesn't bind, so test 5,000 against 20,000 nodes at equal POSITIONS.
- **The first teacher sets only the start.** Nets grown from random weights reached the top, so no work on a top-class HCE first (worth about 0-20 Elo by net 3). What does last is a false result: adjudicating by score, or positions whose score depends on the halfmove clock.
- **Result weight:** sweep 0, 0.25 and 0.5; I expect 0.25-0.4. Only results from our own games: a human's later blunder says nothing about the position.
- **Other engines' evaluations:** training on them is widely called a shortcut, and Lichess's mix several engine versions and scales.
- **First net:** about 100-200M filtered positions for 128-256 hidden units; about 1 billion for a mid-sized net.
- **Go and SIMD:** Go does not vectorise. "Scalar is fine for a small net" was C++ thinking, and I withdrew it.
- **Chess324 starts need no Chess960 code**, because king and rooks stand at home. Double Fischer Random does, and gives more variety.

- **Book margins:** the HCE spreads all 20 first moves within 50 cp at 1,000 nodes and 46 at 200,000, so a uniform pick in a cp margin gave 1.g4 as often as 1.e4 (book trial 2026-12-17). Early plies need a weighted pick and a deeper search.

Related: [[forecast-calibration]].
