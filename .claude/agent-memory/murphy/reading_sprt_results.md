---
name: reading-sprt-results
description: How to read an SPRT, a speed figure or shadow counts without being fooled; read before judging any result
metadata:
  type: feedback
---

**The Elo printed at a stop mostly tells you when it stopped.** At the upper bound, estimate = midpoint + 2.94 x SE² / width, with SE = 245 / sqrt(pairs) nElo. If the printed value matches that formula it carries almost no size information: PGO's +41, SEE's +23 and PVS's +47 were all exactly that. Sign and stopping time are the evidence.

**Scale.** nElo / Elo is about 1.35-1.7 today and grows with the draw rate. 4,000 pairs give ±7.6 nElo, 1,000 pairs ±15.

**Identical engines.** A main-against-main run once "passed" at +13 nElo, about a 1-in-100 stop. A 5,000-game check with one binary in both slots gave +1.0 ± 9.6, so `sprt.sh` has no slot bias that size. Repeat that check only if a later self-test looks odd.

**Speed**
- 1% NPS is about 1.0-1.6 Elo at STC now and less at LTC; the roadmap (P8) has the value of a doubling. So 2% is below what a capped SPRT can show, and `nps-ab.sh` is the only evidence.
- One speed run per change, with no reruns until one passes. "No claim" does not mean "no cost". Below 3%, keep the placement control, because fresh profiles don't average out code placement.

**Shadow counts and audits** (searching what a rule would skip)
- Compare a skipped move's success with the FIRST moves of its kind at that depth, never the last allowed ones. I got this wrong for LMP.
- An alarm means look for a bug. Never pick a constant from error rates (they always favour less pruning), nor by which value makes the tests pass.

**Batch guard.** A pass says the sum of five changes isn't negative. With one +150 in the batch it cannot show that another lost 10. The gauntlet and the watch rows have to catch that.

**Choosing a test.** Before inventing a pass rule, check whether an existing bound already has the pass probabilities you want. My LTC midpoint rule was the same test as the plain [-10, 0] guard.

**Game scans**
- Stone's instant reply with one legal move prints "/1 0.000s" and a meaningless score, such as +9.99 while being mated. Leave those out of any blown-win or depth scan.
- fastchess's event stream holds depth, nodes and NPS for every move. Read game depth from it before explaining a result with bench figures.

Related: [[forecast-calibration]], [[search-pruning-lessons]].
