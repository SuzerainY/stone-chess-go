---
name: phase4-eval-exceptions
description: 2026-12-10 my specs for the two Phase 4 eval exceptions (50-move scaling, passed-pawn formula with constants), verified FENs, numbers, Elo estimates to check
metadata:
  type: project
---

Given to Angela 2026-12-10 for chad (built on feat/transposition-table).

**Scaling:** last step of Evaluate, s*(200-min(h,100))/200, Go `/`. No known-draw rules in Phase 4: PR #70 puts them
in Phase 5 (I pushed back on Angela's "plus known draws"). KBBvKN is a TB win (lead 330 > drawish 310), so the clock
fixes it. Reference does the same thing: SF `8/8/8/3k4/8/8/8/R3K3 w - - 0 1` 612 cp at clock 0, 241 at clock 60.
Risk I flagged: KRK/KQK at clock 60 (mop-up gradient halved, truncation flattens). Estimate 0..+5 nElo.

**Passer:** passed = no enemy pawn ahead on own/adjacent files AND frontmost own pawn on the file (so "stop not
attacked by enemy pawns" is vacuous). a = rel. rank - 2 (0..5), A = a(a+1)/2. MG 4A + A free; EG 10+6A + 3A free;
EG kings for a>=2: 4(a-1)(2*min(dE,5) - min(dO,5)), Chebyshev to stop. Free = stop empty and not adjacent to enemy K.
Estimate +30..+70 nElo STC.

**Verified FENs (SF d22):** `7k/8/4P3/8/8/8/8/K7 w` mate 12 (term EG 112) vs `5k2/...` draw (34);
`7k/8/4P3/3K4/8/8/8/8 w` mate 8 (148); `8/8/P7/8/3k4/8/8/K7 w` +7.40 (112) vs `1k6/8/P7/8/8/8/8/K7 w` draw (34) -
whole eval today puts the draw 50 higher; after the term the win leads by ~28 only (rule of the square is the
follow-up). Trap I hit: `8/1k6/P7/...` w is illegal (a6 pawn checks b7).

**How to apply:** when the SPRTs report, record whether the estimates held; if the passer fails [0,10], first
variant is EG-only. Related: [[tt-rules-phase4]], [[conversion-and-gauntlet]], [[regression-suite-sourcing]].
