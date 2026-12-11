---
name: fastchess-local
description: fastchess 1.8.3, passed to scripts by path, and how it treats EPD openings and engine logs (checked 2026-12-07)
metadata:
  type: reference
---

fastchess 1.8.3 (MIT), the Windows x86-64 build, lives outside the repository and is passed to scripts by path. It is not on PATH and is never committed or referenced from the repo.

What was checked on 2026-12-07 (PRs 8 and 9):
- `-openings file=x.epd format=epd` passes each line verbatim to `position fen`. Full six-field FEN lines work, and the 50-move rule counts from their halfmove clock: KRK games ended "Draw by fifty moves rule".
- `-log file=f level=trace engine=true` records engine I/O, including `info string` lines sent before `uciok`. At `level=info` the engine I/O is missing.
- It keeps engine processes across games and sends `ucinewgame`, so a random mover's RNG sequence continues from game to game.
- One quick smoke test: two `cmd/randommover` builds, `-each proto=uci tc=10+0.1 -rounds 4 -games 2`.

**How to apply:** use it to smoke-test tool output and protocol changes before PR 10's scripts exist. See [[go-test-pitfalls]].

Event stream and failure modes (fake engines, 2026-12-07, PR 10):
- `-events file=X` writes NDJSON, truncated on each run. `game_started` has game, white, black and start_fen. `game_finished` has result, termination and reason. `termination` is `normal` for mates and draws by rule, and otherwise `illegal_move`, `time_forfeit` or `disconnect`. The reason reads "White mates", "Draw by fifty moves rule" and so on.
- A crashed engine stops the whole tournament: fastchess exits 1, `tournament_finished` gives reason `interrupted`, and the game is missing from the PGN. Pass `-recover` only if you want it to continue.
- `-pgnout` appends by default; pass `append=false`. `-config outname=` keeps the autosaved config out of the current directory. Absolute MSYS paths in `file=/c/...` arguments work.
- `-games 1` alternates colours between rounds.
- Engine `cmd=` must be an absolute path. A relative `cmd=evid/bin/stone.exe` gave `Fatal; Stone engine startup failure: "process creation failed"`, reason `error`, 0 games, at once (2026-12-07, PR 11). This was not an engine bug; evidence.sh takes the path verbatim, so pass absolute paths to it.
- `tc=` is base+increment in **seconds** (config JSON stores ms: 3+0 is `"time": 3000`). With the default 100 ms Move Overhead, 3+0 puts every Stone move at the 1 ms soft floor (longest move 8 ms, depth 1 to 5 in PR 11), so it tests the floor; 10+0 is the real clock test. Don't read fastchess tc strings as human blitz minutes.
- The PGN `[EngineWhiteName]` holds the engine's `id name`, which carries the Go VCS stamp (`...-<rev12>+dirty`). Build evidence binaries from a clean commit; reviewers check it.
- **Evidence wall times on the 5800X at concurrency 7** (v0.1.0-rc.1, 2026-12-07): stress, 500 games at 10+0, took 724 s (I'd estimated 20 to 35 min). Conversion, 100 KRK and KQK games at 10+0.1, took 39 s. Plan a release gate's stress and conversion at about 15 min.
- **SPRT in 1.8.3** (read from its source in `app/src`, 2026-12-07):
  - Flags: `-sprt elo0= elo1= alpha= beta= model=normalized` (normalized is the default). `-report penta=true` is also the default; with it on, the LLR uses the pair counts.
  - When the SPRT decides, `tournament_finished` has reason `sprt_h0` or `sprt_h1`. Games still running are cut short and recorded neither in the PGN nor as `game_finished`.
  - The last block printed holds `Elo: x +/- y, nElo: a +/- b`, `Games: N, ...` and `LLR: l (p%) (lo, hi) [e0, e1]`, then `SPRT ([e0, e1]) completed - H1 was accepted`.
- **Gauntlet mode and engine options in 1.8.3** (read from source, 2026-12-08):
  - `-tournament gauntlet -seeds 1`: the first `-engine` plays every other one. Each pairing in a round takes a fresh opening and plays it `-games 2` times with colours swapped, so `-rounds` is pairs per opponent. `game_started` carries `round`, `white`, `black`, `opening`; a pair is (round, opponent).
  - `-each` applies only to engines declared **before** it, and a later `-each tc=` overrides a per-engine `tc=`.
  - `option.X=V` for an option the engine doesn't advertise, or a value outside its spin range, only prints a warning and **is not sent**: Halogen 3.0 then plays at its 1 MB default. `-strict` stops the tournament on **any** warning, time losses and missing info lines included, so it is too blunt to use for this; check options before the run instead.
  - On Windows the engine is launched with `CreateProcessA(nullptr, "<cmd> <args>")`, unquoted. A `cmd=` path containing spaces relies on Windows' ambiguous-path search and leaks the tail as argv to the engine. Refuse such paths (engine and output dir).
  - The engine cache is keyed by name and never shrinks: up to `concurrency` live processes per engine, each holding its Hash.
- **First real SPRT, main vs main** (STC nonreg [-5, 0], 8+0.08, concurrency 7, 5800X with light other load, 2026-12-08): H1 after 4528 games in 2 h 56 min, about 26 games/min. The trailer was `+13.24 ± 10.12 nElo`, LOS 99.48%, Ptnml [119, 210, 1533, 256, 146], game draws 24%. Mean move time was 134 ms, max 646 ms, 5.4 Mnps, depth 6.2, identical for both engines, with no restarts and the score steady by period. Settled as chance by the slot diagnostic below. That 3 h was luck (+13 nElo); a neutral change takes far longer, see [[sprt-duration-model]].
- `game_aborted` events: the games cut short when the SPRT decides (6 at concurrency 7). They are not failures.
- **Slot symmetry in 1.8.3, read from the source on 2026-12-09:**
  - The scheduler always makes slot 1 player1. Odd game ids give slot 1 White, even ids swap; `-noswap` and `-reverse` only change colours. No option alternates the slots, so to swap them, swap the `-engine` order and negate and swap the SPRT bounds.
  - Match start, `isready` and the move loop are ordered by colour. Affinity is off by default.
  - The engine cache is keyed by engine name, so the same `cmd=` under two names runs as separate processes, and duplicate names get `_2`.
  - `order=random` does one Fisher-Yates shuffle seeded by `-srand`, then reads the openings in order, so they are drawn without replacement until the book wraps.
- With identical engines at STC, 26% of pairs replayed move for move (600 of 2264). The divergence analysis of the event stream (time distributions, clock at the end, clock at divergence) takes about 3.5 min with gawk on a 167 MB ndjson; strip `pv` and `fen` first.
- `scripts/ci/check-release_test.sh` takes about 20 min under Git Bash when the CPU is shared, because it builds its git fixtures commit by commit. It is not hung.
- **Slot diagnostic** (2026-12-09, one binary in both slots, a fixed 2500 pairs, seed 20261209, idle machine apart from 3 min of outside Stockfish at the start): Slot1 scored `+0.99 ± 9.63 nElo` (Ptnml [143, 223, 1754, 243, 137]), in the "below 4: chance" band. Move times, clocks at the end and at divergence matched to within 1 ms, and 32% of pairs replayed move for move. There is no slot bias in fastchess 1.8.3 on Windows; the earlier +13 was chance. 5000 games at 8+0.08 and concurrency 7 take 3 h 13 min. The scripts and results are kept in sprt-runs/2026-12-09-slot-check/.
- **Options are resent before every game (1.8.3 source, `UciEngine::refreshUci`, read 2026-12-11):** every configured option, Hash included, then `ucinewgame`, unconditionally, even with `restart` off (the default; our SPRT and gauntlet configs record `"restart": false`, gauntlet adds `-recover`, which restarts only after a crash). Stone's setHash builds a new table on each `setoption name Hash`, so the TT is reallocated (and re-faulted) every game, before the clock starts.
