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
- `git diff origin/main` on a branch shows main's newer files as deletions; `origin/main...HEAD` shows only the branch.
- A tag made in one worktree appears in all of them. Delete a trial tag and check `git ls-remote --tags origin`.

**GitHub Actions**
- A skipped job counts as success for a required check, and a later run of the same check name on the same commit replaces the earlier result. So never skip test jobs in a run triggered by an edited description.
- A workflow-level `paths:` filter never reports, so a required check waits for ever. Use a job-level lane with an `if: always()` aggregator, as `ci.yml` does.
- A PR's base is the merge ref's first parent (`scripts/ci/base.sh`), not `pull_request.base.sha`.
- Feature branches get no CI until a PR is open. The team has no GitHub token, so job logs return 403; the public API gives step timings only.
- Compare CI runs by their Lint time: runner speed varies 1.5 times.
- bench-line on a PR benches the merge ref at the time of its run, not of the merge. A PR opened before a bench-changing merge goes stale. Refresh every open PR's line after such a merge.
- `check-bench.sh` reads only plain trailer lines (`STC:`, `LTC:`, `Base bench:`, `LTC-exempt:`, `Bench:`) at line start: one inside a bullet or backticks doesn't count. Run it on a PR description before handing it over.
- A commit the hook rejects leaves its files staged, and the commands after it still run: a rejected commit on a new branch has pushed its parent under the new name. Chain with `&&`, retry the same commit before staging anything else, and check `git status --short --branch` before each commit and push.
- v0.4.0's assets were built with go1.27.5 against go.mod's go1.27.4 (now pinned by GOTOOLCHAIN in every workflow). With that toolchain and `-trimpath`, a Windows build of `cmd/stone-wasm` matched the release byte for byte. Read a wasm's Go with `grep -a -o -m1 'go1\.[0-9]*\.[0-9]*'`; `go version -m` prints no build settings for js/wasm.

**Tag workflows:** a tag push runs the workflow file as it is at the tagged commit, so a release tag must sit on a commit that already holds its workflow. A parallel golangci-lint run from another session makes ours exit "parallel golangci-lint is running": wait and rerun.
