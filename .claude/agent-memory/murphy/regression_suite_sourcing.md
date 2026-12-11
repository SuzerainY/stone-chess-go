---
name: regression-suite-sourcing
description: 2026-12-10 regression suite batch 1 - vetting bars and reference settings, 38 entries' baseline (13/38 at 5M nodes on 0bb21f4), what was rejected, CPU-load rule
metadata:
  type: project
---

Batch 1 (2026-12-10): 38 entries (37 Lichess, 1 stress), drafted in a session scratchpad file. If it's lost, rebuild
from gamereview batch on lichess-bot/stone-chess/games (143 games then) with the rules below.

**Bars I used:** bm = played loses >= 10 win% AND best >= 10 clear of 2nd; am = played loses >= 15; gap within 2 of
10 -> enter as am; loss within 2 of a bar -> 50M recheck. Reference: 1 thread, 256 MB, MultiPV 4, 20M nodes, played
move via searchmoves if not in top 4. TB (<= 7 men): Lichess online TB with the halfmove clock; am lists ALL
result-throwing moves. Max 2 per game.

**Baseline:** main 0bb21f4 (no TT) at go nodes 5M: 13/38. By tag, tactics 1/13 and passers 0/4 are the
weakest, the openings 4/6 the strongest. The Qe4+ hole (5+ games) is already avoided at 5M nodes: the hole shows only
under game conditions. Expect the TT to lift tactics and passer races, and the passer term to lift the passers.

**TB rounding method (settled #38 the same day):** the Lichess TB's "syzygy-win/loss" means DTZ rounding could flip it at
that clock. Resolve it by walking the tree with the API at the real clocks: the defender's moves, then any attacker reply whose
category is a plain "loss" (certain). For #38, Kd4 at clock 93 is a certain win (only 1.Rd1+ Kc3 2.Rc1+ Kb2 stays
uncertain-labelled, and it resolves). So Kd4 counts as solved and the baseline stays 13/38.

**Rejected:** NYLleS2Q 7...Qe7 (14.2 win%, my 2026-12-08 "best 7...Bg4" note was right on the move, but the loss is
under am). Fdt245ll 28...d2 is valid am (43.1) though not a passer-term case (see [[day2-games]]).

**Load rule (Angela, 2026-12-10):** the owner uses this PC; keep reference-engine analysis to <= 4 threads in total,
and leave no engine running when a night gauntlet is due (its idle check refuses to start). I had run 12 jobs: wrong.

**How to apply:** compare solve rates after the TT, the passer term and the first net; a drop in a tag is a lead,
never a gate. Related: [[review-batch1]], [[tt-rules-phase4]], [[lichess-golive-review]].

**TT drop 13 -> 9/38 was depth, not a bug (checked 2026-12-10):** the 6 lost entries, main vs TT build at EQUAL fixed
depth (7, 8 for Fdt245ll): same move and identical score in all 6 (4AduRuHN 8: main plays Qe4+ already at d6). The
TT build reaches 1-2 plies deeper at 5M nodes (d7-8 = Stone's game depth) and so replays the game's own errors;
main's 13/38 included accidental "solves" from being too shallow (d5-6). Selection bias: entries are game-depth
mistakes. Lesson: read suite changes next to the depth reached, and compare builds at equal depth before suspecting
a bug. 6 lost / 2 gained is a sign-test p ~ 0.29 anyway.
