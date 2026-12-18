---
name: teaching-lessons
description: What went wrong and right writing docs/learning/search lessons; read before writing or reviewing a lesson
metadata:
  type: feedback
---

The owner reads the search course in docs/learning/search/ on their own. The conventions are in its README.

- Chad's review of lessons 2 to 4 caught overclaims of the form "the search always / never does X": "the main search plays every capture" was false, because SEE pruning skips losing captures at depths 1 to 4. Before writing any does/doesn't claim, grep every caller and check every guard.
  **Why:** a wrong claim about which callers do what teaches the owner a false model of the engine.
  **How to apply:** for each such sentence, name the guard that makes it true, or soften it.
- Run each exercise in a fresh state (`ucinewgame` before `position`), and pipe a session through one process to check the outputs. A new `go`, or `ucinewgame`, stops a running search, so piped transcripts cut the earlier search short.
- Don't state a rate or a frequency ("pins are rare") unless it was measured. Remove it or mark it as unmeasured.
- Template the code quotes and permalinks with a script that reads the files at the pinned SHA. The quotes then can't drift from their line numbers.
- Chess claims need the same check: "any queen move off the first rank allows ...Re1#" (lesson 8) was false for Qd2, Qe2 and Qd3. Enumerate every legal move before writing "any" or "every".
- One-off node comparisons can contradict a feature the SPRT kept (aspiration windows cost more nodes on all three positions I tried). Show both, and cite the merged PR's measurement over many positions.
