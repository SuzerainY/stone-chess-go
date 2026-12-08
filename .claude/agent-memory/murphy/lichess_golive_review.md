---
name: lichess-golive-review
description: Review of Stone's first 19 Lichess games (2026-12-07, all wins vs two ~1620-1720 humans) - near-losses with FENs, Black opening weakness, lag numbers, go-live criteria status, strength estimate revised to 1950-2200
metadata:
  type: project
---

Reviewed 2026-12-07 with Stockfish (1.5M nodes/ply, deep checks at 15M multipv 3). Games referred to by ID only.
Scripts were in the session scratchpad (python-chess venv), not kept.

**Result:** 19-0, 10 mates + 9 resignations, no flags/crashes/disconnects. Longest game 55 moves; Stone's lowest
clock 53 s, so the depth-1 low-clock zone was never reached. Zero bot opponents. 4 games at 0 increment.

**Lag measured** (clock drop minus search time, 546 moves): median 147 ms, p90 377, p99 ~420, max 663 ms.
Above the 300 ms Move Overhead on ~5% of moves; harmless while the clock is high.

**Stone was lost three times and survived on opponent errors (test positions, SF deep):**
- kkf49hBT 21.a4?? (Stone W, +4.7 -> -6, then mated-in-3 on board at move 24-26; best 21.Kb2):
  `r4rk1/1pp3p1/1p1q3p/1P1pN3/3PnPb1/P2QB3/2P1P3/2KR1B1R w - - 2 21`. Opened the a-file at its own O-O-O king;
  Stone eval +3.35 at d7. King safety + horizon.
- 1BtPfTHE 16...Nd3+?! 17...Nxb2?? (Stone B, ~0 -> -7.6; best 16...Nxf3):
  `r1bq1rk1/ppp4p/4p3/3pn3/8/2P2N1P/PP1B1KP1/R2Q1R2 b - - 0 16`. Pawn grab with exposed king; Stone thought +1.8.
- K1FNDmgZ 13...d4? (Stone B, -1.6 -> +3 White pov; best 13...f5):
  `r1bqkb1r/5n1p/p3pp2/2ppP1p1/8/1P2QN1P/P1P2PPB/RN3RK1 b kq - 1 13`. Owner missed 16.Qc6+ Bd7 17.Qb6 (+4.1),
  threw it with 24.Qe5 (queen trade). Stone's eval stayed ~+0.35 White the whole time: did not see the danger.
- Minor: 0f71xn1G 10.Nd5? (+0.75 -> -1.05, refuted by 10...Be6) `rnbr2k1/1pp1ppbp/p5p1/4P3/2B3n1/2N2N2/PPP2PPP/R1B2RK1 w - - 0 10`.

**Opening pattern:** as Black vs 1.e4 Stone always plays 1...Nc6; after 2.d4 d5 3.e5 its ...f6/...Nh6 plans cost
~1 pawn. Worse by 1.5-3.6 out of the opening in 5 of 10 Black games. As White (1.Nc3) never worse than -0.9.

**Endgames/draw rules:** conversions clean (ACPL low, mates delivered, repetition flirt in K1FNDmgZ 36-38 then
deviated correctly when ahead). No KPK, no 50-move, no tight ending was tested.

**Strength:** 19/19 vs ~1645 gives a 95% lower bound of ~+300 (about 1950 Lichess), one opponent, correlated.
Owner's impression 1800-1900; my prior 2000-2300. Revised estimate: 1950-2200 Lichess blitz vs humans, low
confidence. Capped mean ACPL 36.

**Cliff call (same day):** with Move Overhead 300 ms, a 0-increment budget hits the 1 ms floor below ~9-15 s
(Chad's sim shows no flags with real lags). My call: not a go-live blocker; matchmaking offers increment-only
controls (3+2, 5+3, 10+5); fix early in Phase 4 via SPRT (e.g. floor rem/(2k)); cost est. 50-150 Elo in 3+0 bot
games that reach the zone. Next step became 3 bot games at 3+2 + 1 at 5+0.

**Bot games (2026-12-08 UTC), 0/4, all mated, all clean:** Stone's eval stayed within +-0.7 while SF went to +-3..7.
- 4AduRuHN (B, 3+2): 4...Qe4+?! 5...Nb4? knight trapped by c3 (Stone saw it only at 8...Nf6). Best 4...Bg4:
  `r1b1kbnr/ppp1pppp/2n5/3q4/3P4/5N2/PPP2PPP/RNBQKB1R b KQkq - 1 4`.
- NYLleS2Q (B, 3+2, Benoni): 7...Qe7? then 10...O-O-O into Nb5/e5. Best 7...Bg4:
  `rn1qkb1r/pp3ppp/3p1n2/2pP1b2/4P3/2N2N2/PP3PPP/R1BQKB1R b KQkq - 0 7`.
- VdyWZGBI (W, 3+2): SF had Stone +2.7 at move 17 (Stone thought -0.2); 22.Nxb7? traded the c5 knight for the bad
  b7 bishop (best 22.h3) `4r1k1/1b2rpbp/p1p1p1p1/q1NpP3/2PP3Q/1P3N2/P5PP/R3R1K1 w - - 9 22`; own g4-g5/h4 made the
  ...h6 lever; 56.Rg2? after 55...h6 lost (best 56.Qc2) `1r4k1/5pb1/2p1p1pp/p1PpP1P1/Pr1P3P/1P1R1Nq1/Q2R4/7K w - - 0 56`.
  No threefold was ever available to Stone; the opponent deviated (46...Qf4+, 52...Qg4+). Stone dodged twofolds at
  39/42 at +0.36/+0.42 (scores draw 0, no contempt needed).
- O0Uppxjn (W, 5+0, Fruit): 31.e5? fixed pawns on its bishop's colour, gave d5 to knights (best 31.Ke2)
  `8/1pp2kp1/2nnppr1/p6r/P2PPP1P/7R/1P1N1B2/3R1K2 w - - 1 31`; lost N-vs-bad-B ending at move 86, clock 21.8 s.
Pattern: HCE blind to king safety, trapped pieces, bad bishop/locked structure; depth 6-8 at 3+2. Phase 4 depth
for the tactical ones, Phase 5 NNUE for judgement. My CCRL Blitz guess for v0.1: 1600-1900 (estimate).

**Matchmaking calls (approved 2026-12-08):** rated 3+2/5+3/10+5, fixed band 1500-2000 -> move to own rating +-250
after ~20 rated games. Outgoing rematch cap not enforceable in lichess-bot a31b965: accepted; patch only if day-1
games show >~10% same-colour duplicates. Incoming 0-inc from bots accepted (cliff can't flag); pull the Phase 4
time fix earlier if many bot 3+0 games reach the 1 ms zone.

**Why:** baseline before matchmaking. **How to apply:** add the FENs above to a Phase 4 tactical/king-safety
regression set; expect positional misjudgments (K1FNDmgZ) to need Phase 5 NNUE, not HCE tweaks. Related:
[[lichess-first-games]], [[lichess-bot-config-review]], [[first-search-evidence-review]].
