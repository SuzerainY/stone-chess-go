---
name: search-feature-lessons
description: What building the Phase 4 search features taught about estimates, costs and code shape; read before adding one
metadata:
  type: project
---

Results, rules and constants are in the roadmap and the merged PRs. These are the lessons.

**Estimates**
- **Nodes saved is not Elo gained.** SEE in quiescence cut the bench by 38% and gave about +23 nElo at STC and +4 at LTC, unresolved. Killers cut 37% and gave +159.
- **Nodes saved is not time saved.** A pruning rule removes the cheap quiescence nodes first, so NPS falls. SEE pruning cut nodes to depth 8 by 17% but time by 13%; its own code was only 2-3% of the CPU. Report time to depth beside nodes to depth.
- **An SPRT that stops after a few hundred games overstates the gain.** Call it a clear pass, not a size.
- **STC and LTC gains differ in both directions:** null move gained more at LTC, killers and SEE less.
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
