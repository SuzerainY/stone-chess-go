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

**Seen 2026-12-11 (pre-fault stress, 650 self-play games):** KNNK scored +6.45 flat until the clock hit 100
(1mb game 148, White gave f8=Q for the rook to reach it) - the drawish /4 rule misses it (lead > 310); still Phase 5
known-draw work, the clock scaling only softens it. KQKR at +4.5 drawn by the 50-move rule twice (stress 466 from
80...Rxd6; 1mb 106 from 67...g1=Q, Black the queen side): conversion lead for Lichess; CCRL's TB adjudication hides it.
**Draw-scaling test rulings (2026-12-11 chain):** non-regression [-5,0] STC, LTC skipped (eval-only; risk is
conversion, not TC); conversion run BEFORE the STC as a gate: Test H all mated + a KRK/KQK slice started at
halfmove 60 (my flagged risk) mated before 100, KPK draw control never lost, #70 positions no worse than main;
KNNK/KQKR information. Profile-noise fail -> build both sides on the same committed profile, don't skip the SPRT.
**Owner rejected up to 19 h for draw scaling's [-5,0] (2026-12-11).** I recommended B: defer it (keep the branch,
test it with Phase 5 known-draws, where rule-50 scaling survives on the net output), unstack passers onto main and
run them as a gainer tonight. I agreed with the owner: my 0..+5 prior means ~half the nights end undecided, and
CCRL's 6-man TB adjudication hides most of its value. Rejected C: the multiplier touches every node with h > 0.
**Then CHANGED to yes (same day):** owner gave the PC 60 h (Fri 2026-12-11 to Mon). With machine time no longer
scarce, 19 h of draw-scaling SPRT displaces nothing; product value (honest endgame scores for Lichess, game review,
Phase 5 labels; clock-resetting progress in won endings) justifies it. Estimate unchanged 0..+5. Order: passers
first (fast gainer, small loss if it fails), draw scaling stacked on the passer tip, park if undecided by Sun eve.
