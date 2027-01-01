---
name: reading-sprt-results
description: How to read an SPRT, a speed figure, shadow counts or an error profile without being fooled; read before judging any result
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
- A node-limited search is not colour-symmetric: v0.3.0 at 50k nodes scored a colour-flipped pair -181 and -173. Allow about 10 cp before calling a mirror pair a sign bug.
- Choosing positions for a scale fit by one build's score biases the fit (selection on its own errors). Stratify by an independent score, such as the reference engine's.
- My first scale fit, Σxy/Σx² through the origin, was wrong: disagreement shrinks it (v0.4.0 opening, r 0.62: 0.64 against an SD ratio of 1.26), and a fit through the origin lets offsets in. For a move window, use the SD ratio about the mean; SE of its log ≈ √((1−r²)/n).
- **Error profiles: compare blunder rates only within the same games.** A level's rate depends on its opponent: across profiles Casual read 1.14 and Beginner 1.11, within the same games 1.46 and 1.54.

**Lopsided matches:** at ~93% (net 1 STC, 81 pairs) fastchess's ±53 nElo hid a resampled SD of ~116; never compare STC and LTC sizes there (Angela, 2026-12-28).

**Net training noise:** two nets differing only by GPU rounding screened +12 ± 11 nElo (2026-12-28). Compare recipes over several paired seeds with a t-test, never one net each.

**Power before a gate.** My "100M must beat 50M on every probe" stop (net 1, 2026-12-27) had SE 0.005 against an expected gap of about that: a tie was the likely outcome. Size a gate's n from its SE first.
- **Label-quality claims:** a share of gain sorted by size of label change is near-automatic (unchanged labels gain 0): ask for a null model, a refitted sigmoid scale or log-loss, and whole-game resampling.

Related: [[forecast-calibration]], [[search-pruning-lessons]].
