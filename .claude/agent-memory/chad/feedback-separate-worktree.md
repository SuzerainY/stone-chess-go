---
name: feedback-separate-worktree
description: Do branch work in a separate git worktree so the main checkout stays on main; others run git commands there
metadata:
  type: feedback
---

Do feature-branch work in a separate `git worktree`, outside the main checkout, and leave the main checkout on `main`.

**Why:** on 2026-12-07 Angela ran `git merge --ff-only origin/main` in the main checkout while I had it on a new branch that tracked origin/main. The merge fast-forwarded my branch. Nothing was lost, only because the branch had no commits yet.

**How to apply:** for each branch, `git worktree add <scratchpad>/wt-<name> -b <branch> origin/main`, work and test there, push, then `git worktree remove`. Use absolute paths. Never switch the main checkout off `main`.
