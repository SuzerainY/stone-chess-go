---
name: teaching-lessons
description: What went wrong and right writing docs/learning/search lessons; read before writing or reviewing a lesson
metadata:
  type: feedback
---

The owner reads the search course in docs/learning/search/ on their own; its conventions are in that README.

- **Quote real code through permalinks pinned to a full commit SHA on main,** templated by a script that reads the files at that SHA, so quotes can't drift from their line numbers.
- **Chad checks every snippet and figure** before a lesson merges. His review caught overclaims like "the main search plays every capture" (false: SEE pruning skips losing captures at depths 1 to 4).
  **Why:** a wrong does/doesn't claim teaches the owner a false model of the engine.
  **How to apply:** for each such sentence, grep every caller and name the guard that makes it true, or soften it.
- Chess claims need the same check: "any queen move off the first rank allows ...Re1#" (lesson 8) was false for Qd2, Qe2, Qd3. Enumerate every legal move before writing "any" or "every".
- Run each exercise in a fresh state (`ucinewgame` before `position`) in one piped process. A new `go` or `ucinewgame` stops a running search, so piped transcripts cut the earlier search short.
- No rates or frequencies ("pins are rare") unless measured.
- One-off node comparisons can contradict a feature the SPRT kept (aspiration windows cost more nodes on all three positions I tried). Show both, and cite the merged PR's measurement over many positions.
- **Rerun the WAC.001 LMR finding after any pruning change:** Qg6 mates in 2 but is found only at depth 11, and at depth 8 without LMR (see [[positions-outside-the-suites]]). If that changes, the lesson citing it is wrong.
