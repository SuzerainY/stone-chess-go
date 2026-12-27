---
name: reviewing-games
description: Bars, baselines and traps for a game-review batch or for adding a regression-suite entry
metadata:
  type: reference
---

The checks and thresholds are in `internal/gamereview/doc.go`; the suite's format is in `internal/regression/doc.go`.

**Bars for a new suite entry**
- `bm`: the played move loses at least 10 win% and the best is at least 10 clear of the second. `am`: it loses at least 15. If the gap to the second is within 2 of 10, enter it as `am`.
- Reference settings: 1 thread, 256 MB, MultiPV 4, 20M nodes; 50M when the loss is within 2 of a bar. At most 2 entries per game. Skip positions in check with one reply.
- Seven men or fewer: use the tablebase at the real halfmove clock, and list every move that throws the result. Lichess's "syzygy-win" means the clock could spoil it: walk the tree until a reply is a plain win or loss.

**Baseline rates** (v0.1.0, over 5,000 Stone moves; only comparable with the same reference settings): about 3.7 mistakes and 1.6-1.8 blunders per 100 Stone moves. 12% of rechecks hit the cap, and in most of those the deeper look raised the loss.

**Count in the next review (agreed 2026-12-16)**
- Two types, each with its cost in points: (a) drawn endings Stone lost by a wrong move; (b) dead draws it scored as winning. Type b costs half a point only if Stone chose the draw over a win, and nothing once the position is dead.
- Why: the owner kept the rook-pawn draw rule out of play, and the notes had cases but no rates. The count decides whether holding draws deserves work of its own.
- Before calling a type (a) case a weakness, try the current build: the suite's three (`FaZvvqGu` 81, `zOrSYRDd` 99, `mSJnpWOo` 148) were all solved by 2026-12-16.

**Traps**
- Live games never measure a change: 50 games give about ±100 Elo.
- A queen move or a pawn push that "loses" may be search, not evaluation. Fdt245ll 28...d2 looked like a passed-pawn error, but the pawn had been caging White's king.
- Stone's evaluation in lichess-bot's PGNs is from White's side.
- Don't call something a bot-config fault from the API's game counts; check `git log` first.
- Name games by ID only.

**Lag:** the charge per move is bimodal, about 150 ms three times in four and about 380 ms otherwise, with a 99th percentile near 415 ms. README says when to change `Move Overhead`. Occasional excesses at a high clock are harmless.

**lichess-bot:** its own `move_overhead` is taken off the reported clock on every move, not added up. `go_commands.movetime` caps every move, so it cannot be used to shorten the fixed 10-second first move.

Related: [[stone-weaknesses]], [[positions-outside-the-suites]].
- **Never name a loss's cause without the reference engine.** My engine-free review of 14 losses (2026-12-21) put the error on the pawn push in 13 of 15 positions; Stockfish found the pushes sound and the losing moves later.
