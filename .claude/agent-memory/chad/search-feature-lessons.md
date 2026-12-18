---
name: search-feature-lessons
description: What building the Phase 4 search features taught about estimates, costs and code shape; read before adding one
metadata:
  type: project
---

Results, rules and constants are in the roadmap and the merged PRs. These are the lessons.

**Estimates**
- **Nodes saved is not Elo gained.** SEE in quiescence cut the bench by 38% and gave about +23 nElo at STC and +4 at LTC, unresolved. Killers cut 37% and gave +159.
- **Nodes saved is not time saved.** A pruning rule removes the cheap quiescence nodes first, so NPS falls. SEE pruning cut nodes to depth 8 by 17% but time by 13%; its own code was only 2-3% of the CPU. It gave +8 ± 8 nElo, passing only at the cap. Report time to depth beside nodes to depth.
- **Rules that skip the same moves don't add up.** After RFP, LMP and SEE pruning, futility pruning (margins 200-500) added skips worth only 2-3% of all quiet moves. Nodes to depth 10 fell 7.4% but time only 3.7%, under its 4% gate, so it was parked before any STC (2026-12-16).
- **A time gate predicts the STC poorly.** Aspiration windows cleared G ≤ 0.960 at 0.955 (nodes -4.5%, speed flat) with a forecast of +4 Elo, then passed the STC in 1,008 games at +41 ± 21 nElo (2026-12-16). Use such a gate to decide whether to spend the games, not to size the gain.
- **An SPRT that stops after a few hundred games overstates the gain.** Call it a clear pass, not a size.
- **The bench misjudges learned tables.** It clears them before each shallow position: continuation history raised bench nodes 6.3%, but 20 SPRT games searched move by move with warm tables (depth 11-12, about 3 min) showed −1 to −2%. Run that check, not the bench, for any history term.
- **Count how often a change acts before building it.** Playing the better move of an unfinished depth changed 18 of 1,000 moves and was dropped without a game (2026-12-16). Counting on today's code needs only a scratch test.
- **STC and LTC gains differ in both directions:** null move gained more at LTC, killers and SEE less. The staged picker (nodes −1.3%, NPS +8.9%) gave +11 nElo at STC and +28 at LTC in non-regression runs, against a forecast of +3 to +12. Losing captures after quiets cut the bench 9.6%, raised first-move cutoffs from 82% to 91%, and gave +27 nElo at STC against a forecast of 0 to +12 (2026-12-18). Ordering changes have beaten their forecasts.
- **Judge a pruning rule against the build it lands on.** LMP and null move are each safe alone on `8/8/p1p5/1p5p/1P5p/8/PPP2K1p/4R1rk w`, and together hide the mate. Recheck it when null-move rules change.

**What broke**
- Pruning at the winner's own node returns beta and hides a short mate. Lowering the depth limit did not cure it; the king-and-pawn guard cured the zugzwang cases only.
- Never choose a margin by which value passes the tests.
- 1BtPfTHE 32 is slow to settle under RFP, and nobody has traced why.

**Code shape that worked**
- Drop skipped moves from the node's order in one pass. The order then holds exactly the moves searched, so reductions, history penalties and cutoff counts need no change.
- Decide "gives check" before Make (`board.Checks`). Make and unmake cost about 18 ns a move.
- A table of limits by depth, with a sentinel that never fires, needs no depth test, and a test turns the rule off by swapping the table.
- Keep Make, the recursive call and Unmake inside the move loop. A helper around them went over the PGO budget and cost 4.7%.
- Setup done once per node goes outside the loop in its own function.
- Read the shadow counts by depth. At bench depth 5, depths 3 and 4 have too few nodes; use depth 8.
