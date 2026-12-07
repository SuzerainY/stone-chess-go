---
name: first-search-evidence-review
description: Phase 2 PR 11 evidence review (2026-12-07) - gate passed, no bug found in 60k self-play moves; known weaknesses (no-progress shuffling, KPK trades, low-clock depth cliff) with game numbers
metadata:
  type: project
---

Reviewed PR 11 (a5d9295) evidence, 2026-12-07: first-search 200 @10+0.1 + 100 @3+0 vs random mover,
stress 500 @10+0 (8moves_v3), KRK/KQK 100 @10+0.1. Gate PASS. Scripts (python-chess venv + Stockfish) were in the
session scratchpad, not kept.

**Bug sweep, all clean:** over 59,548 stress moves plus all first-search/conversion moves: 0 missed mate-in-1,
0 avoidable mate-in-1 allowed. All 6 stalemates are already-drawn endings (K+g/e-pawn vs K with defender in front,
or desperado-rook game 141). Threefolds with the winner at +3 (213/214, 296, 393/394) are perpetual checks where the
winner had ONE legal move (d=1 early-exit score, not a repetition bug). Depth-1 moves with >1 legal move at 10+0
(7 of 59,548) come from the soft-limit floor at ~3.5 s left, not a bug.

**Measured facts:**
- fastchess "3+0" here = 3 SECONDS. With soft = rem/k - overhead(100 ms) Stone plays at the 1 ms floor all game
  (depth 1-4). The 3+0 run tests the floor, not clock management.
- 10+0 stress: clock median 6.2 s at move 40, 3.7 s at move 100, never below 3.19 s; max move 419 ms. The
  overhead reserve (~k*overhead) is never spent. Lichess 3+0 with 200 ms overhead: floor kicks in below ~6-10 s.
- KRK/KQK: stronger-side moves to mate max 16 (KRK) / 10 (KQK) = theoretical max DTM; halfmove never > 31.
  Against Stockfish mate distance: KRK 0.24 extra moves on average (38/50 shortest, worst +3), KQK 0.52 (31/50, +3).
- Stress and conversion ran on c71ff92+dirty, first-search on a5d9295; committed diff between them is uci+bench only.
- 52 of 500 stress games are exact duplicates (identical engines, colour-swapped pairs replay the same game).
- White scored 55.5% (219 W mates / 164 B mates); eval mirror tests exist, so first-move edge, not asymmetry.

**Weaknesses to track (chess, not bugs):**
- No-progress shuffling: game 304 (Q vs B, +7) shuffled to halfmove 92 before a pawn push; game 430 (R vs N,
  SF -6.3, locked pawns) drew by 50-move rule at a flat -1.75. Fix idea: scale eval by halfmove clock (SPRT, P4+).
- KPK ignorance: game 106/136/161 traded R+P vs R (SF -4.4) into a drawn K+g-pawn vs K at Stone +1.2..+2.
- Repetition horizon: game 28, Black +3.5 (SF +9) walked into a threefold at depth 3 (30 ms move).
- Desperado/stalemate traps: game 141, Stone +6.3 in a dead-drawn R+N+2P vs R (stalemated king h8).

**Why:** baseline for v0.1.0 behaviour. **How to apply:** compare Lichess game logs against these patterns; if a
human draws a won ending by 50-move rule or Stone flags/blunders at the low-clock floor, raise the halfmove scaling
or the soft-limit floor in priority. Related: [[time-management-judgments]], [[phase2-design-judgments]].
