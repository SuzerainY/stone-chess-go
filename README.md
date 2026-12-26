# Stone Chess

Stone is a UCI chess engine written in Go. It is built to play blitz and rapid on Lichess as a BOT, and aims for the top 100 of the CCRL Blitz and 40/15 rating lists on one CPU.

Check out [stonechess.com](https://stonechess.com) to keep up to date.

## Building

Requires Go 1.27. `go.mod` pins the exact toolchain version, and the `go` command downloads it if needed. The version the engine reports comes from git: the Go toolchain stamps it into the binary.

```sh
# Any platform
GOEXPERIMENT=simd go build -o stone ./cmd/stone   # stone.exe on Windows

# With make (Linux, macOS, CI, OpenBench): targets x86-64-v3 (AVX2)
make                    # builds ./stone
make EXE=path/to/stone  # OpenBench-style build
make release            # linux and windows binaries in dist/
```

## Running

```sh
./stone          # speaks UCI on stdin/stdout; use it from any UCI GUI or lichess-bot
./stone bench    # runs the fixed benchmark and prints "<nodes> nodes <nps> nps"
```

Any arguments are run as a single UCI command, after which the engine exits.

## Playing on Lichess

Stone plays on Lichess as a BOT account through [lichess-bot](https://github.com/lichess-bot-devs/lichess-bot) ([roadmap](docs/roadmap.md), Phase 2 and P7). The settings are in [scripts/bot-config.yml](scripts/bot-config.yml), and a test pins them:
- **Challenges accepted:** standard chess, casual or rated, blitz and rapid with a base of 3 to 15 minutes and an increment of 0 to 10 seconds, from humans and bots, one game at a time. At most 1 challenge a day is accepted from the same bot, because Stone is deterministic and a rematch would replay the same game. lichess-bot keeps that count in memory, so a restart clears it.
- **Off:** resigning, pondering, the lichess-bot opening book and every online book or tablebase, so every move is Stone's own. Draw offers are never made or accepted.
- **Time:** Stone's `Move Overhead` is 300 ms, and lichess-bot adds no overhead of its own (`move_overhead: 0`).
- **Matchmaking:** on, rated (see [Matchmaking](#matchmaking)).

### Before the first start

- **lichess-bot at a pinned upstream commit:** 2026.12.11.1 (e403e60). It includes our fix that a challenge request that timed out is not sent again, because the retry could create a second challenge and start two games at once ([lichess-bot-devs/lichess-bot#1276](https://github.com/lichess-bot-devs/lichess-bot/pull/1276)), and it needs python-chess 2.0. Its git tags stop in 2018, so pin by commit. Install it once, with its own virtual environment (Python 3.11 or newer):

  ```sh
  git clone https://github.com/lichess-bot-devs/lichess-bot.git
  cd lichess-bot
  git checkout e403e60                                    # 2026.12.11.1
  python -m venv venv
  venv/Scripts/python -m pip install -r requirements.txt  # venv/bin/python on Linux and macOS
  ```
- **The Infisical CLI, signed in** with `infisical login`, with access to the project that holds `LICHESS_BOT_TOKEN` in the `prod` environment. The token reaches lichess-bot only through `infisical run`. Never put it in a file, a config or a command line.
- **The CLI must run from the shell that runs the script:** `infisical --version` should print `infisical version ...`, and the script checks this before it starts. If it doesn't, set `INFISICAL` to the absolute path of the CLI's own executable: `INFISICAL=<cli> sh scripts/bot-start.sh ...`. On Windows, two things stop the plain `infisical` command from working:
  - **Git Bash:** the npm package's command calls an empty placeholder file. The executable itself is `node_modules/@infisical/cli/bin/infisical.exe`, in the directory npm installed the package into.
  - **A Node version manager:** npm installs global packages separately for each Node version, and the version manager's link (`npm prefix -g`, or `NVM_SYMLINK` under nvm-windows) leads only to the active version. Both the plain command and a path through the link stop working as soon as another Node version is made active. Give the path inside the Node version that installed the CLI instead. Under nvm-windows, this finds it whichever version is active:

    ```sh
    export INFISICAL="$(ls "$NVM_HOME"/*/node_modules/@infisical/cli/bin/infisical.exe | head -n 1)"
    "$INFISICAL" --version
    ```
- **The BOT account's profile** says that it is an engine.
- **On Windows,** sleep and automatic restarts are turned off for as long as the bot plays.

### Start

The bot plays release binaries. After each release, download the binary for the bot machine's system (Windows or Linux; there is no macOS release) and `SHA256SUMS` from the GitHub Release into a folder outside this repository, named by `STONE_RELEASES`. Check the hash, and start the bot from there. A release binary's `id name` carries the bare version, with no `+dirty`, and its bench count is the release commit's `Bench:` line:

```sh
v=v0.1.0
stone=stone-$v-windows-amd64-v3.exe                     # stone-$v-linux-amd64-v3 on Linux
releases=${STONE_RELEASES:?set STONE_RELEASES to a folder outside this repository}
url=https://github.com/SuzerainY/stone-chess-go/releases/download/$v
mkdir -p "$releases" && (cd "$releases" &&
    curl -fsSLO "$url/$stone" && curl -fsSL -o "SHA256SUMS-$v" "$url/SHA256SUMS" &&
    grep "[ *]$stone\$" "SHA256SUMS-$v" | sha256sum -c && chmod +x "$stone")
sh scripts/bot-start.sh <lichess-bot-dir> "$releases/$stone" <bench-nodes> <infisical-project-id>
```

Without `sha256sum`, as on macOS, check the hash with `shasum -a 256 -c` instead.

To try a build that isn't released, build it from a clean commit with `go build -o stone$(go env GOEXE) ./cmd/stone`, take the bench count from that commit's `Bench:` line, and pass `./stone$(go env GOEXE)` instead.

`bot-start.sh` does the following, in order:
1. **CLI check:** it refuses to start unless `infisical --version` runs.
2. **One bot at a time:** it refuses to start while another bot holds the lock.
3. **Copies:** it copies the engine and the configuration into `<lichess-bot-dir>/stone-chess/`, so rebuilding Stone doesn't touch the running bot.
4. **Bench check:** it runs `bench` on the copy and refuses to start unless the node count matches.
5. **Runs lichess-bot under `infisical run`,** which passes the token in the environment. It also sets `PYTHONIOENCODING=utf-8`, so a chat line in another alphabet can't break the console log: on Windows, a console redirected to a file is otherwise cp1252.

lichess-bot then checks the token against Lichess's `/api/account` and confirms the account is a BOT, before it accepts any challenge.

The Infisical project ID is an argument, not part of the repository. It is not a secret, but it names one person's Infisical project, and the repository keeps no account settings ([roadmap](docs/roadmap.md), P7).

### Stop

- **Press Ctrl-C once.** lichess-bot stops accepting challenges, lets the game in progress finish ("Waiting for games to finish before quitting"), then exits. The script then releases its lock.
- **A second Ctrl-C** quits at once, and loses the game in progress on time. So does closing the window or killing the process.
- **A stale lock:** if the bot crashes and leaves `stone-chess/lock` behind, the next start refuses. Delete the lock only after making sure that no lichess-bot is running.

### Logs and games

Everything a session writes is in `<lichess-bot-dir>/stone-chess/`, outside this repository:
- `lichess-bot.log`: the console output, appended session after session. It records each game, its moves, and the clock each search was given.
- `lichess_bot_auto_logs/`: lichess-bot's detailed logs, including every line exchanged with the engine, and the configuration it loaded with the token replaced. They rotate at midnight and are kept for 7 days, so copy any you want to keep for the log review.
- `games/`: one PGN per game.
- `config.yml` and `engine/stone.exe`: the configuration and engine of the last session.

### After the first games

Before playing more, check:
- **Results:** no game was lost on time, by disconnection or by an illegal move. No engine crashed, and Stone never answered `bestmove 0000` in a position with a legal move.
- **The log:** `lichess-bot.log` has no `ERROR` or `Traceback` lines, and the detailed logs show no `setoption rejected`.
- **The charged lag per move,** at the median, the 99th percentile and the maximum, for Stone as White and as Black. It is how far Stone's clock dropped over its move, after adding back the increment, minus the time from `go` to `bestmove`. Everything comes from the detailed logs:
  - **Clocks:** the `Game state` lines, one when the opponent's move arrives and one after Stone's move.
  - **Think time:** the timestamps of the `<< go` and `>> bestmove` lines.
  - **Not Stone's last `info time`:** Stone can search for seconds after its last completed depth, so that time overstates the lag.
  - **Leave out each side's first move:** Lichess doesn't run the clock for it.
  - **The move that ends the game gets no increment from Lichess,** so don't add one back for it.
- **Long games:** any time loss in a game of more than 80 moves.
- **The end reserve:** the 3+0 games in which Stone's clock fell below 6 seconds.
- **The first move:** games that a human opponent aborted while Stone spent its fixed 10 seconds on its first move.

**Retuning `Move Overhead`:** it is 300 ms, set from the first session's lag: 149 ms at the median, 391 ms at the 99th percentile ([roadmap](docs/roadmap.md), Phase 2). If the 99th percentile comes down to about 100 ms or less, lower it to about that percentile plus 50 ms. Do it in its own pull request, with a 3+0 stress run.

### Matchmaking

When Stone has been idle for 5 minutes, it challenges a bot to a rated game, and it never challenges while a game is in progress. The settings:
- **Time controls:** 3+2, 5+3 or 10+5, each picked a third of the time. They are lichess-bot's default matchmaking settings plus two `overrides`, each fixing one base and one increment, because lichess-bot would otherwise pick the base and the increment independently. Matchmaking never offers a game without increment: below about 10 to 15 seconds on the clock without increment, Stone plays every move at the 1 ms floor ([roadmap](docs/roadmap.md), Phase 2).
- **Opponents:** bots rated within 250 of Stone's own rating in that game's speed (`opponent_rating_difference: 250`), so blitz and rapid each follow their own rating, provisional or not. lichess-bot rereads Stone's ratings when it challenges, at most every 5 minutes. `opponent_min_rating` and `opponent_max_rating` (1500 and 2000) apply only in a speed where Stone has no rating; they never clip the band.
- **Widening to ±400:** if fewer than about 40 suitable bots are online (the log's "Choosing from N suitable opponents") or fewer than about 40% of challenges are accepted, set `opponent_rating_difference` to 400 in its own pull request.
- **A bot that declines** is not challenged again that day (`challenge_filter: coarse`).
- **Rematches:** lichess-bot keeps no record of the bots Stone has challenged, so it may challenge the same bot again. It picks uniformly from the bots online in the band. The cap of 1 a day applies only to challenges Stone receives.
- **The 5-minute idle time** gets Stone more rated games while its rating settles, and still leaves humans a window to challenge between bot games. Back-to-back 3+2 games can reach Lichess's limit of 100 games a day against bots. lichess-bot warns about this at startup for any idle time under 15 minutes. When Lichess refuses a challenge because of the limit, lichess-bot waits out the time Lichess gives before it challenges again.

## Contributing

- [AGENTS.md](AGENTS.md): the code rules, layout and commands, for people and coding agents alike.
- [CONTRIBUTING.md](CONTRIBUTING.md): branch names, commit messages, the testing each change needs, versions and releases.

After cloning, turn on the commit-message hook:

```sh
git config core.hooksPath .githooks
```

Before opening a pull request, both checks must pass:

```sh
go test ./...
go tool -modfile=tools/go.mod golangci-lint run ./...
```

## Ground rules

- **Licence:** MIT ([LICENSE](LICENSE)).
- **Original code:** Stone takes ideas and techniques from other engines and the chess programming literature, but never their code.
- **Training data:** neural networks are trained only on Stone's own games and on positions from our own tools ([roadmap](docs/roadmap.md), P4).
