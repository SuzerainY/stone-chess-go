---
name: lichess-bot-local
description: lichess-bot install, its config behaviour, offline validation, and the broken npm Infisical shim in Git Bash (checked 2026-12-07, PR 12)
metadata:
  type: reference
---

lichess-bot is a clone outside the repository, passed to bot-start.sh by path, pinned to a31b965 (2026.11.22.1), with a venv of Python 3.14 (`venv/Scripts/python.exe`). Its git tags stop at 1.1.3 from 2018, so it is pinned by commit.

Behaviour read from the code at a31b965:
- **`move_overhead`** (top level, ms; 1000 if missing, 2000 in the sample config) is subtracted from our clock, plus the time since the opponent's move, before `go`. It stacks on Stone's own `Move Overhead`, so our template sets it to 0.
- **python-chess refuses UCI options the engine doesn't advertise.** `uci_options` may hold only `Move Overhead`.
- **First moves:** each side's first move gets `go movetime 10000`, whatever the time control.
- **Draws:** with `offer_draw_enabled: false`, offers are never made or accepted.
- **Ctrl-C:** the first sets `terminated`. `quit_after_all_games_finish: true` waits for running games; a second Ctrl-C force-quits.
- **Logs:** `--logfile` gets INFO and is appended. `lichess_bot_auto_logs/` in the working directory gets DEBUG, including engine I/O, rotated at midnight and kept 7 days.
- **Token:** `LICHESS_BOT_TOKEN` in the environment overrides `token` (lib/config.py, lines 454 and 455). `log_config` replaces the token in both config dumps.
- **Account check:** `/api/account` is checked before anything is accepted, and a 401 is final.

**Matchmaking at a31b965** (read from lib/matchmaking.py and lib/model.py, 2026-12-07):
- **Time pairs:** the initial time and the increment are picked independently, and the pick is uniform over the overrides *plus* the default. Fixed pairs need the default to hold one pair and each override another.
- **`opponent_rating_difference`** replaces the fixed min/max whenever it is set and the bot has a rating. Write it as `null`, not leave it out.
- **The idle timeout:** below 14.4 min, lichess-bot warns at start about the limit of 100 bot games a day.
- **Rematches:** outgoing challenges have no memory of past opponents; only `block_list` and blocks on decline exist. `recent_bot_challenge_age` and `max_recent_bot_challenges` count accepted incoming bot challenges, in memory only.
- **No-increment bot challenges:** config can't decline them separately from humans'. `bullet_requires_increment` covers bullet only, so the remaining route is `extra_game_handlers.is_supported_extra`.
- **Offline checks:** `Matchmaking.choose_opponent` and `Challenge.is_supported` run offline with a stub `li` (`get_online_bots`, `get_public_data`) and a dummy token. `load_config` needs `engine/` relative to the working directory.

**Saved game PGNs** (`stone-chess/games/<white> vs <black> - <id>.pgn`, checked 2026-12-07): SAN movetext with `[%clk h:mm:ss]` at 1 s resolution on every move. Stone's moves carry a RAV holding its PV, and the `[%eval pawns,depth]` comment sits at the end of that RAV, not on the played move (python-chess `set_eval`, White's point of view). A PGN reader must map the RAV's eval back to the move it branches from; precise time and lag need the DEBUG log.

**Offline validation:** a scratch Python script, run with `-I` in the venv, can call `lib.config.load_config` and `lib.engine_wrapper.create_engine` directly after `sys.path.insert(0, lichess_bot_dir)`. That starts Stone and sends the options without touching the network. Running `lichess-bot.py` itself would call Lichess right after the engine check.

**Infisical CLI:** 0.45.15, from npm, under nvm-windows.
- **The broken Git Bash shim:** it runs a 0-byte placeholder `bin/infisical` next to `bin/infisical.exe`. bash fails with 126 ("Permission denied"); dash runs the empty file and exits 0, silently. Call `bin/infisical.exe` directly; bot-start.sh takes it as `INFISICAL`.
- **PowerShell** drops `--` when calling the `.cmd` shim, which itself passes `%*` intact.
- **`--command`** seems to run through `cmd /C` on Windows.
- **The project ID** comes from `--projectId`, then `INFISICAL_PROJECT_ID`, then `.infisical.yaml`.
- **`infisical --version` and `run --help` work offline.**

**How to apply:** use the offline validation for any change to scripts/bot-config.yml, and never run lichess-bot.py or `infisical run` without the owner's go-ahead. See [[fastchess-local]] and [[shell-measurement-pitfalls]].

**Log review method** (first live session, 2026-12-07; 3 games at 3+2, 72 charged Stone moves):
- **Inputs:** the detailed log has the server clocks (`Game state: {...}` dicts at 10 ms steps), the `<< go`/`>> bestmove` timestamps at 1 ms, and the move POST's response time.
- **Charged lag** = (clock before − clock after + increment) − (bestmove − go). It must exclude each side's first move, and add no increment on the game-ending move: Lichess adds none there, which faked 2.1 s lags.
- **The README's "minus last `info time`" overstates lag** whenever Stone searches past its last completed depth.
- **Measured on this connection:** lag p50 150 ms, p99 and max 391 ms. It is bimodal: 54 moves under 200 ms, 18 at 300 to 400 ms, none between. It equals the bestmove-to-POST-200 round trip within about 40 ms, and reconnects don't explain the slow cluster.
- **Unrelated to lag:** an idle keep-alive was reset between games (WinError 10054); backoff retried after 0.1 s.
- **Stone burned 10 to 11.6 s on unfinished iterations** in 3 middlegame moves. The effective branching factor was about 10 per ply, so depth 8 started at about 1.9 s could never finish.
- **Ctrl-C:** one Ctrl-C reached all 4 lichess-bot processes as SIGINT, and the bot ended gracefully 5.6 s later.
- **Script:** `scratchpad/lbreview/review.py` (lost with the scratchpad); rewrite it from this description if needed.
- **Parser pitfall:** keep the *first* `gameState` per move count. Later states with the same moves (the opponent's resign, mid-think updates) carry other clocks and faked lags of −1.85 s (one increment) and −4.6 s.
- **Session 2 (2026-12-07, af4f7fa, Move Overhead 300; 14 games, 401 charged moves):** lag p50 147, mean 186, p99 473, max 665 ms. 61 moves were over 300 ms, 4 at 620 to 665. Lag minus the POST round trip has a median of 6 ms, and 57 of the 61 slow moves had an RTT of at least 300 ms. Stone never fell below 53 s, so low-clock play went untested. Unfinished iterations took 8% of think time, all of it in increment games (16 moves of more than 5 s, the worst 49.9 s of 57.9 s at 15+5); the no-increment games wasted none.
- **Spiral rerun with the 401 real lags** (same seeds and bars): the smallest passing Move Overhead is 200 ms at 3+0, 260 at 1+0 and 0 at 3+2. At 300 the floors are 3.9 s, 1.7 s and 4.1 s. The fixed cycle model is harsher: 230 ms at 3+0 and 290 at 1+0.
- **The low-clock cliff:** the soft budget is left/movesLeft − Overhead, so at 0 increment it hits the 1 ms floor once the clock is below about (movesLeft+1) × Overhead, that is 9 to 15 s at 300 ms. Self-play at fastchess 10+0 played every move at about 1 ms (depth 1 to 4) and never went below 9.6 s. 1+0 self-play bottomed out at 10.8 s. Neither run had a flag.
- **Cliff fixes simulated** (2026-12-07, Move Overhead 300):
  - Taking the overhead off once (left/N) flags 3+0 at move 56.
  - A proportional floor that keeps hard = 3 × soft fails 1+0.
  - A flat floor, soft = hard = (left−O)/(k·N) whenever the normal share is lower, passes 3+0 and 3+2 under both lag models. At 1+0 it passes the real sample, ending on 0.3 to 0.5 s, but flags at moves 86 to 87 under the fixed cycle model.
  - 1+0 with a 90-move bar is marginal for any floor: lag alone eats about 19 s of the 60.
- **Clock-spiral tests must sample lag, not cycle it.** A fixed "every fourth move slow" pattern models the average game. At 200 ms Move Overhead it flags at move 93, which passes the 90 bar. The failure comes from slow moves bunching late in a game: 200 seeded games give a worst case of 85. The PCG source with fixed seeds matches Murphy's Python within 1 to 2 moves (fix/bot-overhead, 2026-12-07; Lichess Move Overhead raised to 300 ms).
