---
name: ci-wall-time
description: Where CI time goes (race bench fingerprint test), measuring CI without logs, required-check and docs-lane pitfalls (renames, paths filter, pipefail), no merge queue
metadata:
  type: project
---

**CI Test step is set by one test (analysis 2026-12-09, not yet confirmed from logs).** `go test -race ./...` wall time follows `internal/bench`'s `TestBenchCountIsTheFingerprint`, which runs the 48-position depth-5 bench three times under the race detector. Non-race local times (5800X, Windows, quietest run): bench 9.2 s, board 3.9, uci 3.9, search 2.9, gauntlet 6.6, uciclient 2.4, others about 1 s or less.

**Normalise CI times by the Deep perft step.** GitHub runners come in speed bands (deep perft 7–8 s, 10 s, 14–15 s), and Test scales with them (about 112, 140 and 205 s). Test divided by deep perft was 5.5–6 up to PR #33 and 13–14 from #38 ("bench it on 48 positions"), and did not move as later packages and shell suites were added.

**Only bench, search, eval, board and chess are free of goroutines.** The only go statements are in uci/searching.go, uciclient/engine.go and one search test. No unsafe is used. So `-race` can't report anything in tests of those packages.

**Measuring without admin:**
- The unauthenticated API (60 requests per hour) gives run and step timings: `/actions/runs`, `/runs/<id>/jobs`.
- Job logs return 403 ("Must have admin rights"), so per-package figures need the owner's login or gh.
- Git Bash mangles `origin/main:path` (MSYS path conversion); set `MSYS_NO_PATHCONV=1`.

**GitHub pitfalls:**
- A skipped job counts as success for a required check.
- A later run of the same check name on the same SHA replaces the earlier result.
- So never skip test jobs in an `edited`-triggered run of the workflow that holds the required check. Put message checks in their own workflow.

**Docs-lane pitfalls (PR B, 2026-12-09):**
- `git diff --name-only` detects renames by default and lists only the new path, so a Go file moved into docs/ looks like docs. Use `--no-renames`.
- A workflow-level `paths:` filter never reports the check, and a required check that never reports blocks the merge. Use a job-level lane plus an `if: always()` aggregator.
- A `run:` step with no `shell:` gets `bash -e` without pipefail (from the docs, not checked in a run). Make pipe consumers fail closed on empty input.
- No jq, actionlint or YAML parser on the dev machine: workflow YAML is unverified until its first CI run.
- A PR's base is the merge ref's first parent (`scripts/ci/base.sh`), not `pull_request.base.sha`. That field is reputed to lag when the base branch moves; this wasn't checked in a run.
- No mawk locally. To check awk portability, run the tests with an `awk` wrapper on PATH that does `exec gawk --posix "$@"`. In a bracket expression, put `]` first: `[](),[]`.
- The owner declined a gh token (2026-12-10). The team never opens PRs or runs update-branch, so CI can't assume either.

**Merge queue is unavailable here:** the repository owner is a User account, and merge queue needs an organisation.

**Shell suites under Git Bash are about 10 times slower than on Linux CI.** gauntlet_test.sh took 144 s locally but added no visible time in CI. Don't use local shell timings as CI estimates. See [[shell-measurement-pitfalls]].

**Vet and arm64 cost (2026-12-10, local 5800X, empty GOCACHE):** `go vet ./...` 6.2 s, `GOOS=darwin GOARCH=arm64 go vet ./...` 5.9 s, then the darwin/arm64 `go build ./...` only 0.9 s (it reuses vet's compiles); warm 0.4–0.8 s each. setup-go never overwrites an existing cache key, so cross-arch std compiles are cold on every run; estimated +15–30 s on CI, unconfirmed until the first run of ci/vet-arm64-fallback.
