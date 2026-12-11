---
name: stacked-branch-squash-merges
description: Merging origin/main into a stacked branch after the base PR squash-merges gives add/add conflicts; how to resolve them safely
metadata:
  type: project
---

When a stacked branch's base PR squash-merges, `git merge origin/main` into the stacked branch reports add/add conflicts on every file the base PR created (seen 2026-12-06 after PR 1 merged as #6). The squash commit carries the same content as the original commit, but git sees no shared history.

**Why:** the team never rebases or force-pushes (Angela's rule), so stacked branches are updated by merging.
**How to apply:** first check that `git diff --stat <original base commit> origin/main` shows nothing under `internal/`. If so, the stacked branch is a strict superset, and `git checkout --ours` on the conflicted files is exact. Then confirm that `git diff --stat <pre-merge tip> HEAD` shows only main's other files, and rerun the tests, lint and bench before pushing.

**Pitfall (2026-12-06):** after checking out the base branch to verify its merge, I forgot to switch back. A whole PR's work was then committed on the base branch, and the push sent an empty feature branch. Run `git status --short --branch` before every commit and every push. Recover with local-only `git branch -f` moves and a fast-forward push, never a force-push.

**origin/main moves under you:** worktrees share refs, and other sessions and the night scripts fetch. During one task (2026-12-11) origin/main gained #105 and #106 after my fetch, so "main lacks BenchmarkRun" stopped being true halfway. Run `git log -1 origin/main` before any claim about main and before pushing, and merge if it moved.

**Checking a branch against a main that moved on, without touching it (2026-12-08):** `git diff --stat origin/main` on the branch counts main's newer files as deletions. `origin/main...HEAD` (three dots) shows only the branch. To prove it merges and still passes, with no merge commit on the branch, run `T=$(git merge-tree --write-tree HEAD origin/main)`, then `C=$(git commit-tree $T -p HEAD -p origin/main -m tmp)`, then `git worktree add --detach ../wt-check $C`, run the tests there, and remove that worktree.
- **A clean auto-merge can still be wrong after a squash.** Merging main into the next stacked branch (tools/gauntlet-sampling, 2026-12-10) auto-merged internal/gauntlet/doc.go with a paragraph duplicated: both sides had added it against the pre-squash base. Always confirm with `diff <(git diff origin/main HEAD) <(git diff <old-base> <branch-commit>)`, which must be empty, and restore any file where main equals the old base.
- **A clean merge can still not compile (2026-12-11).** Merging main into feat/transposition-table auto-merged with no conflict, but main's new `BenchmarkRun` called `Run()` while the branch had changed it to `Run(hashMB int)`. Always run `go vet ./...` straight after a merge, and fold the fix into the unpushed merge commit (`--amend`, never after pushing).
