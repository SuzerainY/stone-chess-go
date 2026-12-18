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
- `-each` applies only to engines declared before it.
- An option the engine doesn't advertise, or a value out of range, is not sent; there is only a warning. `-strict` stops on any warning, so check the options beforehand.
- `-pgnout` appends unless given `append=false`.

**During a match**
- Processes are kept between games, up to one per engine and concurrent game. Every option is sent again before each game, then `ucinewgame`.
- The first engine plays White in odd games. Nothing alternates the slots.
- In gauntlet mode, `-rounds` counts pairs per opponent.
- A crash ends the tournament unless `-recover` is given, and that game is missing from the PGN.

**Outputs**
- `-events file=` writes NDJSON. `game_finished` has the result, the termination (`normal`, `illegal_move`, `time_forfeit`, `disconnect`), the reason and `plies`.
- Games cut short when an SPRT decides appear as `game_aborted`. They are not faults.
- `DrawRatio` counts 1-1 pairs, not drawn games.
- `move` events hold the fen after the move, its wall time, and the last info line's depth, nodes, nps and score. That score is White's view, the opposite of the PGN's for Black (180,000 moves compared). Skip depth 1: with one legal move Stone reports a static score, +4.50 in a perpetual check.
- PGN comments hold each move's score from the mover's side, so "claimed a mate and didn't win" can be read from the PGN alone. With `timeleft=true`, `tl=` includes the increment.
- Engine input and output is logged only at `level=trace engine=true`.
- `sprt.sh` prints the game check's PASS before the SPRT's own verdict. Read the last line.
