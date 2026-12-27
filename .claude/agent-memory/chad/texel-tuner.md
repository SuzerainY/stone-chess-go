---
name: texel-tuner
description: Measured costs and traps of the Texel tuner - stage timings, the pull's scale, comparing centred tables
metadata:
  type: project
---

**Costs** (200k games, 1.79M train positions, 16 threads, 2026-12-18): positions 55 s, texel-k 7 s, rule fit 74 s for 5 pulls x 1000 epochs, per-square fit (788 weights) 2 min 17 s for 6 pulls. Held-out loss is flat after about 300 epochs.

**The pull's scale** (per-square, same data): held-out loss rises with every pull, so held-out alone always picks 0, and at 0 squares seen in under 2,000 positions move up to 140 cp. 1e-9 already holds them within 21 cp, 3e-9 within 8; 1e-7 costs about half the per-square gain. The grid needs points below 1e-7.

**Comparing tables:** the king has no material, so centring shifts its whole table by a constant (+140 MG from the rule tables). Compare king tables only after centring both; compare other pieces as material plus placement.

**Fixtures that move with the weights:** the minimax oracle (LMP fires at depth 3), the PV test's table-entry end, the aspiration fail-high fixture, and the recorded search traces (rewrite with STONE_REWRITE_SEARCH_RECORDS=1). Check each is a fixture, not a bug, before changing it.

**Mobility and king-safety fits** (2026-12-19/20): 7 pulls take 3-4 min. A strict no-dip check fails on rounding wherever the start curve is flat, so check start curves for flat steps first.

**A single bound can cost more than any term** (2026-12-21): one per-entry bound forced pull 1e-6 on every fit; without it the refit chose 3e-8 and passed STC at +78 nElo against a forecast of +10. Before a fit, see which check binds at the weaker pulls and on how many entries. A zero-start rising table fails the thin-drift check; fit rising tables as few-parameter shapes from reasoned starts.

**A gated term breaks centring's gauge:** centring assumes each side reads the same number of entries. Gate a table (e.g. score shelter only against a queen) and one side may read 0, so a constant no longer cancels and the pin becomes a real constraint; TestCentringLeavesEveryTracedScoreUnchanged fails. Redesign the gauge (centre per gated state, or move the constant into a feature) before committing any gated table.

**Refitting from a fitted start compounds drift** (2026-12-21): only 1e-6 passed and the base barely moved; good reasoned starts carried the gain anyway.
