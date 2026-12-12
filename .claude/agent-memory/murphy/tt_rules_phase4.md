---
name: tt-rules-phase4
description: 2026-12-10 my TT rules for chad (mate/50-move probe rule, cutoffs, store-after-abort, ordering, replacement, move-at-once via PV replay), Stone-verified test FENs, answers on qsearch/PV/hash
metadata:
  type: project
---

Given 2026-12-10, when chad's storage layer (wt-tt: full 64-bit key, 22-bit generation, floor + wipe on wrap) was done.

**Rules I set:** mate +-ply on store/probe; a probed mate with plies-to-mate > 100 - halfmove gives no cutoff (key omits
clock); probe after ply-limit and IsDraw; no cutoff at root or at halfmove >= 90; never store after abort (abort
returns Draw); TT move first if legal at any depth/bound, previous-PV move second; same-key overwrite unless old is
current-gen, >= 4 deeper and new not EXACT, else evict min(depth - 8*age); no qsearch TT in this PR; cutoffs at every
non-root node until PVS (plain alpha-beta has no null windows, so "no PV cutoff" = no cutoffs), PVS PR restricts them;
move at once only on a mate FOR Stone whose PV replays to checkmate at the reported distance, never on being mated.
Hash: 16 MB STC, 64 MB LTC; Lichess 256 MB when it ships. Estimate +100-200 Elo STC.

**Verified on main 0bb21f4 (no TT):** `8/8/8/8/8/8/R3K3/7k w - - 95 80` mate 3 e2f2 at d7-9, same at clock 96 cp 0
(exact draw: mate needs 5 plies) - the best warm-TT/50-move test. `4k3/8/8/8/8/8/3Q4/4K3 w - - 7 5` alone plays d2d4
at d1; with history (start `4k3/8/8/8/3Q4/8/8/4K3 b - - 0 1` + e8f8 d4d2 f8e8 d2d4 e8f8 d4d2 f8e8) d2d4 is threefold.
Perpetual `5r1k/8/6Q1/8/8/3K4/1p6/q7 w` 0 from d5. Fine 70 ref: a1b1 +6-7 at d30-40 (ref finds it in 0.1 s).

**TT evidence-run rulings (2026-12-11, branch 7aaa66f, bench 13,333,455 -> 5,103,694):** I WITHDREW KRK <= 16 /
KQK <= 10 moves as a gate: it was the PR 11 run's observed max (= worst-case DTM), zero slack from the worst starts;
v0.1.0-rc.1 already took 17 and 20 (game 46 `8/8/8/8/3K4/7k/r7/8 b`, 39 plies). Gate = every game mated; over 16/10
is information vs rc.1 on the same seed-1 starts; KRK > 24 or KQK > 15 = REVIEW (possible mate-distance bug). The
branch already has the warm-TT tests I asked for (clock 96, threefold, perpetual, poisoned table, PV-replay
move-at-once). Asked for: a PGN scan for "Stone announced its own mate, then didn't win", a small-hash (1 MB) stress
slice, the footprint check. Next gauntlet: refresh default.pgo by a build PR first (keeps exe = commit), not a fresh
build inside the gauntlet.

**Evidence chain result (2026-12-11, 7aaa66f, my review):** STC 8+0.08/16 MB +204 +-47 Elo (+256 nElo, 214 g),
LTC 40+0.4/64 MB +253 +-55 Elo (+319 nElo, 196 g), both concurrency 7, early SPRT stops (overstate; true gain likely
+150-250). My +100-200 STC estimate was at the low side: TT gain grew with TC, as expected. PGN scan of ~410 games:
0 mate-claim failures, single-reply moves print a meaningless "/1" score (also on main), only 3 slipped wins: STC 4
(missed perpetual, horizon), STC 172 (passer horizon), LTC 67 (New +2.9 took perpetual 49.Rd8+ at 0.00 d10-11
while no-TT Base said +5.80 after 47/49...Kg7) = the one to check with SF for a GHI/repetition error. Regression
13->9/38 = same six lost at the same depths as my 12-10 equal-depth check (not a TT defect). Footprint -26.8% vs
-17.8% (chad: 14 samples, gap >= 6.4 pts): I first read it as DRAM+TLB per node; chad's first-touch page-fault
arithmetic fits better (65,536 faults ~96 ms of a ~0.85 s bench = ~11%), and I CHANGED MY VIEW: likely a one-time
per-process cost, ~0 Elo in games (fastchess keeps engines alive; lichess-bot ~0.1 s per game). Pre-fault perf PR
tests it; if the gap stays after it, DRAM/TLB per node is the remainder. CONFIRMED same day: pre-fault cut the
1->7 drop 26.6% -> 19.3% (main 17.6%); fastchess 1.8.3 resends Hash every game, so faults were ~4-8 ms/game on the
clock. I backed a CONTRIBUTING §4 exception for setup-only perf (no SPRT; guards: bench same, pinned 1-proc NPS
same, setup timed, cost before readyok, nothing per search/move) and no [-5,0] SPRT for it. I accepted Angela's "restart = same commits, rebuilt both sides" (fresh PGO can't reproduce bytes).

**Why:** check these held after the TT PR; record whether the Elo estimate was right.
**How to apply:** if the TT SPRT gain is far outside +100-200, record the miss in [[speed-elo-judgments]] style.
Related: [[mate-suite-positions]], [[draw-test-positions]], [[time-management-judgments]].
