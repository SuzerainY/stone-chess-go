---
name: gauntlet-anchor-quirks
description: Protocol quirks of gauntlet anchors (MinimalChess uppercase promotions, Blunder ignores depth/stop), measured block durations, relay pipe-hop cost, and how a run was continued after an anchor swap
metadata:
  type: project
---

- **MinimalChess 0.5 sends uppercase promotion letters as White** (`a7a8Q`, `a7a8R`), lowercase as Black. fastchess 1.8.3 checks `[a-h][1-8][a-h][1-8][nbrq]` and scores it as an illegal move; no option accepts it (`-strict` only aborts on any WARN, and MinimalChess also triggers "PV continues after fifty-move rule" warnings). 45 of 125 White games lost that way (2026-12-10); the gauntlet's judge charged them to the anchor and failed the block at more than 1%. Dropped by the owner.
- **Blunder 4.0.0 advertises no options, ignores `go depth` and treats `stop` as a no-op**: `go depth 1` searched about 10 s until killed. Probe it only with a clock (`go wtime 1000 btime 1000`, about 25 ms). Promotions are lowercase for both colours.
- **A Prepare-time promotion probe** (both colours, check the bestmove is lowercase UCI) would have caught MinimalChess before any game. uciclient has only nodes and depth limits, so it needs a clock limit first because of Blunder.
- **Block durations, routine size (125 pairs, 75+0.6, concurrency 7)**: 112–114 min against Halogen 3.0 and Rustic Alpha 3.0.0, 111 against Rustic Alpha 2, 86 against MinimalChess (its forfeits shortened it).
- **Relay pipe-hop cost**: a Go relay process forwarding lines adds 8.7 µs mean round trip on this machine (20,000 lines, hot loop; time.Now has 0.5 ms granularity on Windows, so only the mean is usable). Irrelevant at 75+0.6; the real risks of a relay are orphaned engines when fastchess kills the relay (needs a job object) and an identity check that names the relay, not the engine.
- **Continuing a run after an anchor swap** (2026-12-10): identity.txt hashes the whole engines.tsv, so a changed list fails every old block. The valid blocks were copied into a new run directory, with engines-sha256 replaced after a script proved the header, Stone's row and each copied anchor's row byte-identical in the old and new lists (old list kept as engines-2026-12-09.tsv). gauntlet.sh then compares every other identity line with the new build, and the estimate's per-round opening check covers seed, book and fastchess.
