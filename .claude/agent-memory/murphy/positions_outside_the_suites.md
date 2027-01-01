---
name: positions-outside-the-suites
description: Positions that exposed Stone's weaknesses and are in no test or suite; use them to check search, null-move and endgame changes
metadata:
  type: reference
---

"Ref" is a deep reference-engine search, "TB" the tablebase. Check any hand-made position for legality first: I have produced opposite checks and hanging queens.

**Threats and king attacks seen late (search rows)**
- g6: `r1kq1br1/1bp2Q2/p1p2P1p/3p1pB1/8/2N5/PPP2PPP/3R1RK1 b - - 0 18`. Rxg5? loses to Rfe1 and Re8. The null move delayed seeing it from d5 to d10.
- game 41: `r4rk1/ppb2ppp/3q1n2/3b4/2PNp3/5P2/PP2B1PP/R1BQ1RK1 w - - 1 18`. 18.cxd5?? Qxh2+ mates.
- game 231: `1r3r1k/p6p/1q1pNnpb/4p3/2Q1B3/3NP1P1/PP5P/R3K2R w KQ - 5 21`. 21.Bf3? Qxe3+.
- game 76: `3Q4/6r1/5kp1/2N5/8/6PP/5P1K/1qq5 b - - 3 45`. Kf7? or Kf5? lets an extra queen walk into a perpetual; Re7 wins (ref +6.5).
- `7k/4Npbp/Q2P2pq/3Pp3/P3B3/7b/1r4PK/5R2 w - - 6 38`. Kg3?? loses, Kg1 is 0.00 (ref).
- WAC.001 `2rr3k/pp3pp1/1nnqbN1p/3pN3/2pP4/2P3Q1/PPB4P/R4RK1 w - - 0 1`: Qg6 mates in 2, found only at depth 11 (816k nodes), exactly the 2N+7 RFP bound; without LMR depth 8 (08949bc).
- CPW .001 rook ending at 08949bc: all on, Rf1 from d17, no mate in 30M (d44 +259); null off, mate in 10 at d19 (3.3M); LMP off, no mate. LMP off found it at 891a5ee (d19) but not since 83ba33f: the null move hides it. Roadmap P4 calls it a "pawn ending" and says either rule alone finds it: both wrong at 08949bc.
- Not checked by the ref: `8/1r4kp/pq6/4QpP1/1P2p2P/K3P3/1R6/2qb1R2 b - - 7 52`. Two queens up, Stone dodged a perpetual and was mated.

**Zugzwang (CPW null-move set; .001 is in the roadmap)**
- .002 `1q1k4/2Rr4/8/2Q3K1/8/8/8/8 w - - 0 1` Kh6
- .003 `7k/5K2/5P1p/3p4/6P1/3p4/8/8 w - - 0 1` g5
- .005 `8/8/1p1r1k2/p1pPN1p1/P3KnP1/1P6/8/3R4 b - - 0 1` Nxd5

**Conversion (TB)**
- `8/6k1/7r/5p2/5p2/3K3p/7R/8 w - - 0 70` Black wins. Stone shuffled into a 50-move draw at +4.
- `8/8/8/4k3/8/4K3/4P3/8 b - - 0 1` White wins; the same with White to move is a draw (control: never lose it).
- `1K1k4/1P6/8/8/8/8/r7/2R5 w - - 0 1` Lucena, DTZ 15.
- `8/8/3k4/8/2b5/8/5K2/7Q w - - 0 1` Q v B, DTZ 19.
- `8/8/8/8/3k4/8/2r5/4K2Q w - - 0 1` Q v R, DTZ 41 (a stretch). Stone has drawn won Q v R by the 50-move rule three times.
- `8/8/1KB5/5p2/4k3/5N2/8/8 b - - 8 77` B+N v P (v2.0.0, unmated at +6.3; TB not checked).
- `8/3k4/3b4/8/8/8/2Q4p/7K w - - 45 119` Q v B+P, a 50-move draw at +4; ref +7.7, TB not checked.

**Dead draws Stone overrates (Phase 5 draw knowledge)**
- `7k/7P/8/4K3/8/3B4/8/8 w - - 9 113` wrong bishop, scored +6.37 for 100 moves.
- `8/6k1/8/6PR/6PK/8/2r5/8 w - - 0 65` rook and doubled g-pawns, scored +3.
- `8/8/8/5p2/3K2kP/4R2r/8/8 b - - 0 59`: Rxe3 trades into a drawn pawn ending at +2.9; Rxh4 wins (ref +4.5). Depth only makes Stone surer, so this is evaluation, not search.
- KNNK scores +6.45: the drawish scale misses it, because the lead is above its limit.

**Passed pawns (ref)**
- `8/8/P7/8/3k4/8/8/K7 w - - 0 1` wins and `1k6/8/P7/8/8/8/8/K7 w - - 0 1` draws, yet the evaluation separates them by only about 28. The rule of the square is the follow-up.

**Evaluation audit (outposts, mobility)**
- `1rb1q1k1/2p3bp/p1p1n2r/N2pN1p1/1B1P1p2/P1PQ2P1/1P3P1P/3RR1K1 b - - 4 24`: Bxe5 and Qh5 +57 (ref 50M); v0.3.0 played Rb6 (-92) and rated Bxe5 2 cp apart. Check each eval step.

Related: [[stone-weaknesses]], [[search-pruning-lessons]].
- Perpetual saves, only move a quiet check (reference engine 0 vs -490 or worse): `8/1p2k3/p1P1p1p1/5pPn/5P2/2PQBq2/8/4R1K1 b - - 0 40` Qg3+; `8/2R4N/4k3/1r4pp/1P1pp1P1/2R4P/3n2r1/4K3 w - - 0 60` Nf8+; `r1b2k2/pp1p4/3p1p2/q7/4Q2N/8/PP3PPP/n5K1 w - - 18 28` Ng6+ (all quiet checks incl. Nh8+; main and step 9 both miss it at 10M: a quiet-checks-in-quiescence test).
- KQKR, WDL won, v2.0.0 drew by 50 moves (bot game, measure only): `8/8/3Q4/2r5/8/2k5/4K3/8 b - - 0 80`
