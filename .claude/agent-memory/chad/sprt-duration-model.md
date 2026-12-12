---
name: sprt-duration-model
description: Expected SPRT length from the true nElo (normal approximation, fastchess pentanomial), validated on a real run; STC/LTC game rates at concurrency 7 on the 5800X
metadata:
  type: reference
---

fastchess's normalized Elo has a per-pair standard deviation of 800/ln(10)/√2 = 245.6 nElo (checked: main vs main gave ±10.12 at 95% over 2264 pairs = 1.96 × 245.6/√2264). With LLR bound A = 2.94, the expected pairs to accept H1 at true θ nElo are about A·245.6² / ((e1 − e0)(θ − (e0 + e1)/2)):
- bounds [0, 10]: 17734 / (θ − 5) pairs;
- bounds [0, 5]: 35468 / (θ − 2.5) pairs.

Validated 2026-12-11: the PGO STC gainer at +41.03 nElo predicted 985 games, took 1018 (sprt-pgo, night of 2026-12-10).

nElo is larger than Elo by about 0.35/σ_pair, where σ_pair is the pair-score standard deviation: 0.205 at 24% game draws (ratio ~1.7), so the ratio grows as draws rise (LTC).

Rates at concurrency 7, 5800X: STC 8+0.08 about 25 games/min (4528 in 176 min; 1018 in 40 min including builds). LTC 40+0.4 is 5× the clock: about 4.3 games/min, measured (see below). sprt.sh's two fresh-profile builds add about 5 min.

**How to apply:** for a window plan, turn the expected nElo into games, then into minutes; plan for a pessimistic θ as well, since the stopping time varies widely. An LTC cut by a deadline is lost, so start it only with the pessimistic time left. Related: [[fastchess-local]].

Non-regression [-5, 0]: 35468 / (θ + 2.5) pairs. A truly neutral change (θ = 0) needs ~14,200 pairs, ~28,400 games: ~19 h at STC, days at LTC. θ = +5 gives ~9,500 games (6.3 h STC). The 2026-12-08 main-vs-main nonreg took only 2 h 56 min because it drew a lucky +13. Never plan a nonreg at "about 3 h". LTC measured 2026-12-11 (tt-ltc): 196 games in 46 min, ~4.3 games/min.
