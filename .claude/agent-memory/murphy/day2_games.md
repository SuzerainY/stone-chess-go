---
name: day2-games
description: 2026-12-09 day-2 Lichess batch (40 PGNs, v0.1.0) first look from PGNs alone - results by band, loss mechanisms (passed pawns, king safety, horizon tactics), known-weakness recurrence, 1.Nc3-only as White
metadata:
  type: project
---

40 PGNs (mtime after 2026-12-09 06:00 local; UTC 00:21 12-09 to 23:56): 37 rated (20/37), 2 casual, 1 aborted at
ply 0 (eIfNViYo, Stone Black, opponent never moved). +19 =4 -16 over 39. Blitz 14/25, rapid 7/14. White 14.5/25,
Black 6.5/14. Ratings flat: blitz 1847 -> 1847, rapid 2036 -> 2036. Vs opp - Stone: < -150 12.5/14, -150..+50 7/13,
+50..+200 1.5/9, > +200 0/3. No time losses, lowest clock 19 s. Stone's PGN evals are White-POV (lichess-bot).

**Loss mechanisms (PGN + Stone's own evals; no engine):**
- Passed pawns: opponent passers promoted in FaZvvqGu (Stone +1.40 into a pawn ending, outside a-passer lost it),
  ueo5meoY, PVuuF9ds, 66lS36kG; 5HZu0hzO R+N v B+a/c pawns at +3.5 vs a 1632 bot, gave the rook, insufficient draw.
  Stone's HCE has no passed-pawn term (eval pkg: material, PST, pair, mop-up, scale, tempo).
- King safety: Stone's king in the centre with queens on (tP5Mga2I K e3, vgbiDB0m K d3) and pawn storms vs its
  castled king (fgUPn4bY, YOc2GOBL). No king-safety term.
- Horizon tactics: one-move collapses of >= 3 pawns in Stone's own eval in 5 of 20 non-wins (vgbiDB0m 84,
  EE80sB7e 62, tP5Mga2I 52, YOc2GOBL 51, fgUPn4bY 49).
- Openings: Stone plays 1.Nc3 in 25/25 White games (deterministic); 1.Nc3 d5 2.d4 Nf6 3.e3 in 6 games. 4...Qe4+
  line twice more (nn7XGq8V loss, C8q75t3s draw).
- Known weaknesses: no fifty-move or no-progress draws, no wrong-bishop ending today.

**How to apply:** check against chad's real-run-3 flags; record which of these the oracle confirms.
Related: [[review-batch1]], [[rated-day1-check]].

**Oracle check (chad's real-run-3, db445c7):** blunder 2.29/100 (2.05 without zOrSYRDd's 6 pawn-ending
blunders), mistake 3.76. Confirmed all three causes: king safety = own-king pawn pushes (VmTYyfR3 22...g5,
PhzWaXVp 15...h5, 66lS36kG 18...f5, ZA9gElg9 14.g5); passers both ways = PST rank bonus pushes pawns that fall
(Fdt245ll 28...d2 +6.3 -> 0, zOrSYRDd a6/c5) and underrates the opponent's (FaZvvqGu 41.a5, 5HZu0hzO 53.Ne4 at
+4.8, best Kf3 to catch the pawns); pawn endings also need depth (TT). Horizon: BAMIH0nk 30.c5 +5.68 -> -0.63,
5tq8rjIU 26.Rxe4, PVnRfmUr 22.e4. Unfinished iterations 11.7% of think time; YOc2GOBL ply 10 burned 52 of 55 s.
My calls: passed-pawn term as a 2nd Phase 4 exception (+40-80 est., formula values, gainer SPRT); king safety stays
Phase 5; name the "no unfinishable iteration" rule in Phase 4 time management, after TT.
**Correction 2026-12-09 (SF 5M check):** Fdt245ll 28...d2 is NOT a passer-term case. Best 28...Nf4 +6.82 /
h6 +6.62; d2 = 0.00 because the d3 pawn caged White's Kf1 (it covered e2): after d2, Ke2 frees the king and wins
the pawn. Neither "stop square not attacked" variant fixes it; it is search/dynamics. Dropped it as evidence.
Final passer spec: rank bonus, larger when stop square empty and not attacked by enemy king or pawns, adjusted by
both kings' distances to the stop square; formula values; lands with the 50-move scaling right after the TT, before
other search features. Time predictor: agreed (node ratio of last two iterations, extra start condition); note
partial iterations are discarded today, so skipping them costs nothing until Phase 4 uses partial results.
