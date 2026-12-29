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
| `STC:` | The bench count changed, or time management did, unless a `Play unchanged:` line applies | `STC: +12.40 ± 6.10 nElo, LLR 2.95 (-2.94, 2.94) [0.00, 10.00], 5240 games, 8+0.08` |
| `LTC:` | The LTC guard (section 4): changes to the TT, time management, the net's inference or the net file (`internal/eval/nnue/`), non-regression changes to `internal/search/`, our own ideas and tuned constants | `LTC: +2.10 ± 9.00 nElo, LLR 2.95 (-2.94, 2.94) [-10.00, 0.00], 2210 games, 40+0.4` |
| `LTC-exempt:` | Instead of `LTC:`, for a gainer that adds one standard search feature to `internal/search/`, adds one term to the hand-written evaluation, or refits its existing weights, or for a change to `internal/search/` that alters play only once the root's result is proven (section 4) | `LTC-exempt: standard null move pruning`, `LTC-exempt: standard evaluation weight fit`, `LTC-exempt: decided at the root` |
| `Base bench:` | `STC:` is required. `sprt.sh` prints it with its result; add it by hand for an OpenBench result, from the base build's bench count | `Base bench: 4310228` |
| `Play unchanged:` | Instead of SPRT evidence, when the bench count is unchanged and the change touches a file the bench is blind to (`sprt_bench_blind_paths`, section 4) without altering play, or when only the bench itself changed (section 4) | `Play unchanged: moves the root search into its own function` |
| `NPS:` | `perf` commits, copied from `scripts/nps-ab.sh` (section 4) | `NPS: 6.20M → 6.85M (+10.48% ± 0.40%), 15 paired rounds of samples of at least 2 s, 95% interval, PGO off/off, logical CPU 2 (ProcessorAffinity)` |
| `Net:` | `net` commits | `Net: stone-3f9a1c0e2b7d.nnue` |
| `Data:` | `net` commits | `Data: self-play v1.0.0, 100M positions at 5k nodes; generated endings, 1M` |
| `Fixes:` | Fixes for a GitHub issue | `Fixes: #42` |

### 3.6 Example

```
feat(search): add null move pruning

Skip a move when the side to move can pass and still fail high.
Reduction R = 3 + depth / 4. Disabled when in check, when the side
to move has only pawns, and right after another null move.

STC: +32.10 ± 9.80 nElo, LLR 2.95 (-2.94, 2.94) [0.00, 10.00], 2468 games, 8+0.08
LTC-exempt: standard null move pruning
Base bench: 4310228
Bench: 4372855
```

### 3.7 Commits on branches
Branch commits are squashed away on merge, so they only need a valid first line (the hook checks it). `fixup!` and `squash!` commits are allowed on branches. **The PR title and description become the commit on `main`, and that commit has to meet every rule above.**

---

## 4. Evidence: what each change has to prove

**The bench count decides what testing a change needs,** except for time management, which the bench can't see. The commit type doesn't.

| What the change does | Testing it needs |
|---|---|
| **Bench count unchanged** | None beyond CI, unless the change touches a file the bench is blind to (below). CI checks that the bench count matches `main`. |
| **Bench count unchanged, play changed** (time management) | The same SPRTs as a change to the bench count: a gainer or a non-regression SPRT at STC, and the **LTC guard** where it is required below. |
| **Bench count unchanged, play changed once the root's result is proven** (stopping on a proven mate) | A gainer or a non-regression SPRT at STC, and the **LTC exemption for a change decided at the root** (below) instead of the LTC guard. |
| **Bench count changed, claims a gain** (most `feat`, `tune`, `net`) | **Gainer SPRT at STC**, bounds `[0, 10]`, at most 8,000 games. The **LTC guard** too where it is required below; a standard search feature, an evaluation term or a refit of the evaluation's weights can claim the **LTC exemption** instead. |
| **Bench count changed, no gain claimed** (bug fixes, simplifications that remove code) | **Non-regression SPRT at STC**, bounds `[-10, 0]`, at most 8,000 games. A change to `internal/search/`, `internal/eval/nnue/` or `nets/` also needs the **LTC guard**. |
| **Bench count changed by the bench itself** (its depth or positions) | No SPRT: a `Play unchanged:` line with the old bench's count (below). |
| **`perf`** | Bench count unchanged, plus an `NPS:` trailer from `scripts/nps-ab.sh` (below). A claim of 10% or more, or a change to the TT or net memory layout, the GC, time checks or goroutines, also needs a **gainer SPRT at STC**. A setup-cost move (below) has its own evidence instead. |

- **What the bench is blind to:** it searches to a fixed depth with no clock, from a fresh table, and reaches few mates and fewer draws by rule, so a change to what it never meets leaves its count alone. When the count is unchanged and the change touches a file in `sprt_bench_blind_paths`, CI asks for the evidence a changed count needs. The files, in `internal/search/`, and what the bench can't show of each:
  - `limits.go` and `timecontrol.go`: how the clock is spent;
  - `searcher.go`: when a timed search stops deepening;
  - `ttrules.go`: when the table's scores are trusted: mate scores shifted by ply, no cutoff once the fifty-move clock reaches 90 plies, none from a stored mate longer than the plies left before the fifty-move limit, and none in a repeated position;
  - `tt.go`: replacement and ageing over a game, and a full table, because the bench never fills or ages it;
  - `score.go`: the mate scores and their bound (`MateBound`, `MateIn`);
  - `pv.go` and `pvwalk.go`: the principal variation and its walk, which verify a proven mate.
  - A change there that can't alter play, such as a refactor, carries one line instead: `Play unchanged: <reason>`. CI refuses the line when its reason has fewer than three words, or when the bench count changed for any reason but the next one. It can't tell a true reason from a false one, so review checks the reason against the diff, and asks for the SPRT if the diff doesn't bear it out.
  - A `Base bench:` line can't show that `main` has moved on when both counts are the same, so review compares the base commit in the SPRT's `builds.txt` with `main`.
- **A change to the bench itself,** such as its depth or its positions, alters the count without altering play. It needs no SPRT, and its PR changes nothing else.
  - **What CI requires:** every changed file is in `internal/bench/` (`sprt_bench_path`), a `_test.go` file, a file in `docs/` or a Markdown file at the root, and a line such as `Play unchanged: the old bench still counts 240721` gives the base's count. With no other file changed, the engine's search is the base's, byte for byte.
  - **What the author does:** run the new code with the old bench's settings and report the count, which must be the base's. Review checks that the bench code changes only what the bench searches.
  - **When to merge it:** with no SPRT running or waiting to merge, because an SPRT's `Base bench:` line no longer matches `main` afterwards and CI then calls its result stale. `nps-ab.sh` can't compare a commit from before the change with one from after it.
- **The first search** has no earlier engine to test against, so CI waives the `STC:` line only when the base branch's bench count is exactly 0. That PR carries the first search's evidence instead, set out in the [roadmap](docs/roadmap.md) (Phase 2).
- **SPRT settings:** alpha = beta = 0.05 (LLR bounds ±2.94), on the SPRT book named in the roadmap (Phase 2 and P6). Time controls: STC 8+0.08, LTC 40+0.4. Hash: both engines play with 16 MB at STC and 64 MB at LTC; a base from before the transposition table rejects the setting and plays on. `scripts/sprt-settings.sh` holds these settings, the bounds, the game caps, the paths that need the LTC guard, the paths the bench is blind to, the path of the bench itself and the batch size; `sprt.sh`, `ltc-batch.sh` and CI all read it, so a change to them is made there.
- **Sharing the machine with the Lichess bot:** the bot plays by day, and testing has the machine to itself otherwise, mostly at night.
  - **With the bot running,** a development SPRT at STC runs at concurrency 6, so the bot keeps a core. Its games are not pinned (below), so both engines search slower than with the bot stopped. The load falls on both engines alike, so it costs resolution, not fairness.
  - **With the bot stopped:** every LTC, gauntlet block, `nps-ab.sh` run and release gate, and any SPRT of a change to memory footprint (TT size or layout, new tables) or to time management. Load on a shared cache favours the smaller build, and load on the clock blurs what a time-management change measures.
  - **A time loss, crash or stall** in a game played with the bot running is played again with the bot stopped before it counts against the engine.
  - **Every run records** whether the bot was running. `sprt.sh` prints `lichess-bot at the start:` and `lichess-bot at the end:` with `running`, `stopped` or `unknown`, and `nps-ab.sh` refuses to run beside it. The check in `scripts/machine.sh` finds the bot by `lichess-bot` in its command line, or on Windows in its program's path, so the bot runs from a folder of that name.
- **One game per physical core, with the bot stopped:** when the bot is stopped, `sprt.sh` and `gauntlet.sh` pass fastchess `-use-affinity`, which pins each game's engines to a physical core of its own. Left to itself, Windows 11 packs single-threaded engines onto both logical CPUs of its preferred cores while others sit idle: on the 5800X at concurrency 7, Stone searched 2.64M nodes a second unpinned and 3.52M pinned, 33% faster (2026-12-28, two runs of each, 66 games a run at 8+0.08, with no time loss pinned or unpinned).
  - **When the games are not pinned:** with the bot running or its state unknown, because the bot isn't pinned and could land on a pinned game's core, and on macOS, where fastchess can't pin. The scripts then play exactly as before, and say why.
  - **Refusals:** pinned, both scripts refuse a concurrency above the number of physical cores, or a machine whose cores they can't count. `scripts/machine.sh` counts them with `lscpu` on Linux and the processors' `NumberOfCores` on Windows.
  - **Records:** `sprt.sh` prints a `placement:` line. The gauntlet decides the placement again before each block and writes it into the block's `speed.txt`. It records `placement pinned` or `placement unpinned` in `identity.txt`, so pinned and unpinned blocks are never added together, and a block that would be placed differently from the run's is not started.
  - **Every anchor's speed is checked pinned:** pinning confines all of an engine's threads to the game's core, a Go engine's garbage collector included. Stone is faster pinned, as above, but before an anchor plays its first pinned block, a short match against Stone pinned and another unpinned compare its NPS; an anchor more than 5% slower pinned is reported, and doesn't play pinned blocks until the owner decides.
- **Both engines' speed is recorded:** `sprt.sh` prints a `match NPS:` line after the games, and each gauntlet block writes one into its `speed.txt` and prints it. `scripts/match-nps.sh` reads it from fastchess's events: each engine's nodes over its thinking time, on moves of at least 20,000 nodes and 50 ms, so short moves and book moves don't count. Compare it with earlier runs of the same engines before reading a result: a slow machine changes what a time control means.
- **The SPRT book:**
  - A change's STC and LTC SPRTs are played on the same book. An SPRT started before a book switch finishes on the old book, and an SPRT that failed is never rerun on another book.
  - Results from different books are never compared or added together. A trailer that names no book was played on `8moves_v3.pgn`.
  - An LTC SPRT's PR description states its game draw rate: drawn games divided by games, from the `Games:` line of fastchess's results. fastchess's `DrawRatio` counts pairs that scored 1–1, not drawn games. These rates trigger the book calibration (Roadmap P6).
  - After a switch to an unbalanced book, a change to draw scaling, fortress or 50-move handling also needs a non-regression SPRT at STC, bounds `[-10, 0]`, on `8moves_v3.pgn`, because unbalanced openings rarely test defending equal positions.
- **SPRT model:** normalized Elo (nElo), with pentanomial statistics. Each opening is played twice, once with each colour, and the two games count as one pair. The bounds, and the Elo in the `STC:` and `LTC:` trailers, are in nElo.
- **Bounds and game caps:** every development SPRT is 10 nElo wide, a gainer at `[0, 10]` and a non-regression test at `[-10, 0]`, and stops at a cap: 8,000 games at STC and 3,000 at LTC. The rule is permanent. We don't have the machines to prove small gains: they take the longest to test, and showing that a true +3 nElo is above 0 takes about 36,000 STC games, a day of the 5800X. So testing deliberately spends less on minor improvements, and most changes that small are rejected by design. A model of the capped gainer at STC (normal approximation, not measured) passes a true 0 about 10% of the time, +5 about 50%, +10 about 90% and a true −5 under 1%; it costs at most about 5.4 hours of the 5800X at concurrency 7.
- **Passing:** an SPRT passes when its LLR reaches the upper bound, 2.94. A gainer at STC and the LTC guard also pass at the cap, when they played exactly the cap's games and their LLR is above 0: the estimate is then above the bounds' midpoint, +5 nElo for a gainer and −5 nElo for the guard. A non-regression test at STC never passes at the cap, so a change that may lose 5 nElo isn't let through on its first test. Any other ending fails.
- **A change that fails, or reaches the cap without passing, returns only as a changed idea.** No test is extended or rerun, and failed changes are not bundled together for a retest.
- **The LTC guard** checks that a change doesn't lose at depth what it gained at STC: a non-regression SPRT at LTC, `[-10, 0]`, capped at 3,000 games, played after the STC passes, with the bot stopped. It passes at the cap with an LLR above 0: by then the change has passed its STC, and the guard looks for a loss at depth, not for proof of no loss. A simulation of the capped guard (normal approximation, not measured) passes a true 0 about 78% of the time and a true −10 about 22%; after a non-regression STC, the two together pass a true −10 under 1% of the time and a true −5 about 12%. It is required:
  - **by CI** for changes to the TT (`internal/search/tt.go`, `ttrules.go`), time management (`limits.go`, `timecontrol.go`), the net's inference and the net file (`internal/eval/nnue/`), whatever an exemption says (`sprt_ltc_paths`). How full the table gets and how the clock is spent depend on the time control, and a net stays, unlike the hand-written terms it replaces;
  - **by CI** for a non-regression change to `internal/search/`, unless it is decided at the root (below), and for any change there that carries no exemption;
  - **by CI** for a gainer to `internal/eval/` that carries no exemption. A non-regression change there needs only its STC;
  - **by review** for our own ideas, for constants we tuned or chose beyond a standard version, every SPSA result included, and for singular extensions. Weights fitted to the hand-written evaluation are covered by the batch guard instead.
- **The LTC exemption:** a gainer to `internal/search/` that adds one standard search feature, such as LMR, LMP, reverse futility pruning, futility pruning, SEE pruning or a check extension, can carry `LTC-exempt: standard <feature>` instead of an `LTC:` line.
  - The line names the feature in plain words and nothing else: no engine names and no references, in the line or anywhere in the PR, because we don't encourage reading other engines' code. CI checks its form: `standard`, then words of letters, digits and hyphens, at most 72 characters in all.
  - Review checks the claim: the grandmaster consultant ([AGENTS.md](AGENTS.md), Team) confirms that the feature is standard and that its constants are conservative: set by our own reasoning, and on the cautious side for our evaluation's scale.
  - One feature per PR. A later change to those constants is a tuned constant and needs the guard. A non-regression change can't claim a standard exemption.
  - **The hand-written evaluation:** a gainer that adds one term carries `LTC-exempt: standard <term>`, and one that refits the existing weights carries `LTC-exempt: standard evaluation weight fit`. Either covers every weight fitted in that PR, the other terms' weights included. The net replaces these terms, so we accept that a batch can hide one that loses at LTC while the others gain.
- **The LTC exemption for a change decided at the root:** a change to `internal/search/` that alters play only once the root's result is proven, such as stopping a timed search on a proven mate, can carry exactly `LTC-exempt: decided at the root` instead of an `LTC:` line. The guard tests play at depth, and such a change plays the same as its parent wherever the result is still open. A gainer and a non-regression change can both claim it.
  - **The proof is one the code checks:** a principal variation verified to end in mate, or a tablebase result at the root. A score threshold or a mate score the code has not verified is not a proof.
  - **Play changes only after the proof exists:** the bench count is unchanged, which CI checks, and the record of timed decisions (`internal/search/testdata/timed-decisions.txt`) changes only on positions whose result is proven, which review checks in its diff.
  - **The change is not inside the tree:** it never covers how a mate or a tablebase result is found, such as extensions, pruning guards, the TT's mate scores or a tablebase probe below the root, nor the code that verifies the proof, or the guards that make a side being mated search every reply. CI refuses the exemption for a change to the proof's code (`sprt_proof_paths`: the principal variation and its walk, and the mate scores) or to any path in `sprt_ltc_paths`. Those need the guard. An unchanged bench count doesn't show this, because the bench reaches few mates: review checks that the diff changes nothing the search runs before the proof exists.
  - **Its edge cases have tests, by the proof's kind:** for a mate, a mate in one and a mate that lands on or beyond the fifty-move limit; for a tablebase result at the root, a cursed win or a blessed loss, and a root whose distance to zeroing exceeds the plies left.
  - It still needs its STC and review, the grandmaster consultant's included, and it counts towards the batch guard.
- **The batch guard** covers the exempt changes together: after every 5 merged changes with an `LTC-exempt:` line (`sprt_ltc_batch_size`), `main` plays the LTC guard against the last checked `main`, with the bot stopped. `sh scripts/ltc-batch.sh [<ref>]` lists the batch from `git log <checkpoint>..<ref>` and says when it is due. If the batch passes, the PR that records its result moves the checkpoint to the `main` it tested. If it fails, each change in the batch plays the guard against its parent, and any that fail are reverted. **Before any position is labelled** for a net, the guard is also played on the exempt changes left over, however few, and must pass. If fewer than three evaluation gainers are left over, it is played against the checkpoint before the last one, so that the batch before counts too. The checkpoint is the only part kept by hand, and only that PR changes it:
- **LTC batch checkpoint:** `b4edf5fa5f99`, the last checked `main`.
- **Numeric tweaks go through SPSA,** and then one SPRT tests the tuned set, under the rules above. SPSA's own game budget goes to the owner for approval when it is needed.
- **The release gate and gauntlets are unchanged:** a release SPRT uses `--release`, at `[0, 5]` or `[-5, 0]`, with no game cap (section 7).
- **Running one:** `sh scripts/sprt.sh [--release] stc|ltc gainer|nonreg <fastchess> <book.pgn> <base-ref> <out-dir> [concurrency]` builds HEAD and the base with `GOEXPERIMENT=simd` and `GOAMD64=v3`, refuses uncommitted changes, plays the SPRT, checks the games for crashes, illegal moves and time losses, and prints the trailer. It tests a gainer at `[0, 10]` and a non-regression change at `[-10, 0]`, and sets fastchess's rounds to half the game cap. It refuses `ltc gainer` without `--release`, because a change's LTC SPRT is the guard. At the cap, fastchess 1.8.3 prints its usual results, LLR line included, with no `SPRT ... completed` line, and ends the tournament with reason `completed`; `sprt.sh` then prints `PASS at the cap of <cap> games, with LLR <llr> above 0` for a gainer at STC or the LTC guard that passes there, and otherwise `FAIL not passed by the cap of <cap> games, so rejected`.
- **A release gate's SPRT uses `--release`** (section 7): it tests the builds users get, not fresh-profile ones. Each side is built as it ships, from its commit with Go's default profile: the committed `cmd/stone/default.pgo`, or none for a release that shipped without one, such as `v0.1.0`. A gainer is tested at `[0, 5]`. `builds.txt` names each side's profile as `default.pgo@` and the first 7 hex digits of its blob, or `off`. Nothing is profiled, so a base without `BenchmarkRun` is accepted.
- **Each side's PGO profile is fresh,** unless `--release` is given: a committed `cmd/stone/default.pgo` fits the code it was recorded on, so code a change adds or moves would run without its help while the base's runs with it, and the SPRT would favour the base. Before the games start, `sprt.sh` records a profile for each side: it compiles that commit's `internal/bench` tests, waits until the machine is idle, and records the CPU profile of `BenchmarkRun` for 20 seconds of runs (`PGO_SECONDS`), as `make pgo` records the committed one, then builds with it.
  - **20 seconds, not a number of runs,** because a fixed number of runs samples less time whenever the bench gets shorter: 60 runs sampled about 20 s on 2026-12-11 and about 6 s after LMR. A fixed time doesn't remove the profile's own noise: in two runs of `nps-ab.sh --fresh-pgo` on 2026-12-14, three builds of one commit, each from its own 20-second profile, had bench NPS medians up to 1.6% and 4.0% apart (the 4.0% run was refused as noisy). A difference of 2% between the two sides is about 2 Elo, a real share of the `[0, 10]` bounds. A profile, with its wait for idle, takes about a minute.
  - **Idle** means two consecutive 10-second samples with under half a core in use. After 10 minutes without that, `sprt.sh` refuses.
  - A commit without `BenchmarkRun` can't be profiled, so `sprt.sh` refuses it as a base.
  - A build from a fresh profile can't be rebuilt from its commit alone, so the output directory keeps both profiles (`stone-new.pgo`, `stone-base.pgo`) and both binaries, and `builds.txt` records each binary's SHA-256 and the load when its profile was recorded.
- Copy the trailer from `sprt.sh`, or the result lines from OpenBench, exactly. Don't round them or retype them.
- **What CI reads from the trailers:** every `STC:` and `LTC:` line, whether or not the bench count changed, must contain `LLR <llr> (<lower>, <upper>) [<elo0>, <elo1>]`, as `sprt.sh` prints it, and the time control as a whole item: `8+0.08` on an `STC:` line, `40+0.4` on an `LTC:` line. Each line must also give its game count, `<games> games`, at most the cap for its time control. The LLR bounds must be `(-2.94, 2.94)`. The Elo bounds must be `[0, 10]` or `[-10, 0]` on an `STC:` line and `[-10, 0]`, the guard, on an `LTC:` line. The LLR must be at least the upper bound, or, for a gainer on an `STC:` line or the guard on an `LTC:` line, above 0 with exactly the cap's games. So a failed SPRT can't be a trailer: describe it in the PR's text instead. A squash merge can wrap a long trailer line, as the commits of #108 and #114 on `main` show (about 72 columns), so CI joins the lines that follow an `STC:` or `LTC:` line onto it, up to the next blank line or `Key:` line. OpenBench's result lines will need their own case in this check when OpenBench is set up.
- **When CI requires an `LTC:` line:** when it requires an `STC:` line, as `git diff --no-renames` lists the files (`scripts/ci/changed-files.sh`):
  - for a change that touches a path in `sprt_ltc_paths`, whatever it carries; a path ending in `/` covers its directory, and any other names one file;
  - otherwise, for a change that touches `internal/search/`, unless it carries one well-formed `LTC-exempt:` line and no `LTC:` line beside it: `LTC-exempt: standard <feature>` with no non-regression `STC:` line, or `LTC-exempt: decided at the root` with the bench count unchanged and no file in `sprt_proof_paths`;
  - otherwise, for a gainer that touches `internal/eval/` (`sprt_batched_paths`), unless it carries one well-formed `LTC-exempt:` line. Files ending in `_test.go` and files in a `testdata/` directory never count, because an evaluation change rewrites the search's recorded results.
  - Review checks the changes that need the guard and that CI can't tell by their files: our own ideas, tuned constants and singular extensions.
- **The base the SPRT played against:** `sprt.sh` prints `Base bench: <nodes>`, the base build's bench count, after the trailer. Copy it too. For an OpenBench result, add the line by hand with the bench count of the test's base. When CI requires an `STC:` line, it requires this one too, and fails if it differs from the base branch's count, because then `main` has gained a change to the bench count since the SPRT and the result is stale. Bring the branch up to date and rerun the SPRT (section 5).

**Speed** is measured by comparing two builds' `stone bench` on one machine, at the same time:

```sh
sh scripts/nps-ab.sh [--concurrent <processes>] [--fresh-pgo] <base-ref> <out-dir> [control-ref]
```

- **What it does:** it builds HEAD, the base and the optional control with `GOEXPERIMENT=simd`, `GOAMD64=v3` and `-trimpath`, and refuses uncommitted changes. It runs one warm-up round, then 15 paired rounds (`NPS_ROUNDS`, at least 15; with `--fresh-pgo`, see below). Each round takes one sample of every build, and the order is reversed every other round, so drift in clock speed and temperature falls on every build alike. The shell and its runs are pinned to one logical CPU (`NPS_CORE`, default 2).
- **A sample** repeats `stone bench` until it has lasted at least 2 s; the warm-up round sets how many runs that takes for each build. Each run is a new process, so each starts with an empty hash table and does the same work. A sample's NPS is its total nodes over its total time.
- **The change** is measured round by round, as the ratio of a build's sample to the base's sample from the same round, so drift that falls on both builds within a round cancels. The trailer gives the mean change and its 95% interval (Student's t over the rounds).
- **What it refuses:**
  - an engine or the Lichess bot running, when it starts or before any round: the process check in `scripts/machine.sh` looks for fastchess, cutechess-cli, c-chess-cli, Stockfish, Stone, gamereview and lichess-bot;
  - runs whose bench counts differ, because every run must do the same work and a `perf` change keeps the count;
  - a sample shorter than 2 s, which happens when the machine speeds up after the warm-up;
  - an interval wider than ±1%. Find the noise, such as other programs, power settings or thermal limits, rather than adding rounds. With `--fresh-pgo`, this limit applies to the sampling noise alone, not to the interval.
- **When it prints the trailer:** only if HEAD is faster by more than the interval's half-width, and by at least 3% or, with a control, by at least twice the control's change. Copy the `NPS:` line exactly.
- **One run per change:** a run that isn't refused is the result, whatever it shows. Running again until a claim passes turns noise into claims. The one-process run and the `--concurrent 7` run answer different questions, so each counts once. `nps-ab.sh` says which kind of ending it reached:

  | Exit status | What happened | Run again? |
  |---|---|---|
  | 0 or 4 | It finished, with a trailer or without one | No, this is the result |
  | 3 | Refused for noise: an engine or the bot started, a sample was under 2 s, or the sampling noise was wider than ±1% | Yes, once the cause is dealt with |
  | 2 | Refused before measuring anything | Yes |
  | 1 | It failed: a bench printed no result, or the bench counts differ | Yes, once the fault is fixed |

  - An interrupted run that printed no `against base:` line may also be repeated. Other load noticed after a finished run is no reason to repeat it, so check the machine first.
  - A later commit that changes the measured code gets its own run. The description lists every finished run, with the commit each one measured.
- **Report every result with its interval,** claim or not: copy the `against base:` lines into the description. An interval wholly below 0 is a slowdown. One that contains 0 shows neither a gain nor a loss, so say "no change shown" with the interval, never "neutral" or "no slowdown".
- **Run it on an idle machine,** with no SPRT, gauntlet, engine, build or test running, and the Lichess bot stopped.
- **Placement control, for gains under 3%:** moving unchanged hot code shifts bench speed by 1–2%, so a small gain can be code placement. The control is the base plus a change to cold code only, such as a longer error message, given as `control-ref`. It is measured in the same interleaved rounds, and the gain must be at least twice the control's change in either direction. Give the control from the start unless you expect well over 3%: adding one after a finished run would be a second run.
- **Footprint check:** a change that grows the memory or code footprint also runs `--concurrent 7`, and both `NPS:` lines go in the description. This covers a TT or table size, new lookup tables, net weights, and large code growth, PGO included. The 7 bench processes, unpinned, share the L3 cache the way 7 concurrent SPRT games do. A gain that holds for one process can vanish there. It runs `stone bench 256`, a 256 MB hash, so the table is far larger than the cache, as in games; a base from before the transposition table ignores the size.
- **Setup-cost moves:** a `perf` change whose only effect is to move a one-time cost, such as allocating, zeroing or first touching memory, out of timed search into setup (engine start, `setoption`, or `bench` before its timer) proves itself with the following, instead of the trailer and SPRT rules above, and needs no SPRT whatever the trailer's size:
  - the bench count unchanged;
  - the `--concurrent 7` `NPS:` trailer, with the 1-process run's medians beside it. That run may show no change and print no trailer, but its `new against base:` line must not show HEAD slower: the change plus its half-width must be at least 0;
  - `isready` timed from `setoption name Hash` to `readyok`, before and after, as the median of at least 5 runs, at 16 MB (the default and STC), 64 MB (LTC), 128 MB (gauntlet), 256 MB (Lichess) and 1 GB, which must answer in under 1 s;
  - a test that `isready` is answered only after the moved setup has finished, so its cost lands before the clock starts;
  - if it touches allocation or the table itself, `scripts/evidence.sh stress` (500 games of Stone against itself at 10+0, default Hash) and `scripts/evidence.sh stress-1mb` (150 such games at 1 MB), with no crash, illegal move or time loss.

  It covers no change to code reached from `Search`, to `internal/bench`, to what memory is used (its size or layout), to the GC or to goroutines: each of those keeps its own rule. It shares its PR with no other `perf` change, and the PR claims no Elo. Review checks the diff against these limits; CI checks only the bench count.
- **The PGO profile:** each build uses the `cmd/stone/default.pgo` committed with it, if any, and the trailer names each side's profile by its blob. A PR that regenerates the profile says so.
  - With `--fresh-pgo`, each side is built 4 times, each build from its own fresh profile, recorded the way `sprt.sh` records one. Each build's line names its profile as `fresh@` and the first 7 hex digits of its SHA-256. Use it for every speed figure on a change to a hot function: PGO marks a call as hot by its line offset in the calling function, so an edit that moves lines there changes what the committed profile inlines, and the figure would measure that instead of the change.
  - **Why several profiles:** builds of one commit from different fresh profiles differ in speed, by a standard deviation of 0.46% and 0.25% in two A/A sessions of 20 builds each (2026-12-15). The larger sets the number of profiles. Merging several recordings into one profile doesn't settle the build: builds from separately merged profiles still had different machine code. With one build per side, the interval can't see that difference: on 2026-12-14 a run printed a trailer for identical code, at +1.13%.
  - **The interval** comes from the differences between a side's builds (Student's t over both sides' profiles), over 6 interleaved rounds of all the builds. For identical code it passes a false gain about 1 run in 40. With a spread of 0.46%, it detects a true gain of 2% in about 95% of runs. The same `against base:` line also gives the sampling noise alone, which decides whether the run is refused.
  - **The control gets as many profiles.** More profiles don't remove a placement shift that the change itself causes, so gains under 3% still need one. A run takes about a minute per build, plus the sampling: about 11 minutes, or 16 with a control.
- **Microbenchmarks** support a claim but don't replace the trailer. Compare `go test -bench <name> -count=10` outputs with `go tool -modfile=tools/go.mod benchstat old.txt new.txt`.

**The gauntlet** estimates Stone's CCRL Blitz rating against reference engines with published CCRL ratings, the anchors (Roadmap P6). It is required at every MINOR release gate (section 7) and at each phase exit, and optional at a PATCH release gate. In Phase 4 it also runs whenever the SPRT gains passed since the last gauntlet add up to about +100 nElo, or a month has passed. After a switch to an unbalanced SPRT book, that +100 is multiplied by the nElo ratio of the calibration's STC time-odds probe, because the same change shows more nElo there. A gauntlet runs before the switch lands, so no sum spans two books. It runs again after any change of hardware, OS, fastchess or anchors.

```sh
sh scripts/gauntlet.sh [--release] --size routine|exit|locate [--only <slug>[,<slug>...]] <fastchess> <book.pgn> <engines.tsv> <stone-ref> <run-dir>
```

- **The engine list** is a tab-separated file kept outside the repository: Stone first, then each anchor with its CCRL Blitz rating, CCRL error, SHA-256, path and UCI options (`internal/gauntlet`). Without a large gain (below), use every approved anchor within 350 of the last gauntlet's estimate, adding the nearest other anchors until there are at least four, with at least one 100 or more above the estimate and one 100 or more below it. The window is centred on that measured estimate, never on a forecast of what the build under test will score.
- **A locating match places the window after a large gain:** a measured gain over the last gauntleted build of at least +150 Elo (in Elo, not nElo, as its gate match or SPRT reports it), or a MAJOR release. The window is then not centred on the last estimate.
  - **Its anchors:** three approved anchors from three families. Let c0 be the last estimate plus half that gain. The anchors are those rated nearest to c0, c0 + 150 and c0 + 300, each from a family not already chosen. The half is a fixed constant of the rule, not a forecast: it only spreads the three anchors across where Stone may be.
  - **Its games:** each anchor plays 30 pairs, on the gauntlet's book and conditions but with an opening seed of its own, so the gauntlet's own games are fresh. At a release gate it plays the shipped build, as the gauntlet does.
  - **Its result:** its games count towards no estimate, and it is never replayed or extended because of its number. The window is centred on its estimate, L.
- **The window after a locating match** holds every approved anchor within 350 of L.
  - At least two of its anchors are 100 or more above L, and two 100 or more below.
  - If more than ten qualify, those nearest L are used, one per family before a second from any. This cap gives way to the balance rule: if ten nearest L leave a side short, anchors are added until the side has two.
  - Two versions of one family play only as a fallback, when no other family can fill a side. The report then says so, and the ± is computed with that family counted once.
- **A second pass follows a misplaced window.**
  - **After a locating match,** a second pass is played if the estimate lands less than 100 inside the window's edge, or if the window can't be filled as above. Its window follows the same rule, centred on the first pass's estimate.
  - **Otherwise,** a second pass is played if the estimate lands above the top of the window, or less than 100 below it. Then most anchors are far weaker than Stone, and such one-sided scores measure a rating poorly. Its window is centred on the first pass's estimate, by the routine rule.
  - **Either way,** the gauntlet is played again in a new run directory, at the same size and on the same build. The second pass gives the release's estimate, whether it is higher or lower, and the first is recorded beside it. There is no third pass.
- **A new anchor** joins the list only once the owner has approved it and it has passed both of these. Until then it is left out, even inside the window.
  - **A protocol check:** it answers the UCI handshake, accepts the options the list sets, and answers positions and clocks like the gauntlet's with legal moves in time.
  - **A trial of 28 games** against Stone, 14 openings played with both colours, at the gauntlet's conditions, without a crash, illegal move, time loss or stall. In all 28 games the new anchor must also have at least 1 s left after every move, before the increment is added: an engine that runs its clock lower can lose a game on time to a short delay of the machine, which says nothing about its strength. Trial games don't count towards any estimate.
- **Conditions:** 75+0.6: CCRL's 2'+1" divided by an estimated speed factor of 1.6 for this machine against CCRL's reference CPU. Concurrency 7. Hash 128 MB, threads 1, no tablebases, no adjudication, other options at their defaults, Stone's Move Overhead included. The engine list sets `Hash=128` for every anchor and for every engine with a Hash option, and `Threads=1` for every engine with a Threads option, so that no default stands in for them; the script refuses a list that doesn't. The Phase 2 book, `8moves_v3.pgn`, with a fixed seed gives every anchor, and every gauntlet, the same openings, each played with both colours. The gauntlet stays on that book whatever book SPRTs use, because a CCRL-comparable estimate needs balanced openings, the same every time.
- **Stone's PGO profile is fresh,** unless `--release` is given: every gauntlet builds Stone from a fresh profile of its commit, recorded the way `sprt.sh` records one: at idle, from 20 seconds of bench runs (`PGO_SECONDS`). The committed `cmd/stone/default.pgo` is fitted to older code, while fresh-profile builds of one commit agree within the profile noise that `nps-ab.sh --fresh-pgo` measures. The run directory keeps the profile, `build/stone-<commit>.pgo`, and `build/stone-<commit>.pgo.txt` records its bench time and the load when it was recorded. A later call rebuilds Stone from that profile and refuses another `PGO_SECONDS`; `identity.txt` names the profile by its SHA-256 and its bench time.
- **A release gate's gauntlet uses `--release`** (section 7): Stone is built as it ships, from its commit's committed `cmd/stone/default.pgo`, and a commit without one is refused, because the gate must measure the shipped build. The run directory keeps a copy of that profile as `build/stone-<commit>.pgo`, and `identity.txt` records `profile-seconds committed`. A run keeps the mode it started with: a later call that adds or drops `--release` is refused before Stone is rebuilt.
- **Size:** `routine` is 125 pairs per anchor, for the baseline, rechecks and MINOR gates; `exit` is 200 pairs, for phase exits. The size is fixed before the run starts.
- **A locating match** is `--size locate`: 30 pairs per anchor, in a run directory of its own, with `--release` at a release gate. Its openings come from the gauntlet's book with a seed of its own, 2701 against the gauntlet's 2700. It saves its result as `locate.txt`, headed by a line saying it counts towards no estimate, and never as `estimate.txt`. Its size and seed are in `identity.txt`, so its blocks can never be resumed as, or moved into, a routine or exit gauntlet.
- **Blocks:** each anchor is one fastchess match in `<run-dir>/<slug>/`, so blocks can be played in separate idle windows with `--only`. A later call resumes the same run directory and skips the valid blocks. It refuses if Stone, its profile, the engine list, the book, fastchess, the size or the placement has changed, because `identity.txt` must be identical in every block. A block starts only on an idle machine, with no engine (any anchor's binary, any program in the anchors' common folder, or Stone included), fastchess, cutechess-cli, c-chess-cli, Python, Go, compiler, linker, linter or test process running, and the machine must stay idle for the whole block: the script samples it every 60 s. Keep the anchors in one folder below the root; the script refuses otherwise. Stop lichess-bot before a block: its games start Stone from another path, which makes the block invalid. `block.txt` records the start, the end, both checks and every sample, and `speed.txt` the placement and both engines' speed. Another engine in a sample or at a check makes the block invalid, and it is replayed, as does more than 3 minutes between samples (sampling stopped, or the machine slept), or a check or sample that listed no process at all (ps failed or its listing was cut short; a running machine always lists the sampler). The run's own Stone still running after its block means Stone may not have exited on quit: the block is replayed, and if it happens again, fix Stone. The block's own anchor still running after its block did not exit on quit: the block is replayed. Python, Go or test processes give a REVIEW line, asking for the block's games to be read before publishing.
- **Validity:** Stone has no crash, illegal move, time loss or stall, and each anchor's faults are at most 1% of its block (2 of 250 games, 4 of 400). A fault that Stone won is the anchor's. Any other fault is Stone's until the block's `faults.tsv` records it as the anchor's or external, after someone has read the log. An external fault replays only its block. A Stone fault means fixing Stone and starting a new run directory.
- **The estimate** prints after every call, but only once every block is valid. Never replay, extend or resize a run because of its number.

---

## 5. Pull requests and merging

- **PR title = the commit's first line.** It follows section 3, and CI checks it.
- **PR description = the commit body plus trailers.** When the PR is squash-merged, the description becomes the commit message on `main`.
- **Squash merge only.** Each PR becomes exactly one commit on `main`, so `main`'s history is a list of tested changes.
- **Before merging, bring the branch up to date with `main`** if `main` has moved: use GitHub's **Update branch** button, or replay the commits onto a new branch from `main`. Never rebase a pushed branch, because that needs a force-push. An SPRT result is only valid against the `main` it was tested against. If `main` gained a strength change in the meantime, rerun the test.
- **Before a PR is handed over for merging, update it from current `main` and rerun `stone bench`**, correct its `Bench:` line, and if the base's bench count has changed, rerun its SPRT so that its `Base bench:` line names the new base; PRs that change the bench count are handed over one at a time.
- **Docs-only and tooling PRs** also go through a PR, and also need a `Bench:` line. A docs-only PR takes CI's docs lane, which skips the code checks (section 9); the `bench-line` check still runs. If the line is missing, its error message gives the number to add.
- **Don't add `Co-authored-by:` lines to the description.** GitHub adds them itself from the branch commits when it squash-merges.

---

## 6. Versions

Versions take the form **`vMAJOR.MINOR.PATCH`**, following [SemVer](https://semver.org/) but with meanings suited to a chess engine:

| Part | Goes up when |
|---|---|
| **MAJOR** | A milestone with written criteria (Roadmap section 3). **`v1.0.0`** is the first release with the Texel-tuned HCE. **`v2.0.0`** is the first release whose evaluation is an NNUE that beats the last HCE release. **`v3.0.0`** is the first release at the top-100 goal: ≥ 3550 estimated CCRL Blitz and ≥ 3480 CCRL 40/15 on one CPU. A MAJOR release passes the MINOR gate plus an exit-size gauntlet. Changes of network architecture are MINOR releases. |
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
     - **MINOR:** gainer SPRT at **LTC**, bounds `[0, 5]`, with no game cap, against the previous release's tag: `sh scripts/sprt.sh --release ltc gainer`.
     - **PATCH:** non-regression SPRT at STC, bounds `[-5, 0]`, with no game cap: `sh scripts/sprt.sh --release stc nonreg`.
   - **Gauntlet**, required for MINOR and optional for PATCH: `sh scripts/gauntlet.sh --release --size routine`, or `--size exit` when the release closes a phase, against the reference engines (section 4), after a locating match with `--release --size locate` when the gain is large, to update the estimated CCRL Blitz rating (Roadmap P6).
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

   It then builds the linux/amd64 and windows/amd64 binaries with `make release VERSION=vX.Y.Z` (`GOEXPERIMENT=simd` and `GOAMD64=v3`, with PGO from `cmd/stone/default.pgo`), with the Go version that `go.mod`'s `toolchain` line names. `scripts/ci/check-pgo.sh` checks that every native binary was built with the profile, and `scripts/ci/check-simd.sh` that it was built with the experiment, so it runs the AVX2 kernels. The same target builds the browser engine, `cmd/stone-wasm` for `GOOS=js GOARCH=wasm`, as `stone-wasm-vX.Y.Z-js-wasm.wasm`, without PGO, and copies the `wasm_exec.js` of the same Go toolchain beside it as `stone-wasm-vX.Y.Z-wasm_exec.js`: a page must load the two together, because `wasm_exec.js` must match the toolchain that built the module. The version is pinned to the release tag because the candidate's tag is on the same commit. It publishes the binaries and the browser engine with a `SHA256SUMS` file covering every file, and uses the tag message, which names the embedded net, as the release notes, adding a `### Build` section that names the Go version read from the built binary. If a check fails, nothing is published: delete the tag, fix the problem, and tag again.
7. **Deploy:** restart the Lichess bot on the new binary. Then watch the first games for errors.
8. **Record the strength:** a `docs` PR adds the release's row to the release strength table in the [roadmap](docs/roadmap.md) (section 3), with the figures from its notes.
9. **Update the website:** a stone-chess-web PR moves stonechess.com to the new release, as [its README](https://github.com/SuzerainY/stone-chess-web#updating-stone) describes: the browser build that `/play` runs, and the status and results copy. That PR merges into the site's `main`, which deploys nothing: stonechess.com changes only when a PR from `main` into `production` merges, as [its README](https://github.com/SuzerainY/stone-chess-web#releasing-the-site) describes. Its build script refuses unless the native and wasm bench counts both equal the release's. The site's strength text copies the release notes' figures and wording unchanged: the estimated CCRL Blitz rating with its ±, and the wider ± allowing for the anchors' disagreement where the notes give one. The release is already published by then, so if this step fails, for example because the wasm bench differs from the native one, the site stays on the previous release and the fix ships in a patch release.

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

Write it from `git log vPREV..HEAD --oneline`, grouped by type: `feat` goes under Added; `tune`, `net` and `perf` under Changed; `fix` under Fixed. Leave out `docs`, `ci`, `chore`, `test` and `tools` unless users would notice the change. Leave out a `### Build` section too: the release job adds it.

A release that renames a UCI option, or changes what an option or `go` form that the website sends does, says so under Changed: the website's `/play` depends on them. `internal/uci/website_test.go` lists them and fails if one stops being accepted; a change in what one does passes that test, so the notes must say it.

---

## 8. Network files

- **Name:** `stone-<first 12 hex digits of SHA-256>.nnue`. The name identifies the exact file.
- **Location:** `internal/eval/nnue/`, beside the code that embeds it with `go:embed`, because a `go:embed` pattern can't name a file outside its package's directory. Nets under 10 MB are committed normally. Once nets grow past 10 MB, they are stored with Git LFS.
- Every `net` commit carries `Net:` and `Data:` trailers, so the training data behind any release can be traced (Roadmap P4).

---

## 9. How the rules are enforced

| Layer | What it checks | Setup |
|---|---|---|
| **Local hook** `.githooks/commit-msg` | Commit first line: type, scope, format, length | Once per clone: `git config core.hooksPath .githooks` |
| **CI** `.github/workflows/pr-title.yml` | PR title, using the same script as the hook | Automatic |
| **Repository rules** `internal/conventions` | Where Go code lives, the comment rule, `doc.go` in every package, the package layers, banned catch-all names ([AGENTS.md](AGENTS.md)), the Go toolchain: every workflow that sets up Go sets `GOTOOLCHAIN` in its top-level env to `go.mod`'s `toolchain` line, which `tools/go.mod` names too; the SIMD experiment: every such workflow sets `GOEXPERIMENT=simd` in its top-level env and the Makefile exports it; and the race list: every package in exactly one race shard, and every goroutine raced on a pull request unless its package is a named tool | Runs with `go test ./...` |
| **Lint** [.golangci.yml](.golangci.yml) | golangci-lint, pinned in `tools/go.mod`: formatting, complexity limits, errors, exhaustive switches, forbidden calls | `go tool -modfile=tools/go.mod golangci-lint run ./...` |
| **CI** `.github/workflows/ci.yml` | Lint, for the native and the js/wasm build; `go vet` for linux/amd64, darwin/arm64 and js/wasm, and a darwin/arm64 build, so pure-Go fallbacks of amd64 assembly build (`make vet`); the tests and the deep perft set (`make perft-deep`), linux and windows builds; a js/wasm build benched under Node, whose node count must equal the native build's (`make wasm-bench`, `scripts/ci/wasm-bench.sh`), and its tests run under Node (`make wasm-test`). These run as parallel jobs. **The race detector** (`scripts/ci/race.txt`): a pull request runs every test without it (`make test-plain`) and, with it, every package whose own code starts goroutines, such as `uci`, plus the tests of `search` that the list's `-run` pattern names, its stop tests (`make test-race-pr`, as `make check-pr` does locally). Tools that start goroutines, such as the self-play, are listed as tools and race only on `main`. Every push to `main`, every night and a manual run race every package instead, in three shards (`make test-race-shard`, or `make check` locally), so a race in a tool shows within a day of its merge. Both race jobs build for x86-64-v3, as releases do, so the net runs its AVX2 kernels: the scalar kernels make every test that evaluates about three times slower, which took shard 1 past go test's 10-minute limit under the race detector. The scalar kernels start no goroutines and share no memory, and `make test-plain` still tests them. **Lanes** (`scripts/ci/lane.sh`): a change whose every file is under `docs/` or `.claude/`, or is a Markdown file at the root, and none is a `.go` file, `go.mod`, `go.sum` or under a `testdata/` directory, takes the docs lane, which skips these checks. Every other change, any error and an empty diff take the full lane. The required `ci` check passes only if the lane was chosen and every job passed, or was skipped in the docs lane, or is the race job that the event leaves out: the full run on a pull request, the pull request's run otherwise (`scripts/ci/verdict.sh`). Main gets a full run every night. | Automatic |
| **CI** `.github/workflows/bench-line.yml` | On every PR, including edits of its description, and every push to `main`: benches the head and the base, checks that the `Bench:` line matches the head's count, and, when the count differs from the base, or is equal but the change touches a file in `sprt_bench_blind_paths` without a `Play unchanged:` line, requires (unless only the bench itself changed and a `Play unchanged:` line gives the base's count) a passing `STC:` line with allowed bounds and within its game cap (section 4), the LTC guard's `LTC:` line where section 4 requires it, or a well-formed `LTC-exempt:` line for a standard search feature, an evaluation term, a refit of the evaluation's weights or a change decided at the root, and a `Base bench:` line equal to the base's count. It checks any `STC:` or `LTC:` line present, whatever the count (`scripts/ci/check-bench.sh`). The base is the merge ref's first parent for a PR and the previous commit for a push (`scripts/ci/base.sh`). | Automatic |
| **CI** `.github/workflows/release.yml` | On a pushed `vX.Y.Z` tag: the release rules of section 7 (`scripts/ci/check-release.sh`), then the binaries, the browser engine (`stone-wasm` and its `wasm_exec.js`), `SHA256SUMS` and the GitHub Release | Automatic |
| **GitHub settings** (owner sets these once) | See the list below | GitHub repository settings |

GitHub settings for `main`:
- **Settings → General → Pull Requests:** allow **squash merging only**. Set the default commit message to **"Pull request title and description"**. Turn on **"Automatically delete head branches."**
- **Settings → Rules → Rulesets** (or Branches → branch protection) for `main`:
  - Require a pull request before merging.
  - Require status checks to pass: `pr-title`, `ci` and `bench-line`.
    - Require branches to be up to date before merging.
  - Require linear history.
  - Block force pushes and deletions.
