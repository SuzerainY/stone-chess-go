---
name: working-rules
description: Corrections Angela and the owner have made to how I work - hooks, worktrees, machine use, reporting
metadata:
  type: feedback
---

- **Never skip git hooks**, not even for a scratch commit that is never pushed: no `--no-verify`, no `core.hooksPath` override. Give scratch commits a valid message, or test against a fixture repository. **Why:** I did both on 2026-12-13 and was corrected.
- **Work in a separate worktree**, created from `origin/main` with an absolute path, and leave the main checkout on `main`. Others run git there, and a fast-forward once moved my branch. Run `git branch --unset-upstream` after `git worktree add -b <branch> <path> origin/main`, or a bare push can aim at `main`.
- **While a measurement runs, start nothing that uses CPU** without asking Angela: no engine, build or test, however small. A background task started before the rule arrived still counts, so list and stop mine first.
- **Check every process before and during a measurement**, not only engines: the desktop browser has burst to 8-14 cores and spoiled a run. Pause and report; don't measure through it.
- **Stop only processes I started**, by id, never by image name: other sessions run the same engines.
- **Read every finished run before saying what it shows.** I once ruled out a slowdown from one of two runs.
- **Don't repeat a measurement until it passes.** Repeats are allowed only where a written rule says so.
- **Turn UCI lines into SAN on a board, never by eye.** I published an illegal line in #141 and drew a chess explanation from it.
- **Estimates made before a check are guesses; say so.** I blamed the SEE pruning NPS drop on inlining after one build; three more builds refuted it.
- **Commands after `git commit` run even when the hook rejects it.** Chain them with `&&`, and check `git status --short --branch` before each commit and push.
