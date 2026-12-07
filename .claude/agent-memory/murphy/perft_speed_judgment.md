---
name: perft-speed-judgment
description: My PR 12 (2026-12-06) view on the perft speed baseline - movegen is not the bottleneck; what to record; hygiene; check later if it held
metadata:
  type: project
---

Advice given on 2026-12-06 for PR 12 (Phase 1 perft speed baseline). At that time Chad measured about 118 Mnps bulk perft, 18.5 ns make+unmake, 104 ns GenerateLegal on the 5800X.

Judgment: no movegen speed gap worth planning for before Phase 2. In an alpha-beta engine movegen+make is roughly 10-20% of search time; TT cache misses, eval (NNUE from Phase 5) and qsearch dominate. A 20% movegen gain is about 2-4% NPS, about 2-4 Elo. The Go-specific gap to plan for is NNUE inference (P8, AVX2), not perft.

**Why:** keeps the team from spending Phase 2 time polishing perft numbers.
**How to apply:** when someone proposes movegen speed work, ask for a search-NPS profile showing movegen share first. Revisit this memory once Phase 2 has a real search profile: if movegen+make is above ~25% of search time, I was wrong.

PR 12b noise finding (2026-12-06, 5800X, Win11, launchers closed): runs of 3.6-6 s were 0.4-0.9% spread; bulk runs of 0.8-0.9 s stayed at 2-4%, always from one slow run. I advised option A: repeat the perft K times inside each timed process so each run lasts at least 1 s, keep the 2% gate, and no partial row. Rejected a looser gate for short runs (bulk Mnps is the most sensitive number), deeper roadmap depths, and Defender exclusions.

PR 12c follow-up (2026-12-06): option A plus interleaving still failed the 2% gate on startpos bulk (3.5%, one slow last run; rest 1.1%). Medians across three attempts agreed within about 2%. I changed my mind: a max-min gate on 5 runs of about 1.6 s on a desktop Windows host measures host noise, not the engine. Advised accepting the medians with spread and outlier stated, no further user re-prep; a robust gate (e.g. middle-3 spread or cross-attempt median agreement) only as a separate change if wanted.

Baseline caveats I insisted on: Kiwipete is the representative one (startpos has no captures/checks/pins); bulk counting hides make cost; never specialise perft-only code paths (e.g. count by popcount) that inflate bulk Mnps without helping search; A/B speed tests interleave builds; record core affinity, power plan, Go version, GOAMD64, PGO on/off.
