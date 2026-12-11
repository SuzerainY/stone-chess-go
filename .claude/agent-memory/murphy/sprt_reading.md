---
name: sprt-reading
description: How to read SPRT results here - stop-point estimate is fixed by stopping time; 2026-12-09 main-vs-main [-5,0] run gave +13 nElo at 4528 games (~1% chance), slot-bias diagnostic design and outcome to record
metadata:
  type: project
---

**Stop-point arithmetic (normal approx.):** an SPRT on [b0, b1] stops at LLR = +2.94 when
x_bar = (b0+b1)/2 + 2.94 * SE^2 / (b1-b0). So the reported Elo is a function of the stopping time: early stops
always print big estimates. Judge "how surprising" by the stopping time, not by the Elo line.

**2026-12-09 sanity run (main vs main, STC, [-5,0], pentanomial, concurrency 7):** H1 at 4528 games,
+13.24 +-10.12 nElo, Ptnml [119, 210, 1533, 256, 146] (68% middle bucket: near-deterministic identical engines,
games diverge by timing jitter; pentanomial measures that, trinomial would overstate the error). Slot 1 ("new") 53.05%
White / 49.16% Black; equal mean move time, NPS, depth. My simulation (true 0, same SE): P(H1) 0.95, median stop
~20,600 games, P(H1 by 4528 games) ~0.9-1.2%. So about 1 in 100; no resource asymmetry seen.
My design for the diagnostic: the SAME binary file in both slots (not the 178-byte pair, not a swapped SPRT),
fixed 5000 games, fresh seed, idle machine; slot-1 effect SE ~4.9 nElo. Before the gauntlet baseline and the first
Phase 4 SPRT, not blocking the sprt.sh merge.
**Outcome (2026-12-09, seed 20261209, one binary both slots, 5000 games):** slot 1 +0.99 +-9.63 nElo (fastchess +-
is 95%, SE 4.9 as I predicted), Ptnml [143, 223, 1754, 243, 137], periods 50.4/48.45/50.65/51.15/49.75%, timing
identical, 32% of pairs replayed move for move. In my "below +4 = chance" band: no slot bias of the +13 size
(z ~2.5 against it); sprt.sh unchanged, no randomisation. Yesterday's +13 was a ~1% early stop. It cannot exclude a
bias under ~5 nElo; re-check only if a later self-test looks odd.

**Why:** a slot bias would pass regressions in every SPRT (HEAD always first) and inflate the gauntlet.
**How to apply:** record the diagnostic result; if slot 1 is favoured again, the order must alternate or be
randomised, and past [-5,0] passes with small margins get a second look. Related: [[gauntlet-protocol]].
