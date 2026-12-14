# Contributing to Stone Chess

This document sets out how changes get into Stone Chess: how to name branches and write commit messages, the evidence each change needs, and how releases are versioned and cut. The rules are enforced by a git hook, by CI and by GitHub branch settings (section 9).

The idea behind it all: **`main` only ever moves forward through tested changes, and a release exists only when testing shows it beats the previous one.**

---

## 1. Workflow

```
branch  →  commits  →  pull request  →  CI + SPRT evidence  →  squash merge to main
                                                                       │
            release tag  ←  release gate passed  ←  release candidate  ←┘
                 │
                 └→  deployed to the Lichess bot
```

- **One idea per branch.** An SPRT test measures one change against `main`. Two ideas in one branch make it impossible to tell which one helped.
- `main` is protected. Every change reaches it through a pull request (PR) and a squash merge.
- The Lichess bot only ever runs **tagged releases**, never the tip of `main`.

---

## 2. Branch names

Format: **`<type>/<short-kebab-description>`**, using the commit types in section 3.

```
feat/null-move-pruning
fix/castling-rights-after-rook-capture
tune/lmr-table
net/kingbuckets-hl512
perf/incremental-accumulator
docs/roadmap-phase-5
```

- Lower case, words separated by hyphens, no more than about 40 characters.
- Delete the branch after it is merged. GitHub does this automatically (section 9).
- Branches for SPRT tests that fail are deleted, not merged. Note the result in the PR before closing it, so the idea isn't retested blindly later.

---

## 3. Commit messages

We follow [Conventional Commits 1.0.0](https://www.conventionalcommits.org/en/v1.0.0/), with types and trailers suited to an engine.

```
<type>(<scope>): <subject>

<body: what changed and why>

<trailers: test evidence and bench>
```

### 3.1 Types

| Type | Use for | Changes the bench count? |
|---|---|---|
| `feat` | New engine behaviour: a search technique, evaluation term, UCI option | Usually |
| `fix` | Fixing a bug | Sometimes |
| `tune` | Changing parameter values only (by hand or from SPSA) | Yes |
| `net` | Switching the embedded NNUE network | Yes |
| `perf` | Making it faster without changing what it computes | **Must not** |
| `refactor` | Restructuring code without changing behaviour | **Must not** |
| `test` | Adding or changing tests, perft positions | **Must not** |
| `tools` | Scripts for testing, data generation, training, the bot | **Must not** |
| `build` | Build system, Go version, dependencies, PGO profile | **Must not** (see note) |
| `ci` | CI workflows | **Must not** |
| `docs` | Documentation | **Must not** |
| `chore` | Housekeeping that fits nowhere else | **Must not** |
| `revert` | Undoing an earlier commit | Matches the reverted change |

Note: a `build` change that upgrades the Go compiler can change speed, so it needs the NPS check and SPRT described for compiler upgrades in the [roadmap](docs/roadmap.md) (P8).

### 3.2 Scopes

The scope is optional but recommended. Use one of:

`chess` · `board` · `movegen` · `search` · `eval` · `nnue` · `tt` · `time` · `uci` · `bench` · `datagen` · `train` · `bot` · `lint` · `release` · `deps`

To add a scope, add it here and in `.githooks/commit-msg` in the same PR.

### 3.3 Subject line rules
- Imperative mood: "add null move pruning", not "added" or "adds".
- Starts with a lower-case letter, no full stop at the end.
- **The whole first line is at most 72 characters.**
- A `!` after the type or scope (`feat(uci)!: …`) marks a change that breaks something users rely on, such as removing a UCI option. Explain the break in the body.

### 3.4 Body
Explain **what changed and why**, not how; the diff shows how. Include parameter values, conditions and anything a reviewer would otherwise have to work out from the code.

### 3.5 Trailers: the evidence
Trailers go at the end of the message, one per line, in `Key: value` form.

| Trailer | Required when | Example |
|---|---|---|
| `Bench:` | **Every commit on `main`**, once the `bench` command exists (Roadmap Phase 0) | `Bench: 4372855` |
| `STC:` | The bench count changed | `STC: +12.40 ± 6.10 nElo, LLR 2.95 (-2.94, 2.94) [0.00, 5.00], 5240 games, 8+0.08` |
| `LTC:` | Search, pruning, time-management and `net` changes; any change that claims a gain at depth. While `[0, 10]` is allowed, only the search changes section 4 lists | `LTC: +9.80 ± 5.00 nElo, LLR 2.96 (-2.94, 2.94) [0.00, 5.00], 7012 games, 40+0.4` |
| `Base bench:` | The bench count changed. `sprt.sh` prints it with its result; add it by hand for an OpenBench result, from the base build's bench count | `Base bench: 4310228` |
| `NPS:` | `perf` commits, copied from `scripts/nps-ab.sh` (section 4) | `NPS: 6.20M → 6.85M (+10.5%), median of 7 interleaved rounds, spread 1.1%/0.9%, PGO off/off, logical CPU 2 (ProcessorAffinity)` |
| `Net:` | `net` commits | `Net: stone-3f9a1c0e2b7d.nnue` |
| `Data:` | `net` commits | `Data: lichess-2026-10 positions rescored at 5k nodes, 1.2B; self-play v0.7, 400M` |
| `Fixes:` | Fixes for a GitHub issue | `Fixes: #42` |

### 3.6 Example

```
feat(search): add null move pruning

Skip a move when the side to move can pass and still fail high.
Reduction R = 3 + depth / 4. Disabled when in check, when the side
to move has only pawns, and right after another null move.

STC: +32.10 ± 9.80 nElo, LLR 2.95 (-2.94, 2.94) [0.00, 5.00], 2468 games, 8+0.08
LTC: +28.40 ± 8.10 nElo, LLR 2.96 (-2.94, 2.94) [0.00, 5.00], 3104 games, 40+0.4
Base bench: 4310228
Bench: 4372855
```

### 3.7 Commits on branches
Branch commits are squashed away on merge, so they only need a valid first line (the hook checks it). `fixup!` and `squash!` commits are allowed on branches. **The PR title and description become the commit on `main`, and that commit has to meet every rule above.**

---

## 4. Evidence: what each change has to prove

**The bench count decides what testing a change needs.** The commit type doesn't.

| What the change does | Testing it needs |
|---|---|
| **Bench count unchanged** | None beyond CI. CI checks that the bench count matches `main`. |
| **Bench count changed, claims a gain** (most `feat`, `tune`, `net`) | **Gainer SPRT at STC**, bounds `[0, 5]` Elo. Search, pruning, time and `net` changes also need a **gainer SPRT at LTC** with the same bounds; while `[0, 10]` is allowed, only the search changes listed below do. |
| **Bench count changed, no gain claimed** (bug fixes, simplifications that remove code) | **Non-regression SPRT at STC**, bounds `[-5, 0]`. A change to `internal/search/` or `nets/` also needs one at LTC; while `[0, 10]` is allowed, only the search changes listed below do. |
| **`perf`** | Bench count unchanged, plus an `NPS:` trailer from `scripts/nps-ab.sh` (below). A claim of 10% or more, or a change to the TT or net memory layout, the GC, time checks or goroutines, also needs a **gainer SPRT at STC**. A setup-cost move (below) has its own evidence instead. |

- **The first search** has no earlier engine to test against, so CI waives the `STC:` line only when the base branch's bench count is exactly 0. That PR carries the first search's evidence instead, set out in the [roadmap](docs/roadmap.md) (Phase 2).
- **SPRT settings:** alpha = beta = 0.05 (LLR bounds ±2.94), on the SPRT book named in the roadmap (Phase 2 and P6). Time controls: STC 8+0.08, LTC 40+0.4. Hash: both engines play with 16 MB at STC and 64 MB at LTC; a base from before the transposition table rejects the setting and plays on. `scripts/sprt-settings.sh` holds these settings and the allowed bounds; `sprt.sh` and CI both read it, so a change to them is made there.
- **Sharing the machine with the Lichess bot:** the bot plays by day, and testing has the machine to itself otherwise, mostly at night.
  - **With the bot running,** a development SPRT at STC runs at concurrency 6, so the bot keeps a core. The load falls on both engines alike, so it costs resolution, not fairness.
  - **With the bot stopped:** every LTC, gauntlet block, `nps-ab.sh` run and release gate, and any SPRT of a change to memory footprint (TT size or layout, new tables) or to time management. Load on a shared cache favours the smaller build, and load on the clock blurs what a time-management change measures.
  - **A time loss, crash or stall** in a game played with the bot running is played again with the bot stopped before it counts against the engine.
  - **Every run records** whether the bot was running.
- **The SPRT book:**
  - A change's STC and LTC SPRTs are played on the same book. An SPRT started before a book switch finishes on the old book, and an SPRT that failed is never rerun on another book.
  - Results from different books are never compared or added together. A trailer that names no book was played on `8moves_v3.pgn`.
  - An LTC SPRT's PR description states its game draw rate: drawn games divided by games, from the `Games:` line of fastchess's results. fastchess's `DrawRatio` counts pairs that scored 1–1, not drawn games. These rates trigger the book calibration (Roadmap P6).
  - After a switch to an unbalanced book, a change to draw scaling, fortress or 50-move handling also needs a non-regression SPRT at STC, bounds `[-5, 0]`, on `8moves_v3.pgn`, because unbalanced openings rarely test defending equal positions.
- **SPRT model:** normalized Elo (nElo), with pentanomial statistics. Each opening is played twice, once with each colour, and the two games count as one pair. The bounds, and the Elo in the `STC:` and `LTC:` trailers, are in nElo.
- While the engine is below about 2500 CCRL (up to Roadmap Phase 4), gainer bounds of `[0, 10]` are acceptable, because early gains are large and wider bounds give results faster. They are `sprt_early_gainer_bounds` in `scripts/sprt-settings.sh`, which CI accepts and `sprt.sh` uses for a gainer. The PR that closes Phase 4 removes them from the allowed bounds and moves `sprt.sh`'s gainer to `[0, 5]`. That also ends the per-change LTC exemption below: CI chooses the paths that need an `LTC:` line by whether `[0, 10]` is allowed, so there is no second switch to forget.
- **Search changes while `[0, 10]` is allowed** need only their STC SPRT, gainer or non-regression, so simplifications are covered too. An LTC of a gain under 10 nElo takes one to four days of the 5800X and still can't tell 0 from +5 nElo: the SEE LTC of December 2026 stood at +4.3 ± 17.3 nElo after 1,558 games and 6.5 hours. The STC already resolves the gains worth having at this level, and the machine time is worth more spent on Phase 5. These still need their own `LTC:` line:
  - **CI requires it** for time management (`internal/search/limits.go`, `timecontrol.go`), the TT (`tt.go`, `ttrules.go`) and `nets/` (`sprt_early_ltc_paths`). Time allocation and how full the table gets depend on the clock, which STC can't show.
  - **Review requires it** for changes that are likely to gain at STC and lose at depth: pruning margins and depth thresholds (RFP, futility and LMP margins, null-move R by depth, any `depth >= N` condition), reduction formulas (LMR's table and any change to it), extensions (the check extension, later singular extensions), and any change that claims a gain at depth.
- **Batch LTC:** after every 3 merged changes to `internal/search/` that changed the bench count and skipped their own LTC, a gainer SPRT at LTC, bounds `[0, 10]`, of `main` against the last checked `main`, with the bot stopped, capped at 3,000 games: `sh scripts/sprt.sh ltc gainer <fastchess> <book.pgn> <last checked main> <out-dir>` from a worktree at the tip of `main`, stopped by hand at 3,000 games if it hasn't decided. If it passes, that `main` becomes the last checked one. If it fails, or hasn't passed by the cap, each change in the batch gets its own LTC, the most depth-sensitive first.
  - **The count is kept in the roadmap,** in Phase 4's **LTC batch** line: the last checked `main`, and the search changes merged since without their own LTC. A search PR that skips its LTC adds its title there in the same PR. The PR that records a batch result moves the checkpoint and empties the list.
  - The release gate is unchanged: a MINOR release passes its LTC `[0, 5]` against the previous release (section 7).
- **Running one:** `sh scripts/sprt.sh [--release] stc|ltc gainer|nonreg <fastchess> <book.pgn> <base-ref> <out-dir> [concurrency]` builds HEAD and the base with `GOAMD64=v3`, refuses uncommitted changes, plays the SPRT, checks the games for crashes, illegal moves and time losses, and prints the trailer. It tests a gainer at `[0, 10]`, allowed below about 2500 CCRL as above, and a non-regression change at `[-5, 0]`.
- **A release gate's SPRT uses `--release`** (section 7): it tests the builds users get, not fresh-profile ones. Each side is built as it ships, from its commit with Go's default profile: the committed `cmd/stone/default.pgo`, or none for a release that shipped without one, such as `v0.1.0`. A gainer is tested at `[0, 5]`. `builds.txt` names each side's profile as `default.pgo@` and the first 7 hex digits of its blob, or `off`. Nothing is profiled, so a base without `BenchmarkRun` is accepted.
- **Each side's PGO profile is fresh,** unless `--release` is given: a committed `cmd/stone/default.pgo` fits the code it was recorded on, so code a change adds or moves would run without its help while the base's runs with it, and the SPRT would favour the base. Before the games start, `sprt.sh` records a profile for each side: it compiles that commit's `internal/bench` tests, waits until the machine is idle, and records the CPU profile of `BenchmarkRun` over 60 runs (`PGO_RUNS`), as `make pgo` records the committed one, then builds with it.
  - **60 runs,** because the profile's own noise falls with its length. Fresh profiles of one commit gave builds whose bench NPS medians differed by up to 2.7% from 20 runs and by at most 1% from 60 runs (`nps-ab.sh --fresh-pgo`, 5 runs of each, 2026-12-11). A difference of 2% between the two sides is about 2 Elo, a large share of the `[0, 5]` bounds. A 60-run profile takes about a minute.
  - **Idle** means two consecutive 10-second samples with under half a core in use. After 10 minutes without that, `sprt.sh` refuses.
  - A commit without `BenchmarkRun` can't be profiled, so `sprt.sh` refuses it as a base.
  - A build from a fresh profile can't be rebuilt from its commit alone, so the output directory keeps both profiles (`stone-new.pgo`, `stone-base.pgo`) and both binaries, and `builds.txt` records each binary's SHA-256 and the load when its profile was recorded.
- Copy the trailer from `sprt.sh`, or the result lines from OpenBench, exactly. Don't round them or retype them.
- **What CI reads from the trailers:** when the bench count changed, every `STC:` and `LTC:` line must contain `LLR <llr> (<lower>, <upper>) [<elo0>, <elo1>]`, as `sprt.sh` prints it, and the time control as a whole item: `8+0.08` on an `STC:` line, `40+0.4` on an `LTC:` line. The LLR must be at least the upper bound, the LLR bounds must be `(-2.94, 2.94)`, and the Elo bounds must be `[0, 5]`, `[-5, 0]`, or `[0, 10]` while it is allowed. So a failed SPRT can't be a trailer: describe it in the PR's text instead. A squash merge can wrap a long trailer line, as the commits of #108 and #114 on `main` show (about 72 columns), so CI joins the lines that follow an `STC:` or `LTC:` line onto it, up to the next blank line or `Key:` line. OpenBench's result lines will need their own case in this check when OpenBench is set up.
- **When CI requires an `LTC:` line:** when the bench count changed and the change touches a path in `sprt_ltc_paths` of `scripts/sprt-settings.sh`, any file under `internal/search/` (search, pruning and time management) or `nets/`, as `git diff --no-renames` lists the files (`scripts/ci/changed-files.sh`). While `[0, 10]` is in the allowed bounds, `sprt_early_ltc_paths` applies instead: the time-management and TT files, and `nets/`. A path ending in `/` covers its directory; any other names one file. Review checks the other changes that need one: while `[0, 10]` is allowed, the depth-sensitive search changes listed above, and at any time a change outside those paths that claims a gain at depth.
- **The base the SPRT played against:** `sprt.sh` prints `Base bench: <nodes>`, the base build's bench count, after the trailer. Copy it too. For an OpenBench result, add the line by hand with the bench count of the test's base. When the bench count changed, CI requires the line and fails if it differs from the base branch's count, because then `main` has gained a change to the bench count since the SPRT and the result is stale. Rebase and rerun (section 5).
- An SPRT that fails can't be rerun until it passes. Change the idea, then test again.

**Speed** is measured by comparing two builds' `stone bench` on one machine, at the same time:

```sh
sh scripts/nps-ab.sh [--concurrent <processes>] [--fresh-pgo] <base-ref> <out-dir> [control-ref]
```

- **What it does:** it builds HEAD, the base and the optional control with `GOAMD64=v3` and `-trimpath`, and refuses uncommitted changes. It runs one warm-up round, then 7 rounds (`NPS_ROUNDS`, at least 7). Each round runs every build once, and the order is reversed every other round, so drift in clock speed and temperature falls on every build alike. The shell and its runs are pinned to one logical CPU (`NPS_CORE`, default 2).
- **What it refuses:**
  - builds whose bench counts differ, because a `perf` change keeps the count;
  - a build whose runs spread by more than 2%, (max − min) / median. Find the noise, such as other programs, power settings or thermal limits, rather than adding rounds.
- **When it prints the trailer:** only if HEAD is faster, by at least 2% or, with a control, by at least twice the control's change. Copy the `NPS:` line exactly.
- **Run it on an idle machine,** with no SPRT, gauntlet, engine, build or test running.
- **Placement control, for gains under 2%:** moving unchanged hot code shifts bench speed by 1–2%, so a small gain can be code placement. The control is the base plus a change to cold code only, such as a longer error message, given as `control-ref`. It is measured in the same interleaved rounds, and the gain must be at least twice the control's change in either direction.
- **Footprint check:** a change that grows the memory or code footprint also runs `--concurrent 7`, and both `NPS:` lines go in the description. This covers a TT or table size, new lookup tables, net weights, and large code growth, PGO included. The 7 bench processes, unpinned, share the L3 cache the way 7 concurrent SPRT games do. A gain that holds for one process can vanish there. It runs `stone bench 256`, a 256 MB hash, so the table is far larger than the cache, as in games; a base from before the transposition table ignores the size.
- **Setup-cost moves:** a `perf` change whose only effect is to move a one-time cost, such as allocating, zeroing or first touching memory, out of timed search into setup (engine start, `setoption`, or `bench` before its timer) proves itself with the following, instead of the trailer and SPRT rules above, and needs no SPRT whatever the trailer's size:
  - the bench count unchanged;
  - the `--concurrent 7` `NPS:` trailer, with the 1-process run's medians beside it. That run may be neutral and print no trailer, but HEAD's median must not be below the base's by more than the larger of the two spreads;
  - `isready` timed from `setoption name Hash` to `readyok`, before and after, as the median of at least 5 runs, at 16 MB (the default and STC), 64 MB (LTC), 128 MB (gauntlet), 256 MB (Lichess) and 1 GB, which must answer in under 1 s;
  - a test that `isready` is answered only after the moved setup has finished, so its cost lands before the clock starts;
  - if it touches allocation or the table itself, `scripts/evidence.sh stress` (500 games of Stone against itself at 10+0, default Hash) and `scripts/evidence.sh stress-1mb` (150 such games at 1 MB), with no crash, illegal move or time loss.

  It covers no change to code reached from `Search`, to `internal/bench`, to what memory is used (its size or layout), to the GC or to goroutines: each of those keeps its own rule. It shares its PR with no other `perf` change, and the PR claims no Elo. Review checks the diff against these limits; CI checks only the bench count.
- **The PGO profile:** each build uses the `cmd/stone/default.pgo` committed with it, if any, and the trailer names each side's profile by its blob. A PR that regenerates the profile says so.
  - With `--fresh-pgo`, each build gets a fresh profile, recorded the way `sprt.sh` records one, and the trailer names it `fresh@` and the first 7 hex digits of its SHA-256. Use it for a `perf` change that moves hot code, which the committed profile doesn't fit.
  - **Profile noise:** `nps-ab.sh --fresh-pgo HEAD <out-dir> HEAD` builds HEAD three times, each from its own fresh profile, and measures them interleaved. Each build's median is printed before the claim checks, which then fail, as they should for identical code. The spread of those medians across runs is the noise a fresh profile adds.
- **Microbenchmarks** support a claim but don't replace the trailer. Compare `go test -bench <name> -count=10` outputs with `go tool -modfile=tools/go.mod benchstat old.txt new.txt`.

**The gauntlet** estimates Stone's CCRL Blitz rating against reference engines with published CCRL ratings, the anchors (Roadmap P6). It is required at every MINOR release gate (section 7) and at each phase exit, and optional at a PATCH release gate. In Phase 4 it also runs whenever the SPRT gains passed since the last gauntlet add up to about +100 nElo, or a month has passed. After a switch to an unbalanced SPRT book, that +100 is multiplied by the nElo ratio of the calibration's STC time-odds probe, because the same change shows more nElo there. A gauntlet runs before the switch lands, so no sum spans two books. It runs again after any change of hardware, OS, fastchess or anchors.

```sh
sh scripts/gauntlet.sh [--release] --size routine|exit [--only <slug>[,<slug>...]] <fastchess> <book.pgn> <engines.tsv> <stone-ref> <run-dir>
```

- **The engine list** is a tab-separated file kept outside the repository: Stone first, then each anchor with its CCRL Blitz rating, CCRL error, SHA-256, path and UCI options (`internal/gauntlet`). Use every approved anchor within 350 of the current estimate, adding the nearest other anchors until there are at least four, with at least one 100 or more above the estimate and one 100 or more below it.
- **Conditions:** 75+0.6: CCRL's 2'+1" divided by an estimated speed factor of 1.6 for this machine against CCRL's reference CPU. Concurrency 7. Hash 128 MB, threads 1, no tablebases, no adjudication, other options at their defaults, Stone's Move Overhead included. The engine list sets `Hash=128` for every anchor and for every engine with a Hash option, and `Threads=1` for every engine with a Threads option, so that no default stands in for them; the script refuses a list that doesn't. The Phase 2 book, `8moves_v3.pgn`, with a fixed seed gives every anchor, and every gauntlet, the same openings, each played with both colours. The gauntlet stays on that book whatever book SPRTs use, because a CCRL-comparable estimate needs balanced openings, the same every time.
- **Stone's PGO profile is fresh,** unless `--release` is given: every gauntlet builds Stone from a fresh profile of its commit, recorded the way `sprt.sh` records one: at idle, from 60 bench runs (`PGO_RUNS`). The committed `cmd/stone/default.pgo` is fitted to older code, while fresh-profile builds of one commit agree within the profile noise that `nps-ab.sh --fresh-pgo` measures. The run directory keeps the profile, `build/stone-<commit>.pgo`, and `build/stone-<commit>.pgo.txt` records its bench runs and the load when it was recorded. A later call rebuilds Stone from that profile and refuses another `PGO_RUNS`; `identity.txt` names the profile by its SHA-256 and its bench runs.
- **A release gate's gauntlet uses `--release`** (section 7): Stone is built as it ships, from its commit's committed `cmd/stone/default.pgo`, and a commit without one is refused, because the gate must measure the shipped build. The run directory keeps a copy of that profile as `build/stone-<commit>.pgo`, and `identity.txt` records `profile-runs committed`. A run keeps the mode it started with: a later call that adds or drops `--release` is refused before Stone is rebuilt.
- **Size:** `routine` is 125 pairs per anchor, for the baseline, rechecks and MINOR gates; `exit` is 200 pairs, for phase exits. The size is fixed before the run starts.
- **Blocks:** each anchor is one fastchess match in `<run-dir>/<slug>/`, so blocks can be played in separate idle windows with `--only`. A later call resumes the same run directory and skips the valid blocks. It refuses if Stone, its profile, the engine list, the book, fastchess or the size has changed, because `identity.txt` must be identical in every block. A block starts only on an idle machine, with no engine (any anchor's binary, any program in the anchors' common folder, or Stone included), fastchess, cutechess-cli, c-chess-cli, Python, Go, compiler, linker, linter or test process running, and the machine must stay idle for the whole block: the script samples it every 60 s. Keep the anchors in one folder below the root; the script refuses otherwise. Stop lichess-bot before a block: its games start Stone from another path, which makes the block invalid. `block.txt` records the start, the end, both checks and every sample. Another engine in a sample or at a check makes the block invalid, and it is replayed, as does more than 3 minutes between samples (sampling stopped, or the machine slept), or a check or sample that listed no process at all (ps failed or its listing was cut short; a running machine always lists the sampler). The run's own Stone still running after its block means Stone may not have exited on quit: the block is replayed, and if it happens again, fix Stone. The block's own anchor still running after its block did not exit on quit: the block is replayed. Python, Go or test processes give a REVIEW line, asking for the block's games to be read before publishing.
- **Validity:** Stone has no crash, illegal move, time loss or stall, and each anchor's faults are at most 1% of its block (2 of 250 games, 4 of 400). A fault that Stone won is the anchor's. Any other fault is Stone's until the block's `faults.tsv` records it as the anchor's or external, after someone has read the log. An external fault replays only its block. A Stone fault means fixing Stone and starting a new run directory.
- **The estimate** prints after every call, but only once every block is valid. Never replay, extend or resize a run because of its number.

---

## 5. Pull requests and merging

- **PR title = the commit's first line.** It follows section 3, and CI checks it.
- **PR description = the commit body plus trailers.** When the PR is squash-merged, the description becomes the commit message on `main`.
- **Squash merge only.** Each PR becomes exactly one commit on `main`, so `main`'s history is a list of tested changes.
- **Before merging, rebase on `main`** if `main` has moved. An SPRT result is only valid against the `main` it was tested against. If `main` gained a strength change in the meantime, rerun the test.
- **Before a PR is handed over for merging, update it from current `main` and rerun `stone bench`**, correct its `Bench:` line, and if the base's bench count has changed, rerun its SPRT so that its `Base bench:` line names the new base; PRs that change the bench count are handed over one at a time.
- **Docs-only and tooling PRs** also go through a PR, and also need a `Bench:` line. A docs-only PR takes CI's docs lane, which skips the code checks (section 9); the `bench-line` check still runs. If the line is missing, its error message gives the number to add.
- **Don't add `Co-authored-by:` lines to the description.** GitHub adds them itself from the branch commits when it squash-merges.

---

## 6. Versions

Versions take the form **`vMAJOR.MINOR.PATCH`**, following [SemVer](https://semver.org/) but with meanings suited to a chess engine:

| Part | Goes up when |
|---|---|
| **MAJOR** | A milestone with written criteria (Roadmap section 3). **`v1.0.0`** is the first release with the Texel-tuned HCE and its draw scale factors. **`v2.0.0`** is the first release whose evaluation is an NNUE that beats the last HCE release. **`v3.0.0`** is the first release at the top-100 goal: ≥ 3550 estimated CCRL Blitz and ≥ 3480 CCRL 40/15 on one CPU. A MAJOR release passes the MINOR gate plus an exit-size gauntlet. Changes of network architecture are MINOR releases. |
| **MINOR** | A release that **beats the previous release in testing** (section 7). |
| **PATCH** | A fix-only release that makes no strength claim, such as a crash, UCI or time-loss fix. It must pass a non-regression test against the previous release. |

- **Release candidates:** `vX.Y.Z-rc.N`, tagged on `main` while the release gate runs.
- **Version stamping:** the Go toolchain stamps the version into every build from git, and the engine reports it in its UCI `id name`:
  - `0.4.0` on a tagged commit;
  - a pseudo-version such as `0.4.1-0.20270102150405-abcdef123456` between tags;
  - a `+dirty` suffix when there are uncommitted changes.
- **The first release, `v0.1.0`,** is cut when the engine first plays complete games on Lichess (Roadmap Phase 2).
- **From `v2.0.0` on, the Go module path ends in the MAJOR version** (`/v2`, `/v3`), changed in its own PR before the MAJOR's first candidate. Go ignores a `v2` or later tag otherwise, and the binary would report the wrong version.

---

## 7. Releases: the gate

A release happens only after these steps pass, in this order:

1. **Stop the Lichess bot** gracefully ([README](README.md#stop)), so that the gate's games have the machine to themselves.
2. **Refresh the PGO profile:** run `make pgo` on the tip of `main` and commit `cmd/stone/default.pgo` in a `build` PR. Its description carries the output of `scripts/nps-ab.sh` against `main`, once on one process and once with `--concurrent 7` (section 4). Merge it unless a run shows the new profile slower by more than 2%; then keep the old one.
3. **Tag a candidate:** `vX.Y.Z-rc.1` on the tip of `main`. `main` is then frozen: no merges until the release tag.
4. **Run the gate** on the candidate's build:
   - **Strength test against the previous release:**
     - **MINOR:** gainer SPRT at **LTC**, bounds `[0, 5]`, against the previous release's tag: `sh scripts/sprt.sh --release ltc gainer`.
     - **PATCH:** non-regression SPRT at STC, bounds `[-5, 0]`: `sh scripts/sprt.sh --release stc nonreg`.
   - **Gauntlet**, required for MINOR and optional for PATCH: `sh scripts/gauntlet.sh --release --size routine`, or `--size exit` when the release closes a phase, against the reference engines (section 4), to update the estimated CCRL Blitz rating (Roadmap P6).
   - **Stress test:** at least 500 games at a short time control with no increment (such as 10+0), with **zero** crashes, illegal moves or time losses. The games of the strength test and the gauntlet must also have none by Stone; an anchor's faults follow section 4.
5. **Tag the release:** only after the owner says "release it", the team writes the release notes to a file, in the format below with the gate's figures, and tags the latest candidate's commit with them. The tag is annotated, its message is the notes, and it is pushed with plain git:
   ```sh
   git tag -a --cleanup=verbatim -F <notes-file> vX.Y.Z 'vX.Y.Z-rc.N^{commit}'
   git push origin vX.Y.Z
   ```
   `--cleanup=verbatim` keeps the notes' `##` headings, which git otherwise strips as comments. `^{commit}` tags the candidate's commit, not its tag. Pushing the tag ends the freeze.
6. **Pushing the tag publishes the GitHub Release.** The `release` workflow (`.github/workflows/release.yml`) first runs `scripts/ci/check-release.sh`, which checks that:
   - the tag is annotated, tags a commit and its commit is on `main`;
   - the tag points to the same commit as the latest candidate;
   - that commit's `Bench:` line matches the bench of the built binary;
   - the tag message starts with `## [X.Y.Z]` and has a `### Strength` heading, which a tag made without `--cleanup=verbatim` lacks.

   It then builds the linux/amd64 and windows/amd64 binaries with `make release VERSION=vX.Y.Z` (`GOAMD64=v3`, with PGO from `cmd/stone/default.pgo`), and `scripts/ci/check-pgo.sh` checks that every binary was built with the profile. The version is pinned to the release tag because the candidate's tag is on the same commit. It publishes the binaries with a `SHA256SUMS` file, and uses the tag message, which names the embedded net, as the release notes. If a check fails, nothing is published: delete the tag, fix the problem, and tag again.
7. **Deploy:** restart the Lichess bot on the new binary. Then watch the first games for errors.
8. **Record the strength:** a `docs` PR adds the release's row to the release strength table in the [roadmap](docs/roadmap.md) (section 3), with the figures from its notes.

If any step fails, the freeze ends: fix the problem on `main`, then start again from step 2 with the next candidate, `-rc.2`.

### Release notes format
The release notes follow [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), with a strength section first:

```markdown
## [0.5.0] - 2027-03-14

### Strength
- vs v0.4.0: +48.2 ± 7.3 nElo at LTC (SPRT passed, 3120 games)
- Estimated CCRL Blitz: 2480 ± 22 (our gauntlet, 1,600 games, 95%; not a CCRL rating; the ± leaves out systematic error)
- Net: stone-3f9a1c0e2b7d.nnue

### Added
- Null move pruning (#31)
- Late move reductions (#33)

### Fixed
- Castling rights not cleared when a rook is captured (#35)
```

Write it from `git log vPREV..HEAD --oneline`, grouped by type: `feat` goes under Added; `tune`, `net` and `perf` under Changed; `fix` under Fixed. Leave out `docs`, `ci`, `chore`, `test` and `tools` unless users would notice the change.

---

## 8. Network files

- **Name:** `stone-<first 12 hex digits of SHA-256>.nnue`. The name identifies the exact file.
- **Location:** `nets/`, embedded into the binary with `go:embed`. Nets under 10 MB are committed normally. Once nets grow past 10 MB, they are stored with Git LFS.
- Every `net` commit carries `Net:` and `Data:` trailers, so the training data behind any release can be traced (Roadmap P4).

---

## 9. How the rules are enforced

| Layer | What it checks | Setup |
|---|---|---|
| **Local hook** `.githooks/commit-msg` | Commit first line: type, scope, format, length | Once per clone: `git config core.hooksPath .githooks` |
| **CI** `.github/workflows/pr-title.yml` | PR title, using the same script as the hook | Automatic |
| **Repository rules** `internal/conventions` | Where Go code lives, the comment rule, `doc.go` in every package, the package layers, banned catch-all names ([AGENTS.md](AGENTS.md)) | Runs with `go test ./...` |
| **Lint** [.golangci.yml](.golangci.yml) | golangci-lint, pinned in `tools/go.mod`: formatting, complexity limits, errors, exhaustive switches, forbidden calls | `go tool -modfile=tools/go.mod golangci-lint run ./...` |
| **CI** `.github/workflows/ci.yml` | Lint; `go vet` for linux/amd64 and darwin/arm64, and a darwin/arm64 build, so pure-Go fallbacks of amd64 assembly build (`make vet`); tests with the race detector, the deep perft set (`make perft-deep`), linux and windows builds. **Lanes** (`scripts/ci/lane.sh`): a change whose every file is under `docs/` or `.claude/`, or is a Markdown file at the root, and none is a `.go` file, `go.mod`, `go.sum` or under a `testdata/` directory, takes the docs lane, which skips these checks. Every other change, any error and an empty diff take the full lane. The required `ci` check passes only if the lane was chosen and every job passed, or was skipped in the docs lane (`scripts/ci/verdict.sh`). Main gets a full run every night. | Automatic |
| **CI** `.github/workflows/bench-line.yml` | On every PR, including edits of its description, and every push to `main`: benches the head and the base, checks that the `Bench:` line matches the head's count, and, when the count differs from the base, requires a passing `STC:` line with allowed bounds (section 4), an `LTC:` line too if it touches a path that needs one (section 4), and a `Base bench:` line equal to the base's count (`scripts/ci/check-bench.sh`). The base is the merge ref's first parent for a PR and the previous commit for a push (`scripts/ci/base.sh`). | Automatic |
| **CI** `.github/workflows/release.yml` | On a pushed `vX.Y.Z` tag: the release rules of section 7 (`scripts/ci/check-release.sh`), then the binaries, `SHA256SUMS` and the GitHub Release | Automatic |
| **GitHub settings** (owner sets these once) | See the list below | GitHub repository settings |

GitHub settings for `main`:
- **Settings → General → Pull Requests:** allow **squash merging only**. Set the default commit message to **"Pull request title and description"**. Turn on **"Automatically delete head branches."**
- **Settings → Rules → Rulesets** (or Branches → branch protection) for `main`:
  - Require a pull request before merging.
  - Require status checks to pass: `pr-title`, `ci` and `bench-line`.
  - Require linear history.
  - Block force pushes and deletions.
