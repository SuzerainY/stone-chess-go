---
name: fastchess
description: fastchess 1.8.3 behaviour that our scripts depend on or can be caught by, from its source and from runs
metadata:
  type: reference
---

**Inputs**
- An openings file with an unknown suffix and no `format=` only warns, then plays every game from the start position.
- Engine `cmd=` must be an absolute path without spaces: it is launched unquoted on Windows.
- `tc=` is in seconds. At 3+0 Stone plays every move at its 1 ms floor, so that tests the floor, not the clock.
- **From Git Bash, export `MSYS_NO_PATHCONV=1`**: MSYS rewrites `args="... --stone C:/x"` into `C;C:\Program Files\Git\...` and the engine prints its usage. Also give `-each proto=uci`.
- `-each` applies only to engines declared before it.
- An option the engine doesn't advertise, or a value out of range, is not sent; there is only a warning. `-strict` stops on any warning, so check the options beforehand.
- `nodes=N` with no `tc` works: fastchess sends a bare `go nodes N`, and the events show `"tc":"-"`.
- `dir=` sets an engine's working folder, and a relative `cmd=` then resolves against it: give node's absolute path.
- fastchess writes `config.json` into its working folder. Start it in the run's output folder, or it lands in the repo.

**During a match**
- Processes are kept between games, up to one per engine and concurrent game. Every option is sent again before each game, then `ucinewgame`.
- With `-games 1` the colours alternate by round: the first engine is White in odd rounds, the second in even ones (2026-12-11 runs, events checked). To fix who plays a side, use `-noswap` and check `game_started`'s white and black.
- In gauntlet mode, `-rounds` counts pairs per opponent.
- Node-limited games don't depend on which process plays them: `ucinewgame` clears the TT and history (v0.3.0 and v0.4.0). Matches split across parallel processes gave identical moves (60 games, 2026-12-21), so node-limited runs may be parallelised.
- A crash ends the tournament unless `-recover` is given, and that game is missing from the PGN.
- Unpinned, Windows packs concurrent games onto SMT siblings. `-use-affinity` pins one game a physical core: 33% faster games at concurrency 7 on 8 cores (#297).
- On Windows 11, `-use-affinity` sets CPU sets (SetProcessDefaultCpuSetMasks), not the mask: ProcessorAffinity stays 0xffff. Read GetProcessDefaultCpuSetMasks or per-core load. Any engine with Threads>1 turns it off silently (1.8.3 source).

**Outputs**
- `-events file=` writes NDJSON. `game_finished` has the result, the termination (`normal`, `illegal_move`, `time_forfeit`, `disconnect`), the reason and `plies`.
- Games cut short when an SPRT decides appear as `game_aborted`. They are not faults.
- `DrawRatio` counts 1-1 pairs, not drawn games.
- A node-limited match of one build against itself scores every `-repeat` pair exactly 1-1, so Δ is 0 with no spread.
- `move` events hold the fen after the move, its wall time, and the last info line's depth, nodes, nps and score. That score is White's view, the opposite of the PGN's for Black (180,000 moves compared). Skip depth 1: with one legal move Stone reports a static score, +4.50 in a perpetual check.
- PGN comments hold each move's score from the mover's side. With `timeleft=true`, `tl=` includes the increment.
- Engine input and output is logged only at `level=trace engine=true`.
- `sprt.sh` prints the game check's PASS before the SPRT's own verdict. Read the last line.
