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

**Why:** check these held after the TT PR; record whether the Elo estimate was right.
**How to apply:** if the TT SPRT gain is far outside +100-200, record the miss in [[speed-elo-judgments]] style.
Related: [[mate-suite-positions]], [[draw-test-positions]], [[time-management-judgments]].
