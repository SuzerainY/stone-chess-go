---
name: lichess-bot-local
description: lichess-bot install, its config behaviour, offline validation, and the broken npm Infisical shim in Git Bash (checked 2026-12-07, PR 12)
metadata:
  type: reference
---

lichess-bot is at `~/Documents/Code/lichess-bot`, pinned to a31b965 (2026.11.22.1), with a venv of Python 3.14 (`venv/Scripts/python.exe`). Its git tags stop at 1.1.3 from 2018, so it is pinned by commit.

Behaviour read from the code at a31b965:
- **`move_overhead`** (top level, ms; 1000 if missing, 2000 in the sample config) is subtracted from our clock, plus the time since the opponent's move, before `go`. It stacks on Stone's own `Move Overhead`, so our template sets it to 0.
- **python-chess refuses UCI options the engine doesn't advertise.** `uci_options` may hold only `Move Overhead`.
- **First moves:** each side's first move gets `go movetime 10000`, whatever the time control.
- **Draws:** with `offer_draw_enabled: false`, offers are never made or accepted.
- **Ctrl-C:** the first sets `terminated`. `quit_after_all_games_finish: true` waits for running games; a second Ctrl-C force-quits.
- **Logs:** `--logfile` gets INFO and is appended. `lichess_bot_auto_logs/` in the working directory gets DEBUG, including engine I/O, rotated at midnight and kept 7 days.
- **Token:** `LICHESS_BOT_TOKEN` in the environment overrides `token` (lib/config.py, lines 454 and 455). `log_config` replaces the token in both config dumps.
- **Account check:** `/api/account` is checked before anything is accepted, and a 401 is final.

**Offline validation:** a scratch Python script, run with `-I` in the venv, can call `lib.config.load_config` and `lib.engine_wrapper.create_engine` directly after `sys.path.insert(0, lichess_bot_dir)`. That starts Stone and sends the options without touching the network. Running `lichess-bot.py` itself would call Lichess right after the engine check.

**Infisical CLI:** 0.45.15, from npm, at `/c/nvm4w/nodejs`.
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
- **Clock-spiral tests must sample lag, not cycle it.** A fixed "every fourth move slow" pattern models the average game. At 200 ms Move Overhead it flags at move 93, which passes the 90 bar. The failure comes from slow moves bunching late in a game: 200 seeded games give a worst case of 85. The PCG source with fixed seeds matches Murphy's Python within 1 to 2 moves (fix/bot-overhead, 2026-12-07; Lichess Move Overhead raised to 300 ms).
