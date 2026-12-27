---
name: sprt-planning
description: Turn an expected gain into SPRT games and hours, and the cases where the model is wrong
metadata:
  type: project
---

**Expected pairs to accept at a true gain of θ nElo** (one pair's SD is 245.6 nElo; checked on two runs):
- bounds [0, 10]: 17,734 / (θ - 5)
- bounds [0, 5]: 35,468 / (θ - 2.5)
- bounds [-5, 0]: 35,468 / (θ + 2.5)

The stopping time varies widely: p90 is about twice the mean.

**Rates on the 5800X:** STC about 25 games a minute at concurrency 7 and 22-25 at 6 beside the bot at ~25% draws, but only ~18 at 6 at ~48% draws (rook-files STC, 2026-12-22): games lengthen as draws rise; LTC about 4.3 at 7. The two fresh-profile builds add about 5 minutes. The STC cap of 8,000 games takes up to 6 hours.

**Precision:** fastchess's ± is 481 / √pairs nElo: ±11 at 3,900 games, ±7.6 at 8,000, ±4 at 29,000.

**Our capped gainer, [0, 10] at 8,000 games** (passes at the cap when LLR > 0) passes a true -5 with 0.6%, 0 with 10%, +2 with 22%, +5 with 50%, +10 with 90%.
- I once quoted the table for a cap that always rejects. Check which rule a figure assumes.
- The STC non-regression test, [-10, 0] capped at 8,000, rejects at the cap: a true 0 passes about 69% (median 5,300 games), −2 51%, +3 89% (Brownian model, 2026-12-22).
- The LTC guard, [-10, 0] capped at 3,000, rejects at the cap: a true 0 passes only about 21%, +10 76%, +15 93%. So a change that gains nothing at LTC will usually fail it.

**The model breaks for lopsided matches.** The LLR uses the data's own variance, so at a 92% score a release SPRT took 160 pairs where the model said 57. Plan about 300 games, 70 minutes at LTC, against a much weaker release.

**nElo is larger than Elo** by about 0.35 / (SD of a pair's score): 1.7 times at 24% draws, more as draws rise.

**Same binary in both slots:** +1.0 ± 9.6 nElo over 5,000 games: no slot bias.

**Small per-position gates** (simulated 2026-12-22, conversion gate): "−3 of 20 in each of 7 positions" fails an equal build 42% of the time once three positions sit near 50%. Pool the positions and keep a loose per-position guard. Anything that shifts a whole arm, such as machine load, wrecks such a gate: a between-arm correlation of 0.05 took a 12% false-fail rate to 45%. Run the arms in alternating blocks.
