---
name: goal-top100-versioning
description: 2026-12-09 my advice on owner's proposed goal change (CCRL top 100 Blitz + 40/15, ~3550/3480) and v1=tuned HCE, v2=first NNUE; estimates, pinning, MAJOR meaning; human-2700 line retired by owner 2026-12-09
metadata:
  type: project
---

Owner proposed (2026-12-09): goal = top 100 on CCRL Blitz and 40/15; v1.0.0 = tuned HCE, v2.0.0 = first NNUE.
Angela's figures (lists of 5 and 8 Dec 2026, multi-CPU entries mixed in): Blitz #100 3542, 40/15 #100 3477.

**My calls (estimates, low confidence on timeline):**
- Realistic only as a multi-year goal: ~3000-3200 by Phase 6 exit; 3200->3550 is a new phase (big king-bucketed
  multi-layer nets, 2-5B own positions over 6-10 gens, SIMD/asm inference, full modern search bundle, heavy SPSA,
  OpenBench with 5-10x today's test compute). Est. 4-6 years at hobby pace on one 5800X; ~30-40% it ever lands.
  Binding constraint = SPRT games at +2-5 Elo per patch, not ideas. No Go engine near 3500 today (best: Counter 5.5 3360 Blitz 1CPU), but Go engines WERE top 100 in 2021-23 - see [[go-engines-ccrl-history]].
- Pin to dated numbers (Dec 2026 scale, and freeze anchor ratings from a dated list), not "rank <= 100 at the time";
  get the 1-CPU-only cutoff first (multi-CPU entries inflate the mixed list). Rank = confirmation milestone only.
- 40/15 is not "rapid": long TC at engine scale; a 40/15 gauntlet costs ~10x a blitz one. CCRL listing is not ours
  to control: testers choose; we can only release clean Windows binaries and announce on talkchess.
- (Overruled 2026-12-09, see below: I had advised keeping human-2700 as a named milestone.)
- Versioning: split Phase 5 into tuned HCE (v1, "complete classical engine") and first NNUE (v2, "new kind of
  player"). A MAJOR should mean a change watchers notice in play or a goal milestone; net-architecture breaks are
  invisible with go:embed nets, so they should not bump MAJOR. Suggested v3 = pinned top-100 bar reached.
- Flagged: decide Chess960/DFRC support before Phase 5 data-gen (DFRC data helps nets, est +5-20).

**Decision 2026-12-09 (owner):** the only goal is CCRL top 100 on one CPU (>= 3550 Blitz, >= 3480 40/15). The
human-2700 / 2900 CCRL line is retired as goal AND milestone; don't propose it again. Checkpoints that remain are
CCRL numbers (3000, ~3300 Go-engine mark). FIDE<->CCRL and Lichess-bunching facts may stay as context for why the
Lichess rating isn't the measure, never as a target.

**Why:** this sets the project's long horizon. **How to apply:** if the owner adopts it, re-check the timeline
at Phase 4 and Phase 6 exits against measured gauntlets; record where the estimates failed.
Related: [[gauntlet-protocol]], [[nnue-data-labelling]], [[public-wording-judgments]].
