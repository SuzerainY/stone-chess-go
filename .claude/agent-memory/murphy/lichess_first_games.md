---
name: lichess-first-games
description: First live Lichess games (2026-12-07, 3 casual 3+2 wins vs a ~1650 human, IDs DmJiJ6sQ R9fH6aRx k7axWjbX) - how Stone won, its own inaccuracies, depth/NPS at 3+2, determinism, strength error bars
metadata:
  type: project
---

Reviewed 2026-12-07 with Stockfish (3M nodes/move, move-by-move loss). Refer to games by ID only.

**How Stone won:** every piece win was an opponent blunder punished by a 3-5 ply tactic, not deep play.
- DmJiJ6sQ (Stone Black, KGA after 1.e4 Nc6 2.f4): equal until 12.c4?? (-2.1) and 14.Nc3?? (-3.3); 14...e2+ 15.Rf2 Be3
  won the exchange, 17...Qxc4 the bishop. Mate on move 24.
- R9fH6aRx (Stone White, Pirc): 8...a6?? (-5.9) allowed 9.Bxf7+ Kxf7 10.Ng5+ Kg8 11.Ne6 trapping the queen.
- k7axWjbX (Stone White, Modern): 9...Nf6?? (-4.8) 10.Bg5, 10...a6? 11.Bxd7+ wins the queen for two pieces.
- Lichess "99% accuracy" is inflated by won positions after an early blunder; it is not evidence of strength.

**Stone's own errors:** DmJiJ6sQ 6...Ng4?! threw away SF +1.8 (Nh5 best) to 0.00 after White's 5.e5 mistake, the
only real Stone error. Slack elsewhere was under 0.7 or in +8 positions (k7axWjbX 21.Ne7/22.Qc6 slower kills).
Opening: 1.Nc3 as White, and 8.Bc4 in R9fH6aRx re-routed Bd3-c4 (tempo loss SF rates as fine).

**Search facts at 3+2:** depth 6-9 (mostly 7-8), 5-7 Mnps, 13-77M nodes per move, think 2-14 s, effective
branching ~10 (no TT in Phase 2). No game reached an endgame, low clock, or move 30.

**Determinism:** R9fH6aRx and k7axWjbX began with identical moves AND identical node counts. Stone is fully
deterministic, so a human can replay a winning line. Matters once rated/matchmaking volume grows (book, P7).

**Strength read:** 3/3 vs one ~1650 only bounds Stone above ~1550 Lichess (95%). My prior, an estimate:
2000-2300 Lichess blitz vs humans, low confidence. Need 20+ games vs 1800-2300 humans and other bots.

**Why:** baseline for later Lichess reviews. **How to apply:** compare later games against this; the untested
areas are 0-increment, endgames (KPK, 50-move, repetition), low clock and bot opponents. Related:
[[first-search-evidence-review]], [[lichess-bot-config-review]], [[time-management-judgments]].
