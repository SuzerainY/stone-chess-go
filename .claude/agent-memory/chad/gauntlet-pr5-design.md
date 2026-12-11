---
name: gauntlet-pr5-design
description: PR 5 scripts/gauntlet.sh design decisions beyond the code - why stone-fault is a block state, idle-check scope, what was left out; murphy review applied 2026-12-09
metadata:
  type: project
---

Built 2026-12-09 on tools/gauntlet-script, stacked on PR 4 (tools/build-helpers), to the design approved that day: required `--size routine|exit` (125 or 200 pairs), identity.txt identical in every block, block.txt, `--only` with resume, and prepare before and estimate after. Decisions that the code doesn't explain on its own:

- **`gauntlet blocks` has a fourth state, stone-fault**, beside valid, invalid and missing. Without it the script would replay a block holding an unexplained Stone fault on the same build. murphy's rule is to fix Stone and rerun every block; only an external fault, written in faults.tsv, replays just its block. The script refuses the whole run on any stone-fault.
- **Idle check** (murphy reviewed it 2026-12-09, with changes): a block refuses to start if any of these is running: fastchess, stone* (the run's own Stone included), stockfish*, gamereview*, python*, go, golangci-lint, compile, link, *.test, or any anchor's binary named in the engine list. fastchess waits for its engines to exit, so a leftover at the end is an orphan; no retry loop is needed. The busy processes are recorded at the start and at the end.
- **Option rule, in Go (`gauntlet prepare`), no longer in the shell:** an engine with a Hash option must set Hash=128, and one with Threads must set Threads=1; Stone is included, which covers Phase 4's Stone Hash. Every anchor must set Hash. On 2026-12-09 no current anchor advertises Threads; Halogen 6 does.
- **Left out:** the CPU-time diagnostic (#61's engine test covers it), and the fastchess trace log (the estimator prints every log line naming Stone, so trace would flood the report). The log level is warn.
- The opening seed is the script constant 2700.

**Why:** these choices come up when murphy reviews PR 5 and when the first baseline is run.
**PR B (tools/gauntlet-sampling, built 2026-12-09/10, approved by murphy):** block.txt samples the machine at t=0 and every 60 one-second ticks. Lines are "at start:", "sample <UTC>:", "at end:", with states idle or "stone: ; engines: ; tools:". Go reads it: engines, the run's own Stone, no sample or no end check make a block invalid; tools give a REVIEW line. Only the block's own Stone and anchor are matched by full path; other anchors are matched by name, which covers copies. The stop file is deliberately left behind: removing it after an interrupted wait would leave a live sampler running. No gauntlet run may span B's merge.
**How to apply:** check whether B is merged before any baseline. If a Phase 4 thread pool appears, revisit #61's test. See [[shell-measurement-pitfalls]] for the Ctrl-C test technique.
- **Every-anchor-sets-Hash was dropped (2026-12-10, branch tools/gauntlet-anchor-without-hash, 6e41bf3)** so Blunder 4.0.0, which has no TT and advertises no options, can be an anchor. Engines that advertise Hash or Threads are still forced to 128 and 1. See [[gauntlet-anchor-quirks]].
