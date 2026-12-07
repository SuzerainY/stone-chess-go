---
name: time-management-judgments
description: Phase 2 PR 7 time-management review (2026-12-07) - measured 1.38x soft usage, 0-increment flag horizon of the 20-40 formula, my fix (30-50 moves, minus overhead per move), verified early-exit FENs
metadata:
  type: project
---

PR 7 review (branch feat/time-management, 2b5be03), 2026-12-07.

**Measured, not modelled:** with the "no new depth after soft/2" rule and no TT, a timed search uses on
average 1.38x the soft limit (32 searches, 8 positions x soft 50 ms..3 s; range 0.54-3.01; about 1 in 6 ran to
the 3x hard limit and threw the partial depth away). Any clock model must apply this factor, not assume 1.0.

**Finding that changed my design call:** the roadmap formula as first written (moves left 20 + 20*phase/24,
soft = rem/k + 3/4 inc) has a finite flag horizon at 0 increment, because k never falls below 20 and the fixed
per-move latency is never budgeted. Python model (scratch, measured usage factors, phase 24 -> 6 over 60 moves):
3+0 with 100 ms charged latency uses 82% of the clock by move 40 and flags around move 85-95 (min 76); charged
the hard limit every move with 200 ms latency it flags at move 49 (3+0) / 54 (5+0). With increment it never
flags (3+2 settles at ~5-9 s, 10+5 at ~15-35 s).
My fix: soft = rem/k + 3/4 inc - Move Overhead (every expected move pays the latency), k = 30 + 20*phase/24.
Same model: 70% used by move 40 at 3+0, worst case (hard limit every move, 200 ms) flag at 96 (3+0) / 101 (5+0),
typical (1.5x soft, 100 ms) 160-180 moves. Increment play barely changes.

Real self-play check (simulated clocks, 100 ms charged latency, 200 ms overhead, 4 games in parallel): two 3+0
games had 29-38 s left at move 40 (79-84% used), and one had 15 s at move 50 and 8 s at move 60 before mating at
move 62. Mean usage 1.30-1.37x soft. The model held.

**Early-exit FENs (Stockfish-verified 2026-12-07):**
- `k7/8/1K6/8/8/8/8/7R b - - 0 1`: exactly one legal move (Kb8), and it is also mated in 1 (Rh8#). The
  depth-1 assertion still separates the two rules (mate rule alone would stop at depth 2).
- `3k4/8/4K3/8/8/8/8/7R w - - 0 1`: unique mate in 2, Rc1 Ke8 Rc8#; next best is mate in 3 (Kd6).
- `5rk1/5p1p/5PpQ/8/8/8/6PP/6K1 b - - 0 1`: 7 legal moves, every one mate -1 (Qg7# or Qxf8#).

**Real Lichess lag (2026-12-07, 72 moves, Chad):** charged lag bimodal, 75% ~150 ms, 25% ~380 ms (move POST),
mean 205, max 391. Re-ran the spiral (hard limit every move, 3+0): Move Overhead 200 -> flag min 85 / median 94
(fails the 90 bar), 400 every move -> 69. Overhead 300 -> 103 / 112 (400 every move -> 79). At 1.38x soft the
mix lasts 123+ moves at 200; depth-1 floor starts ~move 95 (56 at hard every move). I recommended 300 ms and
a test modelling the measured mix; deferred the "don't start an unfinishable depth" fix to Phase 4 (TT changes
the EBF from ~10 to ~2-3, so constants tuned now would be thrown away).

**Why:** the per-move latency is the cost that kills sudden-death clocks; Lichess humans keep drawn endings
going to flag bots. **How to apply:** check Lichess logs for real charged latency per move (time charged minus
engine time) and time losses in games over 80 moves; re-tune k and the overhead from that, and re-measure the
usage factor once Phase 4 adds the TT. Related: [[phase2-design-judgments]].
