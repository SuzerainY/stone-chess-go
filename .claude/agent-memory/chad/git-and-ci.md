---
name: git-and-ci
description: Merging main into a branch after a squash, proving a merge changed nothing, and GitHub Actions traps
metadata:
  type: project
---

**Updating a branch whose base was squash-merged** (we merge, never rebase or force-push):
- Files the base created show add/add conflicts, because git sees no shared history. If `git diff <old base> origin/main` is empty, the right result is the branch's own tree: resolve with ours and check `git diff --cached <branch head>` is empty.
- A clean auto-merge can still be wrong: it has duplicated a paragraph in a `doc.go` twice. Compare `git diff origin/main HEAD` with the branch's own diff before the merge.
- A clean merge can still not compile. Run `go vet ./...` straight after it.
- `origin/main` moves while I work, because worktrees share refs. Run `git log -1 origin/main` before any claim about it.
- To test a merge without touching the branch: `git merge-tree --write-tree HEAD origin/main`, then `git commit-tree`, then a detached worktree.
- `git diff origin/main` on a branch shows main's newer files as deletions; `origin/main...HEAD` shows only the branch.
- A tag made in one worktree appears in all of them. Delete a trial tag and check `git ls-remote --tags origin`.

**GitHub Actions**
- A skipped job counts as success for a required check, and a later run of the same check name on the same commit replaces the earlier result. So never skip test jobs in a run triggered by an edited description.
- A workflow-level `paths:` filter never reports, so a required check waits for ever. Use a job-level lane with an `if: always()` aggregator, as `ci.yml` does.
- A PR's base is the merge ref's first parent (`scripts/ci/base.sh`), not `pull_request.base.sha`.
- Merge queue needs an organisation; this repository belongs to a user.
- Feature branches get no CI until a PR is open. The team has no GitHub token, so job logs return 403; the public API gives step timings only.
- The Test step's time follows `internal/search`'s tests: about 17 s of CI per local second without `-race` (2026-12-16). Compare runs by their Lint time, as runner speed varies 1.5 times. `internal/bench`, `search`, `eval`, `board` and `chess` start no goroutines of their own.
- Workflow YAML can't be checked on the dev machine: no actionlint, jq or YAML parser.
- `check-bench.sh` reads only plain trailer lines (`STC:`, `LTC:`, `Base bench:`, `LTC-exempt:`, `Bench:`) at line start: one inside a bullet or backticks doesn't count. Run it on a PR description before handing it over.
