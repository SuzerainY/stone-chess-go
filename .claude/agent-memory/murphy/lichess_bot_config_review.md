---
name: lichess-bot-config-review
description: Phase 2 PR 12 bot-config review (2026-12-07) - lichess-bot a31b965 timing facts (constant move_overhead, hardcoded 10 s first move, go_commands trap), lila abort sources, Stone's built-in low-clock reserve
metadata:
  type: project
---

PR 12 review (branch tools/bot-start, 9ffc0a8), 2026-12-07. Verdict: config approved; lichess-bot move_overhead 0
plus Stone Move Overhead 200 ms is right; suggested optional max_recent_bot_challenges cap.

**lichess-bot facts (a31b965, lib/engine_wrapper.py, lib/model.py):**
- `move_overhead` is a constant subtracted from the reported clock on every move, not a cumulative charge. With
  k = 30-50 moves left it costs only R/k per move; it mainly acts as a fixed end-of-clock reserve. lichess-bot
  already subtracts its own pre-move time (stream receipt to `go`). Not covered: downlink, the move POST, and the
  Python handling after `bestmove`. That is the lag Stone's 200 ms must cover.
- The first move for each side is hardcoded `Limit(time=10s)` in `first_move_time`, with no config key.
  `engine.go_commands.movetime` caps every move, not just the first. It would also add movetime to clock moves.
  Never use it to shorten the first move.
- `abort_time` aborts only while the game is abortable (under 2 plies), measured from the last gameState. The code
  default is 20 s, and the sample config uses 30.
- `max_recent_bot_challenges` is unset (None) unless configured, so one bot can rematch forever at concurrency 1.

**lila:** `Source.expirable = Set(Lobby, Arena, Pool, Swiss)` (modules/core game/misc.scala). Challenge/API games
are not in it, so I believe Lichess's own first-move expiry does not apply to bot challenges. That is unverified
behaviour. Forum reports put that timer at 20-40 s anyway, well above 10 s.

**Stone's built-in reserve (clockBudget):** at 0 increment, share = (rem - ovh)/k - ovh drops to 0 below
rem ~= k*ovh + ovh (about 6.2 s in endgames at k = 30 and ovh = 200 ms). Below that, soft = 1 ms, so Stone plays
depth 1 and drains only real lag. That reserve is larger than lichess-bot's 1-2 s would be, so stacking adds
nothing. It is also a chess weakness: depth-1 play in 3+0 scrambles (KPK, mates). Once the logs show real lag,
lowering Move Overhead to about p99 lag plus a margin buys back depth below 20 s.

**Why:** the first real lag numbers decide the overhead. **How to apply:** in the first Lichess logs, compute the
charged latency as the clock drop minus Stone's `info time`. Check the p99 and the spikes. Look for 3+0 games
that reached the depth-1 zone and the blunders made there. Look for aborts by humans waiting out the 10 s first
move. Related: [[time-management-judgments]], [[first-search-evidence-review]].
