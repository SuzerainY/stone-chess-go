---
name: stone-weaknesses
description: How Stone loses and throws wins, with causes and the phase that should fix each; read before setting priorities or reviewing games
metadata:
  type: project
---

From Lichess games, stress runs and gauntlets up to v0.2.0. Recheck against the current build before quoting.

- **King safety** is the commonest cause in losses that isn't plain depth: its own king left in the centre with queens on, and pawns pushed in front of its castled king (...g5, ...h5, ...f5). Evaluation work, Phase 5. Stone's score often stays near 0 until the mate is visible.
- **Passed pawns, both ways.** The Phase 4 term helped, but races are still misjudged by a tempo.
- **Won endings not won:** no progress until the 50-move rule, wrong-bishop rook pawns, trades into drawn pawn endings. Depth alone doesn't cure the last two. CCRL's tablebase adjudication hides much of this; on Lichess it costs points.
- **Locked structures:** bad bishops and trapped pieces go unseen (games K1FNDmgZ, O0Uppxjn). Expect the net to fix these, not HCE tweaks.
- **Openings:** Stone plays 1.Nc3 every time as White and 1...Nc6 against 1.e4, with no book. The ...Qe4+ hole after 1.e4 Nc6 2.d4 d5 3.exd5 Qxd5 4.Nf3 is in the regression suite. At v0.1.0 its Black games stood about 0.7 pawns worse at move 12. The -0.8 at move 3 in other 1...Nc6 lines is ordinary shallow dislike, not a hole.
- **Determinism:** identical games do recur, so a person or a bookless bot can replay a win against Stone. This matters more once it is better known; the book is Phase 7.

**Conversion tests**
- Self-play mixes attack and defence. Give each build the winning side against the same defender, and play more than 10 games: near-deterministic engines replay one line.
- A 7-man ending whose next zeroing move is 15 or more plies away tests depth, not evaluation.
- KRK in 16 moves and KQK in 10 are the longest theoretical mates, not a pass mark. The bar is that every game is mated; KRK over 24 or KQK over 15 deserves a look.

Positions: [[positions-outside-the-suites]]. Reviewing: [[reviewing-games]].
