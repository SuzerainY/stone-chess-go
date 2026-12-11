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
