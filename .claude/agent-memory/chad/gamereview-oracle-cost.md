---
name: gamereview-oracle-cost
description: Measured cost of gamereview batch with the reference oracle — wall time, real-position nps, and the unbounded searchmoves recheck
metadata:
  type: project
---

First real batch (2026-12-09, 5b binary d4ad16a+cadd813): 103 games, 10,439 plies, -nodes 1M, -recheck-nodes 10M, -jobs 16, on a Ryzen 7 5800X (8 cores, 16 threads). It took **2,980 s**, against my 14-minute estimate.
- **Bench overstates nps.** The oracle's single-thread `bench` gives 1.52 Mnps. Real game positions at 10M nodes with MultiPV 2 run at 0.85–1.3 Mnps on one thread, and less per engine with 16 engines on 8 cores. Calibrate on game positions, not bench.
- **`go depth D searchmoves m` has no node bound.** D is the depth line 1 reached in 10M nodes. Five samples cost 2.5M–31M nodes, and one cost 405M (154 s on one thread, at D 65 in a KBPP vs KN ending where the oracle saw mate). 233 of 264 loss rechecks needed it: the played move was line 1 only once and line 2 30 times.
- **The tail:** all games were handed out by about 30 minutes, and the last 20 minutes ran on ≤14 engines. Games go out in start-time order, not longest first.

Second run (2026-12-09, 5b b6767d7: threshold 7, 20M cap on searchmoves, longest game first), same 103 games, `-jobs 14` with other agents' light load: **2,162 s** for 399 rechecks (51% more than run 1). All 14 engines were busy until 32.5 min; the tail was 3.5 min, against about 20 in run 1. 12.3% of rechecks were capped: 38 short of depth D and 11 at the node cap at full depth.
- **Stockfish rechecks are deterministic here:** every uncapped recheck in run 2 reproduced run 1's 10M loss exactly. A difference between runs comes from the rules, not from noise.
- **MultiPV quirk:** when the node limit stops an iteration, line 2's last exact score can be one ply deeper than line 1's (6 of 399 rows).

Third run (2026-12-09 evening, db445c7 with the capped one-way rule): 40 new games, 4,093 plies, 2,050 Stone moves, `-jobs 14` with another agent building: **948 s**, 23.7 s per game against 21.0 in run 2. 169 rechecks (8.2 per 100 Stone moves, run 2 7.6), 12.4% capped, 3 capped upgrades. The capped share has held at 12.3–12.4% on two samples, under the 15% trigger.
- **Rule of thumb for the next estimate:** about 24 s of wall time per game at 14 jobs on this machine.

**Why:** the next batch estimate and any change to the recheck rule depend on these numbers.
**How to apply:** estimate a batch as pass nodes / (real-position nps × engines' SMT share) plus a recheck term. If the searchmoves rule stays as it is, budget the recheck term at 2–3× the 10M searches, plus outliers. See [[magic-search-cost]] for the habit of measuring before claiming.
