---
name: ci-process-guardrails
description: 2026-12-09 consult on faster CI, docs fast lane, auto-merge, batching, play-changing-but-bench-unchanged gap, consistency pins
metadata:
  type: project
---

My 2026-12-09 rulings for Angela/Chad on CI speed and PR cadence.

- Docs fast lane: every changed file in docs/**, root *.md, .claude/**; any *.go forces full lane (chad). Never testdata/ (EPD/FEN suites are evidence). Nothing in Go or scripts reads .md at PR time.
- CHANGED MY MIND: I first said "auto-merge only when bench unchanged". Chad was right: bench is fixed-depth, so time management, Move Overhead, Hash default, go/stop handling change play with the bench unchanged; my rule never guarded them. His fix (sprt.sh prints Base bench, check-bench requires it == base, branches up to date) closes the stale-SPRT hole.
- Remaining CI holes I flagged: check-bench only checks an `STC:` line EXISTS, so a failed SPRT trailer (LLR -2.94) would pass. Parse LLR >= upper bound and the bounds against allowed sets. LTC requirement (search/time/net) is not enforced either.
- Proposed s4 row: play-changing, bench-unchanged changes (path-triggered: search/timecontrol.go, limits.go, uci/golimits.go, option defaults) need STC SPRT, plus LTC for time management. Move Overhead default needs Lichess lag data plus the no-flag tests, NOT an SPRT (local fastchess has ~0 lag, so an SPRT rewards a smaller overhead).
- Found: sprt.sh has only gainer [0,10], but the s7 MINOR gate needs LTC [0,5]. Prose and script disagree; the consistency pins should expose it.
- PR E (bench fingerprint non-race): accepted on condition that a conventions test forbids `go` statements in bench/search/eval/board/chess, so Lazy SMP later forces a revisit.
- Batching docs: fine; evidence-rule changes go alone. Correction: the s7 release freeze already stops merges between rc and tag, so docs PRs cannot block a release.
- Cadence is not the chess bottleneck (CI ~3 min vs SPRT hours, gauntlet ~a day); the real costs are owner attention and stale-SPRT retests.

**Why:** owner hand-merges every PR; Chad designing CI fast lane + auto-merge.
**How to apply:** when reviewing Chad's CI PRs, check these points; when s4 changes, check that the new row matches the above.

2026-12-10 rulings on PR F3: LTC required also for NON-REGRESSION bench changes in search/nets (simplifications
and search fixes scale with depth: NMP/zugzwang, extensions, mate/TT scores); no elo0>=0 carve-out. CI should
check TC on both lines (STC 8+0.08, LTC 40+0.4), from one source of allowed values shared with the doc pins.
