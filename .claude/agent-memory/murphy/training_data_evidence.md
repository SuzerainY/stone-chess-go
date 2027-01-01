---
name: training-data-evidence
description: Outside evidence behind the Phase 5 data plan, and what to check when labels, node limits or the result weight are debated
metadata:
  type: reference
---

The plan is in the roadmap (P4, Phase 5); evidence read 2026-12-09.

- **Depth of labels.** The nnue-pytorch wiki calls depth 9 "the sweet spot" and reports its best nets from 5,000 nodes a move. That is about another engine's labels: "depth 8" changes meaning with every pruning rule, so Stone uses nodes. At 100-200M compute doesn't bind, so test 5,000 against 20,000 nodes at equal POSITIONS.
- **The first teacher sets only the start.** Nets grown from random weights reached the top, so no work on a top-class HCE first (worth about 0-20 Elo by net 3). What does last is a false result: adjudicating by score, or positions whose score depends on the halfmove clock.
- **Result weight:** only results from our own games: a human's later blunder says nothing about the position. I expect 0.25-0.4 to win the sweep.
- **Stockfish's staged recipe (2026-12-28):** SF-d9 data, then fine-tune on Lc0 data, is one net's schedule plus a stronger outside teacher; it says nothing on wash-out. Wash-out and the loop's ceiling are separate claims. Own-data analogue: wide shallow labels, then fine-tune on deep ones; pilot on the 49M dual-labelled set.

- **No HCE book:** the HCE spreads all 20 first moves within 50 cp, and the 2026-12 trials failed my blind read (silly lines 15-16 per sample) and the ±150 reference check, which I expected to pass. Judge any book by a blind read and the reference before trusting a margin.
- **Texel pull (step 2, 2026-12-18):** held-out loss always picks pull 0, yet pull 0 gave thin squares swings of 140 cp (king EG a8 -152 beside b8 +54). The search visits far more odd positions than games do, so choose the smallest pull that passes chess checks fixed in advance (3e-9 here). But one global pull lets one thin check bind every table: from mobility on, the trapped-minor check forced 1e-6, so king safety's table could not move from my start (my "confirmed within 1 cp" was wrong) and shelter's zero-start table could not leave 0 (2026-12-21). The binding entry was knight count 1 (data -20 to -24 against my bound of -25): a cp bound on one weight is a guess, and the truth is ordinal. Put chess truth in whole-position pairs and keep per-entry checks ordinal.

- **A filter hides its positions from the net.** Net 1 scored the dead rook-pawn draws +113 to +203 (v1.0.0 +86, +236): the rule that drops them for bad labels also removed the evidence. Fix a known-bad label, don't only drop it.

Related: [[forecast-calibration]].

**Writing truth pairs (2026-12-20):** check every pair with Stockfish before sending it. My first king-attack pair (four White pieces swung at a castled king defended by Nf6) read -82 for the attacker: the defence g6 refuted it. A lone rook lift to h3 read 70 below the same rook on c1. Relocating attackers proves danger only when the defenders are away. Shelter pairs (2026-12-21) passed only with the opponent castled on the other wing and a piece on the opened file; same-wing kings turn g4 into a storm that Stockfish prefers. A trapped-knight pair (Ne1 caged by ...e4) reached 30 cp only once the trapped side lost its freeing break (no f-pawn to play f3): 22 cp, then 60. In thin endings vet at depth 20 and 26 (a half-open rook pair read 46, then -2).

**Danger table, two-stage dry run (2026-12-21, pull 1e-9):** my reasoned table held at the dense counts (pooled 8-9 fitted 42 against 41 weighted), but the fit wanted a steeper rise (U4: 3 against 10; U10: 82 against 60) and tied U5-7, so rook plus minor read as dangerous as queen plus minor. Fit the unit weights and one scale, not 21 free entries. The fitted table also drove the ...f5-refuted rook-lift pair to -29.

**Order checks only where chess is sure (2026-12-22):** my rook check open >= half-open in the EG forced pull 1e-6; the data wanted half-open EG higher (a rook on a pawn, or behind a passer).
