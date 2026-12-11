---
name: review-batch1
description: First real gamereview batch (2026-12-09, 103 games incl. 24 casual, SF 1M/10M nodes) - flag rates baseline, asymmetric-recheck bug I found, rounding/searchmoves-cap rulings, which flags were real, roadmap calls
metadata:
  type: project
---

Batch at cadd813, 5228 Stone moves: mistake 169 (3.23/100), blunder 70 (1.34/100), reversed 25, demoted 5,
eval_blindness 71 runs. Baseline for later batches (same oracle settings only; day-1 used 150k nodes, not comparable).

**Bug I found in the recheck:** rechecks only lowered classifications. 21 mistakes had a 10M-node loss >= 20
(e.g. QV5nJz0w ply 46: 16.5 -> 41.2; O0Uppxjn 83: 11.2 -> 33.6) and stayed mistakes, while 5 blunders were demoted.
Ruled: the recheck value governs in both directions (blunders ~86, not 70). Residual bias: only 1M losses >= 10 are
rechecked, so near-misses below 10 are never upgraded (minor; optional recheck from 7).

**Rulings:** thresholds apply to the value rounded to the printed 1 decimal (judged = shown). Played-move
searchmoves recheck: `go depth D nodes 20M searchmoves m`; a capped search is "not comparable": keep the 1M class,
no reversal/demotion/upgrade, count capped rows in the summary; revisit if > 5% of rechecks.

**Real patterns:** long eval_blindness runs are true: kfRGChxU 127 (KBB v KN cursed win, Stone +390), 4dgMgvZb 159
(wrong-coloured bishop + h-pawn, Stone +555). The 1.e4 Nc6 ... 4.Nf3 Qe4+ hole now 4 games. NOT a hole: the -78 at
ply 6 cluster (1...Nc6 3.e5 e6; Benoni 3.d5 e6) is ordinary shallow-SF dislike of playable defences; don't chase it.

**Roadmap calls (2026-12-09):** 50-move eval scaling = explicit Phase 4 item (cheap, also fixes no-progress, must be
in before NNUE labelling); wrong-bishop/known-draw scale rules = explicit item in the Phase 5 Texel HCE, before
labelling (Stone labels would teach the net +555 on a dead draw; P7 Syzygy only helps once in TB range); openings:
no new item (P7 book), keep the book off, add the Qe4+ FEN to the regression suite, re-check after Phase 4.

**Follow-up rulings 2026-12-09:** reversed moves are not in the 169 (164 + 5 demoted); recheck from 7 (Angela).
A move whose 10M scores are both beyond +-400 (same side) becomes `reversed` (decided by the better measurement).
Cap trigger: my 5% was a guess; accept capped rows up to 15%; above that raise the cap once to 50M, then accept.
50-move scaling is a declared exception to the "eval unchanged until Phase 5" rule, evidenced as a fix
(non-regression SPRT + conversion FENs), since self-play gainer SPRTs barely see it. Known-draw scale rules extend
the existing scale.go rule into a table, before labelling.
**Batch 2 (b6767d7, 2026-12-09):** 399 rechecks, 49 capped (12.3%), blunder 85, mistake 196, reversed 17.
Measured direction: in 35 of 49 capped rows the deeper (capped) loss exceeded the 1M loss; deeper search mostly
finds refutations, so a shallower played-move search UNDERSTATES the loss. Ruled: a capped recheck may upgrade
(mistake->blunder, band->mistake) at the plain thresholds, never demote or reverse. That gives ~92 blunders. 11 capped
rows show played depth = line-1 depth (the reported depth is probably the unfinished iteration): note it in the
package doc, no column. Not merge-blocking: follow-up PR. Re-judged run 2: 92 blunders, 190 mistakes. I agreed chad's addition:
a capped row decided at 10M changes nothing. zQb9OC5Y ply 8 is the Qe4+ hole again (5th game, halfmove 0 by
transposition); its capped 21.2 matches my 50M 22.0, a check that the capped-upgrade rule reads true.

**Regression candidates (keep here until the suite exists):** `r1b1kbnr/ppp1pppp/2n5/3q4/3P4/5N2/PPP2PPP/RNBQKB1R
b KQkq - 1 4` am Qe4+ (5M: Qe4+ -250, e5 -24; 4...Bg4 is main-line theory, so NOT a bm position: I proposed `am`
entries: avoided move >= 15 win% worse than best at a deep run). Verified 2026-12-09, SF19 1 thread 256 MB, 50M nodes multipv 3 (depth 34): e5 -17, Bg4
-28, Nf6 -69; Qe4+ alone (searchmoves, 50M, d34) -278. Win% (Lichess model) 48.4 vs 26.4 = 22.0 loss: meets am >= 15.

**How to apply:** compare next batch rates to these; check the recheck fix landed (upgrades appear).
Related: [[rated-day1-check]], [[review-process-judgments]], [[conversion-and-gauntlet]].
