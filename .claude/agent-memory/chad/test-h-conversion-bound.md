---
name: test-h-conversion-bound
description: Murphy's test H (KRK ≤ 16, KQK ≤ 10 moves to mate) is not what evidence.sh conversion checks; how to check it from the event stream; v0.1.0 already fails it
metadata:
  type: project
---

Test H, as set for the TT (handoff 2026-12-10): 100 KRK/KQK games, every one mated within 16 moves (KRK) and 10 (KQK), the worst-case DTMs. `scripts/evidence.sh conversion` plays the right games (50 + 50 endgamestarts starts, seed 1, Stone vs Stone, 10+0.1) but passes at ≥ 98% mates and never counts moves.

fastchess's `game_finished` event carries `plies`; endgamestarts always puts the stronger side to move, so its moves are (plies + 1) / 2, and the piece comes from `start_fen`. The checker is `handoff/night/test-h.awk` (outside the repo).

v0.1.0-rc.1's conversion run (release-v0.1.0/out/conversion) fails it: KRK games 30 and 46 took 17 and 20 moves (game 46: 39 plies from `8/8/8/8/3K4/7k/r7/8 b`). KQK's longest was 10.

Murphy's ruling (2026-12-11): the gate is that all 100 games end in checkmate (an unmated game with a TT is the classic mate-score bug symptom, so it stops the chain). The 16/10 bound is information: list each over-bound game with its start FEN beside rc.1's, and a REVIEW line for KRK over 24 or KQK over 15. rc.1 used seed 1 (evidence.sh starts_seed=1), and endgamestarts at 7aaa66f regenerates rc.1's 100 starts byte for byte, so runs are comparable game by game.

A mate-claim scan needs no extra logging: fastchess PGN comments hold each move's score from the mover's side (`{+M3/3 0.000s}`), so "announced +M and did not win" is read from the PGN alone (handoff/night/mate-claims.awk). Last night's 1018-game sprt-pgo: 769 games with a claim, 0 unwon.

**How to apply:** report the gate from test-h.awk, never evidence.sh's 98% verdict, and list the over-bound games as information. Related: [[regression-suite-facts]].
