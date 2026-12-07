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
