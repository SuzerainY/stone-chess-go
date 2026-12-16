# Stone Chess Roadmap

Stone Chess is a UCI chess engine written in Go. It will play blitz and rapid on Lichess as a BOT account. The goal is **the top 100 of the CCRL Blitz and CCRL 40/15 rating lists on one CPU: ≥ 3550 CCRL Blitz and ≥ 3480 CCRL 40/15**.

This document lists what has to be true for the engine to reach that goal, in the order we should build it. Section 2 describes the pillars the engine rests on. Section 3 lists the phases, each with what to build, what to set up and exit criteria. A phase is done only when its exit criteria are met. Elo numbers are rough guides, not promises.

---

## 1. Defining and measuring the goal

### 1.1 The goal, and how we measure it

- **The goal is real strength, measured on the engine rating lists.** A number on the Lichess site is not the goal.
- **We have two rating scales, and they don't line up:**
  1. **Engine rating lists (CCRL Blitz and 40/15):** the goal, and what we measure ourselves against.
  2. **Lichess BOT rating:** what the public sees.
- **Lichess bot ratings bunch together at the top.** The [Computer Chess Index](https://computer-chess-index.github.io/cci/Lichess-CCI-Bots.html) ran the same engines both in controlled engine matches and on Lichess, rated in 2026. Its scale sets a random-move engine at 0, and it is not tied to CCRL, so only the gaps between engines carry over:
  - A Stockfish 18 bot rated 3521 on CCI plays about **2965–2995** on Lichess. The same engine weakened to 3031 CCI plays about **2590–2677**.
  - A Reckless 0.9 bot rated 3237–3460 CCI plays about **2718–2864** on Lichess.
  - The site's rough fit is `Lichess ≈ CCI / 1.82 + 1000`. **An engine gap of about 180 points shrinks to about 100 on Lichess.** The maintainer notes that this fit puts top engines near 3000 while top humans are near 2800, and that this doesn't add up ([discussion](https://github.com/computer-chess-index/cci/discussions/2)).
  - **So bots playing at 2700–2900 on Lichess are modern NNUE engines far stronger than any human.** Their Lichess numbers compress real strength gaps, so a Lichess rating says little about an engine's CCRL strength.
- **Our targets:**
  - **Main measure:** estimated CCRL Blitz rating, from our own gauntlets against reference engines with published CCRL ratings.
  - **Goal: the top 100 of CCRL Blitz and CCRL 40/15, on one CPU.** On the December 2026 lists (single-CPU engines, best versions only), the 100th engine is rated 3530 on CCRL Blitz and 3467 on CCRL 40/15. The goal is pinned to **≥ 3550 CCRL Blitz and ≥ 3480 CCRL 40/15** on that scale, and the anchors' ratings are frozen from the same lists. The margin covers part of the systematic error between our gauntlet's conditions and CCRL's own testing.
    - **One CPU, because that is what we can measure and gate on.** Lazy SMP (P3) still comes in Phase 6, so a multi-CPU Stone also enters the lists that mix in multi-CPU engines, where Zahak 10.0 is 3333 on 1 CPU and 3441 on 8 CPUs on the December 2026 Blitz list.
    - **The cutoff rises every year.** Being listed in the top 100 at the time is a confirmation, not the gate: CCRL's volunteer testers choose which engines to test and when.
    - **CCRL 40/15** is a long time control on our hardware: a 40/15 gauntlet takes about 3–7 days of the 5800X. It runs at MAJOR releases and phase exits from Phase 6 on; CCRL Blitz stays the routine measure.
  - **Milestones on the way:**
    - **≥ 3000 CCRL Blitz.**
    - **About 3360 CCRL Blitz:** Counter 5.5, the strongest Go engine on the December 2026 single-CPU lists (below).
  - **The Chess960 and Chess324 lists are side benefits, not goals.** Our goal, milestones and Lichess play are standard chess. On the December 2026 lists, the CCRL 40/2 FRC (Chess960) top 100 starts at about 3050 CCRL Blitz-equivalent, and the CCRL Chess324 list rates only invited engines, the weakest at about 3650. Being listed depends on the testers.
  - **Lichess bot rating is for monitoring only.** Bot ratings bunch together at the top, so it cannot track our CCRL progress. Use the rating to catch regressions and deployment problems, not to judge whether we met the goal.
- **Lichess leaderboard rules** (if we want to appear on it): at least 30 rated games, a rated game in the last week, and rating deviation under 75 ([source](https://lichess.org/team/leaderboards-of-bots-and-engines)).

### 1.2 Reference point: Go engines on CCRL

[Zahak](https://github.com/amanjpro/zahak) is a Go engine, archived in April 2026. Its versions' ratings on the CCRL Blitz list of 5 December 2026 show what is possible in Go and how fast strength grew:

| Version | CCRL Blitz (1 CPU) | What changed |
|---|---|---|
| 0.2.1 | 1738 | Basic alpha-beta engine |
| 1.0.0 | 1938 | |
| 3.0 | 2363 | Mature search, hand-written evaluation (HCE) |
| 5.0 | 2726 | Strong HCE and search |
| 6.2 | 2826 | Last version without a net |
| 7.1 | 2972 | **First NNUE replaces HCE** (small 769→128→1 net, ~58M self-play positions) |
| 9.0 | 3291 | NNUE and search refined (3392 on 8 CPUs) |
| 10.0 | 3333 | Its last version (3441 on 8 CPUs) |

Takeaways:
1. Go engines have been in the CCRL top 100. Zahak, Combusken and Counter all were in 2021–2023: for example Zahak 9.0 on 8 CPUs was #28 on CCRL Blitz in April 2022, and Zahak 8.0 on 1 CPU was #60 on CCRL 40/15 in November 2021. The #100 cutoff has since risen from about 2970 to about 3540 as NNUE engines filled the lists, so no Go engine is in today's top 100. The strongest on one CPU on the December 2026 lists is Counter 5.5, at 3360 CCRL Blitz, about 190 below our goal (Zahak 10.0 reaches 3441 on 8 CPUs).
2. A hand-written evaluation is not a hard ceiling, but it is a slow road. On the 5 December 2026 list, the best hand-written Go versions are Combusken 1.4.0 at 3177 and Counter 4.0 at 3152, each after years of tuning, and Stockfish 11, the last Stockfish with a hand-written evaluation, is at 3563. Zahak's peaked at 2826 (6.2). Each engine's first release with a neural network then gained about 90–150 on one CPU: Zahak 6.2 to 7.1 +146, Counter 4.1 to 5.0 +145, Stockfish 11 to 12 +93. Those releases include other changes too, so the gains are not the net's alone.
3. Most of the gain came from many small changes, each tested in engine-vs-engine matches.

Other Go engines: [Counter](https://github.com/ChizhovVadim/CounterGo), still developed and the strongest Go engine on one CPU on the December 2026 lists; [Combusken](https://github.com/mhib/combusken), archived in 2023; and [chess-3](https://github.com/paulsonkoly/chess-3), which reports 2793 CCRL at v2.0.

---

## 2. What must be true: the pillars

These pillars all have to hold at once. A weakness in one of them costs more Elo than strength in another gains.

### P1. Correctness, before speed or strength
- Move generation passes the full standard perft suite: start position, Kiwipete, the CPW positions, and edge cases for en passant, castling and promotion.
- The engine never plays an illegal move, never crashes, and never loses on time. One lost game costs more rating than most search improvements gain.
- UCI is implemented fully and robustly: `position`, `go` with all time controls, `stop`, `ponderhit`, `setoption`, `isready`. It also handles bad input safely.
- Draw rules are handled: threefold repetition, the 50-move rule and insufficient material.

### P2. A fast core
- Board representation uses bitboards with magic lookups for sliding pieces. Make and unmake are incremental, and Zobrist hashes are updated incrementally.
- **No heap allocation in the search hot path.** Move lists, search stacks and NNUE buffers are preallocated, and Go's garbage collector never runs mid-search.
- We track speed as numbers over time: perft nodes per second (bulk counting) and search NPS on a fixed benchmark. Every build runs a `bench` command, which also gives a node count to tell versions apart.

### P3. A strong search
In rough order of when to add each technique:
- **Basics:** iterative deepening, alpha-beta with negamax, quiescence search, transposition table.
- **Move ordering:** TT move, MVV-LVA and SEE for captures, killer moves, history, counter-move and continuation history.
- **Search refinements:** PVS, aspiration windows, null-move pruning, late move reductions (LMR), reverse futility pruning, futility pruning, late move pruning, SEE pruning, check extensions, internal iterative reductions, razoring.
- **Advanced:** singular extensions with multi-cut, correction history, improving heuristics, tuned LMR tables.
- **Multi-threading:** Lazy SMP using goroutines and a shared lockless TT. Rapid games give enough time for several threads to pay off.

### P4. A strong evaluation: NNUE
- **Stage A:** a simple, tuned HCE: material, piece-square tables, mobility, pawn structure and king safety. Weights are tuned with Texel tuning. This gives us a working engine and produces the first training data.
- **Stage B:** the first NNUE, a perspective net `(768 → N)×2 → 1` with an incrementally updated accumulator and quantized integer inference.
- **Stage C:** scale the net: a larger hidden layer, king input buckets, output buckets and more data. For example, one hobby-engine author reported king buckets as their biggest single gain, about +80 Elo.
- **Training:** with [bullet](https://github.com/jw1912/bullet), a Rust/CUDA trainer used by many top engines, on the RTX 3070. The trainer's language does not matter because the engine embeds the finished net with `go:embed`.
- **Training data: positions from public CC0 games and from our own self-play, with every label from our own engine.** That keeps the nets free of attribution duties (P10) and makes them our own work.
  1. **Positions from the [Lichess open database](https://database.lichess.org/)** (CC0): rated blitz, rapid and classical games with both players rated 2000 or more, several positions per game after the opening.
  2. **Our own self-play**, from varied opening positions. Its share grows as the engine gets stronger: each net helps produce better data for the next.
  3. **Self-play from Chess960 variant starts:** Double Fischer Random (DFRC: each side's back rank is an independent Chess960 setup, which contains both Chess960 and Chess324) and Chess324 (king and rooks on their home squares, the other pieces shuffled). Variant positions widen the pawn structures and piece placements the net sees, which should help it generalise. Their share of the data is settled by SPRT on standard chess.
- **Labels:** our engine scores every position with a soft node limit (no new iteration after N nodes, plus a hard cap) and records the depth and nodes reached. A node limit, not a fixed depth, keeps the cost predictable and keeps its meaning when the search changes. Game results for the WDL label come from our own games. Results of human games are used only if an SPRT shows they help, because they reflect mistakes made later in the game, not the position.
- **Not used:** evaluations from other engines, including Lichess's published evaluations (mixed Stockfish versions, no game results, positions skewed toward analysis); and any dataset whose licence requires attribution or share-alike, such as [Leela Chess Zero training data](https://lczero.org/blog/2021/06/the-importance-of-open-data) (Open Database License).
- **Data quality matters more than volume.** Filter out positions in check, positions where the best move is a capture, and positions with lopsided scores. Every new dataset or mix has to beat the current net by SPRT. Keep an internal log of which data each net was trained on.

### P5. Time management for blitz and rapid
- Allocate time from the remaining clock, the increment and moves to go, with soft and hard limits.
- Stop early when the best move is stable or clearly winning, and think longer when the best move keeps changing or the score drops.
- Use a move-overhead setting to cover Lichess network latency. The servers appear to be in France, and from a US home connection that adds about 100 ms per move.
- **Blitz with no increment (3+0, 5+0)** carries the most risk of time losses, so stress-test it.
- **Rapid** gives deep searches. That raises the value of the long-time-control SPRT gate (P6), larger hash tables (512 MB–2 GB), Lazy SMP and good use of the extra thinking time.
- We don't play or tune for bullet.
- Pondering: thinking on the opponent's time (supported by lichess-bot) is a cheap gain. It is worth more at rapid time controls.

### P6. Measurement: every Elo claim is tested
- **SPRT testing** with [fastchess](https://github.com/Disservin/fastchess) or cutechess-cli, using a standard opening book. Every change to the bench count plays one SPRT at a short time control (STC, about 8+0.08 s), 10 nElo wide and capped at 8,000 games. The rule is permanent and deliberately spends less on minor improvements: we don't have the machines to prove small gains, which take the longest to test. **A non-regression guard at a long time control (LTC, about 40+0.4 s), capped at 3,000 games,** covers what STC can't show, because blitz and rapid reach depths STC never sees: changes to the TT, time management and nets, our own ideas and tuned constants. Standard search features skip their own guard and are guarded in batches of five.
- **Rule:** no change that claims to add strength is merged without passing SPRT against `main`. Code cleanups must show the same `bench` node count. A release happens only after it beats the previous release in testing. The exact bounds, commit trailers and release gate are in [CONTRIBUTING.md](../CONTRIBUTING.md).
- **Gauntlet:** a fixed set of reference engines with known CCRL ratings, run at each milestone to update our CCRL estimate.
- **Game review:** a tool compares each move of Stone's games with a strong reference engine. The engine is passed by path, as fastchess is, and is never named in the repository or run in CI. Every bug the review finds becomes a Go test. Positions where Stone made a real error go into a regression suite whose solve rate is for information only: it is never a gate and never tuned against. An entry is one of two kinds:
  - a best move (`bm`), when a deep reference run finds one clearly best move; solved when Stone plays it;
  - an avoided move (`am`), when Stone plays a move that a deep reference run puts at least 15 win% below the best move, but several moves are good; solved when Stone plays anything else. This covers errors such as a queen check in the opening, where the right reply is a matter of taste but the played move is clearly bad.
- **The SPRT opening book.** Strong engines draw most games from balanced openings, which starves SPRTs of signal. Stockfish therefore tests on Stefan Pohl's unbalanced UHO books, where one side starts with a clear edge. Stone's SPRTs move to such a book only when it is measured to help:
  - **Trigger:** the game draw rate, drawn games divided by games from the `Games:` line of fastchess's results, pooled over the most recent LTC SPRTs, at least 6,000 games in total, reaches about 60%. fastchess's `DrawRatio` is not the draw rate: with pentanomial statistics it counts the pairs that scored 1–1, and it read 70% in a run where 22% of games were drawn. In December 2026 the STC draw rate is about 22–24%. The trigger is expected around 2900–3200 CCRL, after the first NNUE (an estimate). Below about 50% draws an unbalanced book only makes SPRTs longer (a model estimate).
  - **Calibration, when the trigger fires:** the same two probes are played on both books, main at twice the time against main, and main against the previous net, or against the evaluation changes since the last gauntlet reverted together: a gap of at least about 40 nElo on the balanced book. At STC that is 3,000 pairs per book per probe; at LTC, 1,500 pairs per book for the time-odds probe. The book's efficiency is the square of the ratio of the nElo it measures to the nElo the balanced book measures, because the games an SPRT needs go as 1/nElo². SPRTs switch if the time-odds probe's efficiency is at least 1.3 at LTC and at least 1.0 at STC, and the evaluation probe's efficiency at STC is at least 0.8; otherwise the check is repeated at the next gauntlet. The evaluation probe checks that the book doesn't hurt evaluation testing; it is not a precise measurement. The calibration costs about two days of the 5800X (an estimate).
  - **Books:** `UHO_Lichess_4852_v1.epd`, Fishtest's default, and the milder `UHO_XXL_+0.80_+1.09.pgn`, both from official-stockfish/books (CC0-1.0). The one chosen gives a self-play LTC draw rate of 45–60%. UHO 2024 is not used, because it is published without a licence.
  - **Tooling, before the calibration:** a table of pinned books (name and SHA-256 hashes) shared by the fetch, SPRT and gauntlet scripts; an SPRT script that refuses a book not in the table, takes the book's format from it, names the book at the end of the trailer, records its SHA-256 with the run, and prints the game draw rate; a script for the calibration probes that plays a fixed number of pairs with no SPRT stop and can give one engine twice the time; and a gauntlet script that refuses any book except `8moves_v3.pgn`. A tooling PR with an unchanged bench count can land at any time before then.
  - **The switch** is its own PR, carrying the calibration and a 2,000-game STC run of main against itself on the new book: it checks that the starts it plays parse (including Black to move), that there are no crashes, illegal moves or time losses, and that the slot effect is within its 95% error, about ±15 nElo at 2,000 games. Stone's FEN parser also reads every line of the book once. STC and LTC switch together.
- **Later:** [OpenBench](https://github.com/AndyGrant/OpenBench) for distributed testing and SPSA parameter tuning. One author reported +30 Elo from OpenBench's SPSA tuner alone.

### P7. Lichess deployment and operations
- **Bridge:** [lichess-bot](https://github.com/lichess-bot-devs/lichess-bot) (Python 3.11+) runs our UCI binary, pinned to an upstream commit. Upstream took our fix that stops a timed-out challenge from being sent twice, which once started two games at once ([lichess-bot-devs/lichess-bot#1276](https://github.com/lichess-bot-devs/lichess-bot/pull/1276)), so we no longer keep a fork. Later we can write a native Go Bot API client if we need tighter control.
- **Account:** a **new** Lichess account, upgraded to BOT. The upgrade cannot be undone, and an account that has played games cannot be upgraded. Its OAuth token needs the `bot:play` scope.
- **Token:** kept in Infisical (environment `prod`, secret `LICHESS_BOT_TOKEN`). It reaches lichess-bot only through `infisical run`, so it is never written to `config.yml`, logs or the repository. The Infisical project file (`.infisical.json`) is not committed. If the token leaks: stop the bot, revoke the token on Lichess, create a new `bot:play` token and replace it in Infisical. A leaked token can get the account closed, and a closed account loses its rating history. The Phase 5 mini PC signs in with a read-only Infisical machine identity instead of `infisical login`.
- **Start and stop:** the bot starts only after the token passes a check against `/api/account`. It starts only on a build whose bench matches the intended release, and only one instance ever runs. Stopping is graceful: stop accepting challenges, let games in progress finish, then exit. A bot killed mid-game loses on time. The runbook goes in a "Playing on Lichess" section of the README, written with the Phase 2 lichess-bot setup.
- **Challenge settings:** accept blitz and rapid only. Use concurrency 1 so a game never shares cores. Rapid games are long, so the rating will settle slowly; seek out opponents with matchmaking.
- **Extras:** Syzygy tablebases (local 5-piece, or Lichess's online tablebase through lichess-bot), an optional opening book for variety, and resign/draw rules set conservatively.
- **Rules:** bots cannot play UltraBullet. Keep to one API request at a time ([API tips](https://lichess.org/page/api-tips)). The bot's profile must say it is an engine.
- **Monitoring:** save every game's PGN. Track time losses, crashes, illegal moves and rating over time.
- **What live games are for:** finding bugs, checking time use and lag, judging openings, collecting test positions, following the rating trend, and evidence of how Stone plays against humans. Never Elo claims: only SPRT makes those (P6).
- **Review cadence:** a bug scan after every session, and a batch review (P6) weekly or every 50 games, whichever comes later. A bug counts after one game; any other pattern counts only when it shows in at least 3 games against different opponents, in a batch of at least 30 games.

### P8. Go toolchain and performance
- **Toolchain: Go 1.27, pinned exactly.** `go.mod` declares `go 1.27` and an exact `toolchain go1.27.x` line, so every machine builds with the same compiler. Go 1.27 (released 2026-08-19) changed the amd64 `archsimd` API from 1.26 ([release post](https://go.googlesource.com/website/+/refs/heads/master/_content/blog/go1.27.md)), so our SIMD code is written against 1.27.
- **Compiler upgrades are engine changes.** A new Go version can change speed. An upgrade (Go 1.28 is expected around February 2027) needs the same `bench` node count, an NPS check and a no-regression SPRT before it is merged.
- **Target instruction set: x86-64-v3 (AVX2, BMI2, FMA).** Releases build with `GOAMD64=v3`. The Ryzen 7 5800X (Zen 3) supports AVX2 but not AVX-512, so AVX2 is the SIMD target. Any machine we run on must support v3.
- **SIMD for NNUE inference.** Stable Go has no portable SIMD and no auto-vectoriser: a scalar loop stays scalar. `simd/archsimd` is experimental and enabled with `GOEXPERIMENT=simd` ([Go blog](https://go.dev/blog/simd-experiment)). On the 5800X, adding one weight row and subtracting another across 1024 int16 lanes takes 790 ns in scalar Go, 49 ns with `archsimd` and 27 ns in hand-written AVX2 assembly, all bit-identical (measured December 2026). Scalar inference would cut NPS three- to five-fold even for a 256-wide net, so:
  1. **The first net uses `archsimd`**, in a build-tagged file, with a scalar version kept as the bit-identical reference and always tested. Release binaries, the stress test and the gauntlet all use the `archsimd` build.
  2. **Hand-written Go assembly** replaces a kernel only when the kernel is at least 5% of the profile, the projected bench gain (its share × (1 − 1/speed-up)) is at least 3%, and the net's architecture is frozen: the current release net's, unchanged through one retraining generation. Assembly follows the rules in AGENTS.md.
  3. AVX-512 and VNNI kernels, which the 5800X cannot run, are never used to make speed decisions.

  **Avoid cgo** because its per-call overhead is too high, and avoid `unsafe` and disabling bounds checks.
- **Bounds checks:** write hot loops so the compiler can remove bounds checks. Check with `-gcflags=-d=ssa/check_bce`.
- **Intrinsics:** `math/bits` (`OnesCount64`, `TrailingZeros64`) compiles to native instructions. There is no PEXT intrinsic, so use magic bitboards.
- **PGO:** every `stone` build uses profile-guided optimisation from a committed `bench` CPU profile (`cmd/stone/default.pgo`), regenerated at each release gate. It measured +10.4% NPS in December 2026, mostly by inlining move-generation and make helpers that the code-size limits split above the normal inline budget. The profile comes from the bench, which is deterministic; it is checked once against a profile of game-length searches and replaced only if that one is more than 2% faster in game conditions.
- **Hot functions after an edit:** PGO marks a call as hot by its line offset in the calling function, so an edit to a hot function changes what the committed profile inlines until the profile is refreshed. In December 2026, moving the move generation and ordering out of the main search's move loop measured +3.8% NPS with the committed profile: its hot lines then fell on make and unmake, which the compiler inlined in place of the recursive search call. A speed claim for a change to a hot function is measured with fresh profiles for both builds (`scripts/nps-ab.sh --fresh-pgo`), and the committed profile is refreshed after each merged search feature. Per-node setup sits in its own function, outside the move loop, so the loop stays small whatever the profile inlines. A speed change that moves the abort, node-limit or time checks also passes the test that every node limit is exact, because the bench count cannot show where a search stops.
- **What speed is worth, and when.** Murphy's estimates: a doubling of NPS is worth about 70–110 Elo at STC today, 55–75 in Phase 6 and 50–65 in Phase 8, less at longer time controls; one time-odds calibration (the same probe as the SPRT book calibration, P6) replaces these numbers with our own. Speed work is timed by phase:
  - **Phase 4:** PGO, a measurement script for speed claims, with fresh profiles (`--fresh-pgo`) for speed claims on hot functions, a test that keeps named hot functions inlined, and data layouts that are designed for speed once because changing them later costs SPRTs: the TT entry (two 64-bit words, four to a 64-byte bucket, indexed with `bits.Mul64`, one pointer-free allocation, prefetched by a small assembly stub) and the Undo record. No speed work on the hand-written evaluation, which the net replaces, and no micro-tuning of move generation.
  - **Phase 5:** an int16 accumulator, updated incrementally and lazily, in a per-ply stack, with one fused kernel per move type, in `archsimd`.
  - **Phase 6:** AVX2 assembly for the accumulator once the net's architecture is frozen; accumulator caches for king buckets; Lazy SMP.
  - **Phase 8:** int8 first-layer kernels in assembly (AVX2 `archsimd` has no int16-to-int8 pack) and pure speed work, which then costs no SPRT games. Net size is chosen by results at equal time, not equal nodes, and with the weights' footprint stated against the 32 MB L3 shared by concurrent games.
- **GC:** zero allocations during search (P2). Use `GOGC`/`debug.SetGCPercent` if needed. Check memory with `-benchmem` and `pprof`.

### P9. Compute and hosting
Three jobs need compute:

| Job | Needs | Notes |
|---|---|---|
| **Playing on Lichess** | Always on; **dedicated cores that no other job uses during a game**; stable network | Sharing cores with testing causes weaker play and time losses. It needs few cores: our goal is measured on 1 CPU, and extra threads are bonus strength. |
| **SPRT testing and gauntlets** | As many CPU threads as possible for many hours | This limits how fast we improve. More games per hour means more changes tested per week. |
| **Training data and training** | CPU for generating and scoring positions; GPU for training | The RTX 3070 (8 GB, CUDA) can train the nets we need with bullet. Generating the data is the slow part, and it uses the CPU. |

**What must be true:** the bot has dedicated cores and runs 24/7, and testing has enough CPU to run SPRT continuously. Cloud hosting is not required.

**Hardware over time:**
- **Phases 0–4: the personal PC does everything.** Ryzen 7 5800X (8 cores, 16 threads, AVX2) and RTX 3070. Testing and data generation run when the bot is offline. The bot plays casual games in time slots set aside for it.
- **Phase 5: a dedicated bot host, a home mini PC.** An 8-core Zen 4 mini PC, such as one with a Ryzen 7 8845HS/8745HS, costs about $600–900 once at late-2026 prices. It gives 8 physical cores and draws about 15 W at idle. The bot gets the mini PC to itself, and the 5800X runs testing and data generation full time.
  - Cloud was considered and rejected on cost. After Hetzner's June 2026 price rises, 4 dedicated vCPUs (about 2 physical cores) cost about €86/month ([webhosting.today](https://webhosting.today/2026/06/18/hetzners-price-increases-reached-209-the-30-headline-applied-to-a-different-tier/), [wz-it](https://wz-it.com/en/blog/hetzner-cloud-vs-dedicated-server/)). The mini PC pays for itself within a year.
  - **Fallback:** if home internet or power causes time losses or disconnects, move the bot to an EU VPS with dedicated cores. Shared or burstable vCPUs are never acceptable.
- **The mini PC stays the dedicated bot host** from Phase 5 on, keeping the bot live on Lichess and on our website. It runs no testing or data generation.
- **Rented compute: a planned budget of $50–100 a month**, spent by the owner on the team's recommendation. Rented machines take the work that would otherwise lock the 5800X for days.
  - **Phase 4: nothing is rented.** SPRTs at [0, 10] are cheap enough for the 5800X.
  - **Phase 5: hourly bursts for data generation.** Nothing is rented until the data-generation tool exists. Its throughput is then measured on a few hours of hourly or spot servers (for example 16 dedicated Zen 4 cores at about $0.30 an hour spot, roughly 1.4 times the 5800X: an estimate) before any monthly commitment. The first net's data is expected to take about a day of the 5800X, so the need grows with later generations, higher node limits and the slower NNUE evaluation.
  - **Phase 6 onward: add testing capacity when it limits progress.** That is when the budget matters most: about two-thirds for steady SPRT capacity, through OpenBench workers on rented bare metal or local machines, and one-third for data-generation bursts. Testing capacity is rented when SPRT-ready patches wait more than about 3–5 days, or SPRTs keep the 5800X more than about 80% busy for two weeks. A second GPU is not needed. Phase 8 needs more than this budget.
- **What runs where:**
  - **Data generation runs on any machine with dedicated cores.** Labels at a node limit, with one thread and a fixed TT size, are the same on every machine. Each dataset records the binary's hash and bench count, and about 1,000 of its positions are relabelled at home and must match exactly.
  - **SPRTs run only on dedicated bare metal**, never on shared, burstable or cloud vCPUs, whose timing noise and preemption distort fixed-time tests. An SPRT's evidence names the machine it ran on.
  - **Gauntlets stay on the 5800X.** Their time control is calibrated to its speed, and another machine would need its own calibration and a fresh baseline.
- **Rented machines hold no secrets:** no Lichess token, no Infisical identity and no GitHub credentials, only our SSH public key, with the firewall open for SSH alone. The home PC builds the binary, copies it and the run's settings out, and pulls the results back; the rented machine never connects to us. Before a run, the machine must start the x86-64-v3 binary and reproduce the bench count. Spot servers get billing alerts and automatic shutdown, and are never left idle.

### P10. Ownership: our code, our licence
- **The engine is MIT-licensed and written from scratch.** We borrow ideas and techniques from other engines and the literature, **never code**. That keeps the project free of attribution duties and of GPL obligations (Stockfish and most top engines are GPL).
- Tools used only during development, such as bullet, fastchess, OpenBench and lichess-bot, are not part of our binary, so their licences don't affect ours.
- Embedded nets are trained only on data allowed under P4.

---

## 3. Phased plan

| Phase | Theme | Expected CCRL Blitz |
|---|---|---|
| 0 | Project foundation | — |
| 1 | Chess core | — |
| 2 | First playable engine, live on Lichess | ~1600–1900; measured 1732 ± 23 (`v0.1.0`) |
| 3 | Test infrastructure | (method) |
| 4 | Search core | ~2300–2500 |
| 5 | Evaluation, first NNUE, dedicated bot host | ~2450–2650 with the tuned HCE (`v1.0.0`); ~2600–2850 with the first NNUE (`v2.0.0`) |
| 6 | Strength scaling | **≥ 3000** on the way, exit about 3200 |
| 7 | Production on Lichess | Lichess rating stable and free of time losses |
| 8 | Top 100 on CCRL | **≥ 3550 CCRL Blitz and ≥ 3480 CCRL 40/15 on one CPU** (`v3.0.0`) |

**Release strength:** one row per release, added by a `docs` PR after its tag (CONTRIBUTING section 7). The SPRT and gauntlet figures are our own measurements, normally from the release gate; a row says when and on what build otherwise. The gauntlet figure is our estimate on the CCRL Blitz scale, not a CCRL rating: its ± (95%) covers the games and the anchors' rating errors and leaves out systematic error, such as the time control's speed factor, the narrow anchor pool, and our play without tablebases or adjudication. We have no 40/15 estimate yet. The published columns show — until CCRL testers rate the release, and then let us check our estimate against CCRL. A published cell gives the rating, its ±, the number of games and the date it was read, for example `1745 ± 30 (412 games, read 2027-01-15)`. Corrections are made by PR.

| Version | Date | SPRT vs previous release (LTC nElo ±, games) | Gauntlet CCRL Blitz estimate (±) | Net | CCRL Blitz (published) | CCRL 40/15 (published) |
|---|---|---|---|---|---|---|
| `v0.1.0` | 2026-12-07 | none (first release) | 1732 ± 23 (measured 2026-12-11 on main at 0400a26, same bench as v0.1.0) | none (hand-written eval) | — | — |
| `v0.2.0` | 2026-12-13 | +620.3 ± 38.1 (320 games) | 2146 ± 23 | none (hand-written eval) | — | — |

### Phase 0: Project foundation
- **Set up:** install Go 1.27 on the 5800X. Create the Go module with `go 1.27` and the pinned `toolchain go1.27.x` line (P8). Set `GOAMD64=v3` in release builds.
- **Build:** the project layout and code rules in [AGENTS.md](../AGENTS.md), enforced by golangci-lint and the `internal/conventions` tests; CI (lint, tests, and a check that each commit's `Bench:` line matches the code); a `bench` command; release builds for linux/amd64 and windows/amd64, stamped with their version from git.
- **Ground rules:** the README states the MIT licence and the ideas-not-code rule (P10). [CONTRIBUTING.md](../CONTRIBUTING.md) defines branch names, commit messages, evidence rules, versions and the release gate.
- **Set up on GitHub:** squash-only merging, a ruleset protecting `main`, and required status checks ([CONTRIBUTING.md](../CONTRIBUTING.md) section 9).
- **Exit criteria:** CI is green on a skeleton binary that answers `uci` and prints `bench` output; `main` is protected.

### Phase 1: Chess core
- **Build:** bitboards, magic bitboards, legal move generation, Zobrist hashing, FEN parsing and output.
- **Design:**
  - **Standard chess only.** lichess-bot is configured to accept only standard chess. Chess960 support comes in Phases 4 and 5, for training data and for Chess960 games on Lichess.
  - **Moves** are 16 bits: from, to, a kind (normal, promotion, en passant, castling) and the promotion piece. Castling was first encoded as the king's move to g1, c1, g8 or c8, its UCI form; Phase 4 changes it to king takes rook.
  - **Sliding attacks** use fancy magic bitboards. The magic factors are stored as data; a test regenerates them from a fixed seed and checks every lookup against a ray walk.
  - **Move generation is fully legal**, using check and pin masks. A pseudo-legal generator with a legality filter exists only in tests, as an oracle.
  - **The move list holds 512 moves.** 218 is the maximum only for reachable positions. With legal FEN material, no position can have more than 323 legal moves, and a test derives that bound.
  - **Make and unmake** update the position and its hash incrementally. A test checks every perft node: unmake restores the position exactly, and the incremental hash equals one computed from scratch.
  - **The en passant square is set and hashed only when a legal en passant capture exists** (FIDE article 9.2). One function decides this for both FEN loading and make, so a position has the same key however it was reached.
  - **The position stores state that later phases need:** the halfmove clock, and the hash of every position since the last irreversible move, for repetition detection. Testing for draws is Phase 2.
  - **`attackersTo(square, occupancy)`** is part of the board. Legal move generation needs it, and SEE reuses it later.
- **FEN:**
  - **Rejected:**
    - a malformed string;
    - anything other than exactly one king per side;
    - pawns on the first or eighth rank;
    - the side not to move being in check;
    - three or more pieces giving check;
    - an en passant square on the wrong rank;
    - material that cannot arise in a game: more than 8 pawns, or more promoted pieces than missing pawns.
  - **Normalised:**
    - castling rights that don't match the king and rook placement are dropped;
    - an en passant square is kept only if the pawn that just made the double move stands beyond the en passant square (e5 for e6), the square it started from and the en passant square are both empty, and a legal en passant capture exists; otherwise it is cleared;
    - missing halfmove and fullmove fields default to 0 and 1.
- **Perft suite:**
  - **The fast set runs in every `go test`:** start position, Kiwipete, the CPW positions 3–6, and known edge cases (en passant pins and checks, castling rights and checks, promotions and underpromotions, discovered and double check, stalemate).
  - **The deep set runs in CI when `STONE_PERFT_DEEP=1`:** start position depth 6, Kiwipete depth 5, CPW 3 depth 7, CPW 4 depth 6, CPW 5 and 6 depth 5.
  - Every node count is confirmed by two independent sources (published tables, or a reference engine's `go perft`), and our oracle must match, before it is committed.
- **Bench** stays at 0 nodes through Phase 1. It fingerprints the search, and perft counts are fixed by the rules of chess.
- **Exit criteria:** **the full perft suite passes**; perft speed is recorded as the first performance baseline in [docs/performance.md](performance.md). The baseline is the median of 5 runs of a `GOAMD64=v3` build: start position depth 6 and Kiwipete depth 5, both with bulk counting and with every leaf made.

### Phase 2: First playable engine, live on Lichess
- **Build:** UCI; alpha-beta, iterative deepening, quiescence search, MVV-LVA ordering; material and PST evaluation; basic time management (P5).
- **Evaluation:**
  - **Tapered** between a middlegame and an endgame score by a game phase computed from material: knight and bishop 1, rook 2, queen 4, capped at 24.
  - **Our own values.** Material and piece-square tables are built by functions from simple rules: centralise the pieces, advance the pawns, shelter the king in the middlegame and centralise it in the endgame. Published tables such as PeSTO's are not copied (P10). Phase 5 replaces the values with Texel-tuned ones.
  - **A mop-up term**, used only against a bare king, rewards driving that king to the edge and bringing the kings together, so won endings are converted.
  - **Three extras** go beyond material and piece-square tables: a bishop pair bonus, a tempo bonus for the side to move, and a drawish scale that quarters the score when the leading side has no pawns and leads by at most a bishop in pieces.
  - **Scores** are centipawns from the side to move's view. A draw scores 0, with no contempt. Mate scores count from the root, so the engine plays the shortest mate.
- **Search:**
  - **Negamax alpha-beta with iterative deepening,** to at most 128 plies. 100 plies of game history plus 128 fit in the position's 256-key history, and a test checks the sum.
  - **Quiescence search** covers captures, promoting only to a queen, and quiet queen promotions. In check it searches every evasion, underpromotions included, with no stand-pat, and scores checkmate, so a mate in N is found at depth 2N−1 without a check extension.
  - **Move order:** the previous iteration's principal-variation move first; then captures by MVV-LVA, with a capture that promotes to a queen first; then quiet queen promotions; then quiet moves; then underpromotions, capturing or not.
  - **Everything else waits for Phase 4,** where each feature is measured by SPRT: the TT, killers, history, PVS, aspiration windows, pruning, reductions and extensions.
  - **The search runs on its own goroutine.** The UCI loop keeps reading: `isready` is answered at once, and `stop` ends the search with a `bestmove`. One `info` line is sent per completed depth. The search allocates nothing, and a test checks it.
  - **The root always returns a searched move,** even when the root position is drawn: depth 1 always completes, and `stop` and the hard limit are honoured only after it. A test bounds the nodes depth 1 searches: at most 300,000 on a melee of ten queens and 5,000 on Kiwipete. Move ordering is what bounds the cost of depth 1, since unordered quiescence searches 63 million nodes on Kiwipete at depth 1, so the bound also catches an ordering regression. The risk of depth 1 overrunning the hard limit is accepted until Phase 4: 300,000 nodes is about 40 ms, while flagging at 1 second left would take about 5 million. `bestmove 0000` is sent only when there is no legal move.
- **Time management:**
  - Elapsed time is counted from the arrival of `go`. A `Move Overhead` option, 100 ms by default, is subtracted from the clock, leaving at least 1 ms, so even a non-positive clock gets a move.
  - The soft limit is the remaining time divided by the moves left, plus three quarters of the increment, minus `Move Overhead`, and at least 1 ms. The moves left are `movestogo` capped at 50, or 30 to 50 estimated from the material on the board, never from the move number. Games without increment must not flag in long endings: with 20 to 40 moves left and no overhead taken from each move, a 3+0 game that reached the hard limit every move flagged after 49 moves, and with 30 to 50 and the overhead taken it lasts 96. A test plays 200 seeded 3+0 games that spend the hard limit and the lag measured on Lichess every move (150 ms, or 400 ms on a random one move in four), with the Lichess `Move Overhead`, and requires every game to last at least 90 moves.
  - The hard limit is the smaller of three times the soft limit and two fifths of the remaining time, and the soft limit is capped at the hard limit.
  - A new depth starts only before half the soft limit has passed. From depth 2 on, the hard limit and `stop` are checked every 1024 nodes.
  - With one legal move, or once a completed depth proves a mate for either side, a search with a time limit moves at once. Without pruning a proven mate score is exact, so more search cannot change the move.
  - `go movetime T` uses T minus `Move Overhead`, at least 1 ms, as both limits. `go depth N` searches to depth N, at most 128. `go nodes` and `go infinite` have no time limit, and `go infinite` sends `bestmove` only after `stop`.
- **Draws:** threefold repetition, the 50-move rule and insufficient material are detected before `v0.1.0`. Repetition counts twofold inside the search tree and threefold against the game history. If the move that brings the halfmove clock to 100 gives checkmate, the checkmate stands. A halfmove clock of 100 or more counts as the 50-move rule reached. Insufficient material covers only KvK, KNvK, KBvK, and positions with nothing but kings and bishops where every bishop stands on the same colour. KNNvK and KNvKN are not draws by rule: mate is still possible.
  - **Order at every node below the root:** the ply limit, the 50-move rule (a side in check with no legal move is still mated), insufficient material, then the repetition scan. Because the 50-move rule comes first, the scan never looks back more than 99 plies. It looks back only as far as the halfmove clock and the plies played, and from Phase 4 it stops at a null move.
  - **The root is never scored as a draw.** The engine never offers or claims a draw.
- **Bench:** `stone bench` searches a fixed set of our own positions to a fixed depth, on one thread, with no time limit, so its node count is the same on every machine. The depth is at least 3 more than the deepest depth at which a pruning rule acts, so every rule acts over its whole range two plies or more below the root, in more than one iteration; a test checks it. Search and evaluation are built while the count stays 0. One PR then switches `go` and `bench` to the search together, and that PR carries the first search's evidence. From then on, every change to the count needs SPRT, unless it changes only the bench itself (CONTRIBUTING section 4). The evaluation values are settled before that PR and stay unchanged until Phase 5 replaces them, with two exceptions. First, the evaluation is scaled toward a draw as the halfmove clock approaches the 50-move rule (score × (200 − halfmove clock) / 200), tested as a fix: a non-regression SPRT plus the conversion test positions. It lands in Phase 5, before any training data is labelled. Second, a passed-pawn term is added in Phase 4, right after the transposition table and before any other search feature: a bonus by rank, larger when the stop square is empty and not attacked by the enemy king or pawns, and adjusted by both kings' distances to the stop square. Its values are set by formula, not hand-tuned, Phase 5's Texel tuning re-fits them, and it is tested by a gainer SPRT.
- **Opening book:** `8moves_v3.pgn` from [official-stockfish/books](https://github.com/official-stockfish/books) (CC0-1.0), fetched by a script pinned to a commit and a SHA-256 hash, and never committed. Self-play tests and SPRTs use it from Phase 2 on. SPRTs move to an unbalanced book only when a calibration shows it helps (P6). The gauntlet stays on this book for good.
- **The first search's evidence:** the first engine has no earlier engine to SPRT against, so CI waives the `STC:` requirement only when the base branch's bench count is exactly 0. Instead it must:
  - score at least 99% in 200 fastchess games against a random mover at 10+0.1, and play 100 more at 3+0, all with no crashes, illegal moves or time losses. These fastchess time controls, and those in `v0.1.0` below, are base+increment in seconds, not the minutes used for human play elsewhere in this roadmap, so in the 3+0 games, where the 100 ms `Move Overhead` exceeds each move's share of the clock, Stone plays at the 1 ms floor throughout. The random mover is our own tool, seeded so that games differ. Every lost or drawn game is reviewed as a possible bug.
  - solve a mate-in-1 to mate-in-3 suite of our own positions at fixed depth: a mate in N is found at depth 2N−1 with a correct first move, and is still scored as mate in N at depth 2N+1.
- **`v0.1.0`** passes the release gate (CONTRIBUTING section 7) with three exceptions. There is no SPRT against a previous release, because there is none. There is no gauntlet, because Phase 3 builds it. The binaries are built without PGO. The stress test runs as written: 500 Stone-against-Stone games at 10+0, 250 seeded book lines each played with both colours, with zero crashes, illegal moves or time losses. In addition, Stone plays both sides of 50 random KRK and 50 random KQK starts at 10+0.1, seeded, with the stronger side White in half of them and Black in the other half. Each start is a legal position with the stronger side to move and the halfmove clock at 0. At least 98% must end in checkmate within the 50-move rule, with fastchess adjudication off, and every failure is reviewed as a possible bug.
- **Set up:** a new Lichess account upgraded to BOT, and lichess-bot on the 5800X playing **blitz and rapid** only, at concurrency 1 (P7). The bot plays in set time slots, with Windows sleep and automatic restarts turned off while it plays.
  - **Challenges:** standard chess, casual or rated, base time 3 to 15 minutes with up to 10 seconds of increment, from humans and bots. At most one challenge a day is accepted from the same bot: Stone is deterministic, and so are many bots without a book, so a rematch replays the same game.
  - **Matchmaking** went on, rated, once the first casual sessions ran without errors. Stone challenges bots at 3+2, 5+3 or 10+5 only, never without increment: without increment and with 300 ms of `Move Overhead`, the time manager plays every move at the 1 ms floor once the clock falls below about 10 to 15 seconds. Phase 4 fixes that. Opponents are rated within 250 of Stone's own rating in that game's speed, so blitz and rapid each follow their own rating. The band widens to ±400 if fewer than about 40 suitable bots are online or fewer than about 40% of challenges are accepted.
  - **Off in Phase 2:** resigning, draw offers (all offers are declined), pondering, the lichess-bot opening book and the online tablebase, so every move is Stone's own.
  - **`Move Overhead` is 300 ms on Lichess** until the game logs show that a lower value is safe. The first session measured a charged lag of 149 ms at the median, 391 ms at the 99th percentile and 205 ms on average. At that mix, 200 ms let a 3+0 game that spends the hard limit every move flag after 85 moves, short of the 90 the time test requires, and 300 ms lasts 102. lichess-bot's own `move_overhead` is 0, so that the 300 ms is the only margin: lichess-bot would otherwise take its default of 1 to 2 seconds off the clock before Stone sees it.
- **Exit criteria:** passes fastchess runs with no crashes, illegal moves or time losses; plays casual games on Lichess without errors; the first release, **`v0.1.0`**, is tagged.

Playing on Lichess starts here, not at the end. Real games find time-control, latency and protocol bugs that local testing misses.

### Phase 3: Test infrastructure
- **Build, in this order:**
  1. Phase 2's `v0.1.0` release.
  2. The SPRT model in CONTRIBUTING: normalized Elo, pentanomial statistics, each opening played with both colours, bounds unchanged.
  3. A fastchess SPRT script for STC and LTC on the Phase 2 opening book, checked by a non-regression run of `main` against itself.
  4. Game review (P6): a PGN and SAN reader, a UCI engine client, and a `gamereview` tool that adds the reference engine's evaluations, flags mistakes and summarises each batch.
  5. The game-review process, written as a Claude Code skill.
  6. The reference-engine gauntlet script.
  7. The regression position suite (P6), at the start of Phase 4, once about 30 vetted positions exist.
- **Exit criteria:** an SPRT run and a gauntlet can each be started with one command. From here on, every change that claims to add strength goes through SPRT.
- **Result:** Phase 3 closed with the first gauntlet. `v0.1.0`'s engine is estimated at **1732 ± 23 CCRL Blitz** (95%, covering the games and the anchors' rating errors), from 1,000 games in December 2026 at 75+0.6 against Rustic Alpha 2, Rustic Alpha 3.0.0, Halogen 3.0 and Blunder 4.0.0, rated 1615 to 1991 on CCRL Blitz. It was measured on `main` at 0400a26, which has the same search, evaluation and bench count as `v0.1.0`. It is our own estimate, not a CCRL rating, and the ± leaves out systematic error, such as the time control's estimated speed factor. Later gauntlets are compared with it.

### Phase 4: Search core
- **Build:** TT, full move ordering, PVS, null-move pruning, SEE, LMR, RFP, LMP, SEE pruning, aspiration windows, better time management (P3, P5).
- **Order after `v0.2.0`:**
  1. SEE, first used to skip captures that lose material in quiescence, which searches every capture today. SEE is the base for capture ordering and SEE pruning.
  2. A refactor that leaves the bench count unchanged: each ply's search state kept in one frame. The static evaluation joins the frame with RFP, its first reader at every node, because computing it eagerly before then cost about 1.6% of speed for no reader but the null move.
  3. PVS, then LMR, because LMR's re-searches are PVS's zero-window ladder.
     - **LMR's rules and mate contract:** a move is reduced only if it is quiet and not a killer (castling counts as quiet), it is the fourth or later move searched at the node, counting the table's move and the captures, the depth is at least 3, the side to move is not in check, and the move does not give check. The nth move at depth d is reduced by ln(d) × ln(n) / 2.5 plies, rounded to the nearest ply, one ply less at PV nodes, and is still searched at least 1 ply deep. A reduced move that beats alpha is searched again at full depth before its score counts, and at a PV node then with the full window. These are the standard rules and constants, exempt from the LTC; any term of our own, such as history or mate scores, is a separate change. Reductions may delay a mate but never invent one: every mate in N of the mate suite is found by depth 2N+3 and kept once found, the principal variation stays legal, worth its score and as deep as the search, and with reductions off the search still scores exactly as plain alpha-beta. Breaking any of these blocks the merge.
  4. RFP, which adds the static evaluation to each ply's frame. The standard check extension is not in the search: built on RFP, it searched the evasions of a node in check at the node's own depth instead of one ply less, and its STC gave +3.96 ± 7.61 nElo over the cap's 8,000 games, short of passing. Its cost grew with depth: 36% more nodes to reach depth 8 on the bench positions. So a checking series beyond the horizon, such as a perpetual against an extra queen, is still seen late, because quiescence searches no quiet checks. One changed idea remains: keep the extension, but let LMR reduce late quiet moves that give check. Whether to test it is decided after time management, because the pruning in item 5 may change what the extension is worth.
     - **RFP's rules and mate contract:** a node is pruned, returning beta without searching a move and storing nothing, when its static evaluation less 100 × depth is still at least beta, at depths 1 to 6. The node is not a PV node (so never the root), the side to move is not in check, beta is not a mated score, the halfmove clock is below 90, and the side to move has a piece besides its king and pawns, the null move's own guard, because a move can be worth less than nothing in a pawn ending. It may run after a null move. The static evaluation joins each ply's frame with it, computed once per node after the table cutoff. The pawn-ending guard is our own rule, so RFP carries the LTC guard instead of the exemption. Forward pruning that fires at the winner's own node can hide a mate while the last mating node, at ply 2N − 2, has L plies or fewer left, where L is the pruning limit, so the mate contract becomes: every mate in N of the mate suite is found by depth 2N + L + 1 (2N + 7 with RFP) and kept once found, a false or shorter mate is never claimed, the principal variation stays complete, and with the pruning off the search still scores exactly as plain alpha-beta. Later forward pruning (LMP, SEE pruning) reuses L as the deepest of their limits. Breaking any of these blocks the merge.
  5. LMP, SEE pruning in the main search, aspiration windows, then time management. LMP comes first because it gives the move loop its way to skip a move, which SEE pruning reuses. Time management comes last because its tests need the bot stopped, and because the share of its time that Stone uses depends on the finished search.
     - **Futility pruning is not in the search.** Built on SEE pruning, with margins of 200, 300, 400 and 500 at depths 1 to 4, it had to cut the time to depth 10 on the 48 bench positions by at least 4% before it could have an STC, a figure fixed in advance. Nodes to depth 10 fell 7.4%, but time only 3.72% (95% interval −4.11% to −3.34% over 40 pairs of runs), so it has played no games. Those runs used four pairs of builds, each with fresh PGO profiles. Counting each pair of builds as one result widens the interval to −5.60% to −1.81%, so the true figure could be on either side of 4%. Our other builds and tests were stopped, but the Lichess bot was online, and its engine may have run between our checks. The rule saves little because RFP, LMP and SEE pruning already skip most of what it would: it adds skips worth 2% to 3% of all quiet moves. It may return once, with the first net in Phase 5: margins reasoned afresh for the net's score scale, fixed before any data, and the same 4% check. New margins on this evaluation, more pairs of runs or a rerun don't count as a changed idea.
     - **LMP's rules and mate contract:** at a node at depth 1 to 4, a quiet move is skipped once 3 + depth² quiet moves have been searched there: 4, 7, 12 and 19. It counts quiet moves, not all moves, because losing captures are searched before them. The node has a zero window, the side to move is not in check, and its best score is above −MateBound, so a side being mated searches every defence. Captures, promotions and quiet moves that give check are never skipped, and a skipped move is not penalised in the history. There is no halfmove-clock guard and no pawn-ending guard. These are the standard rule and constants, exempt from the LTC; any term of our own, such as larger counts at improving nodes, is a separate change. L stays 6, because LMP's deepest depth is 4, and every mate of the mate suite, mates in 1 to 3, is still found by depth 2N + L + 1 and kept once found. That is shown for the suite only: a skipped quiet move can hide a longer mate, and did in one pawn ending (`8/8/p1p5/1p5p/1P5p/8/PPP2K1p/4R1rk w - - 0 1`), where the null move and LMP together hide a mate in 10 that either one alone still finds. After this item, a null-move verification search is considered for nodes where the side that passes has exactly one piece besides its king and pawns. It is built only if an audit shows that null-move cuts are clearly worse there, and goes ahead only if it converts at least 5 more of about 60 won endings from Stone's own games. It is then tested as a fix: a non-regression STC and the LTC guard.
     - **SEE pruning's rules:** at a node at depth 1 to 4, a capture is skipped when its static exchange evaluation is below −100 × depth. The node has a zero window, the side to move is not in check, and its best score is above −MateBound, as for LMP. The choice is made before the move is, and a skipped capture leaves the move order, so it doesn't count in LMR's move number or in LMP's count of quiet moves. A capture that gives check, a discovered check included, is never skipped. Promotions and en passant captures need no rule of their own, because none falls below −100. SEE ignores pins, and that stays: a pinned defender was behind 14% of the captures skipped wrongly on the bench positions at depth 8. These are the standard rule and constants, exempt from the LTC; any term of our own, such as handling pins or skipping quiet moves to lost squares, is a separate change. L stays 6, because SEE pruning's deepest depth is 4, and LMP's mate contract holds for the mate suite unchanged.
  - Ordering captures that lose material after the quiet moves is its own change, after SEE.
  - Aspiration windows and time management work from a list of root moves: the root search takes its moves as an argument, and the root's TT store sits in its caller, not in the shared move loop. MultiPV (Phase 5) is then a loop over lines on top, not a rewrite of the root.
  - The estimate for the whole list, not measured, is about +130 to +300 against other engines, so the exit band's lower half is in reach with search alone. King safety, draw knowledge for king-and-pawn endings, progress in won endings and the wrong-bishop draw are evaluation, and wait for Phase 5.
- **Castling is encoded as king takes rook, before the TT** (a refactor: the bench count and standard perft stay the same). Chess960 needs it, because there the king can already stand on its target square. The TT, killers, history, LMR and SEE all have to tell castling apart from a capture, and a mistake there costs Elo quietly instead of failing a test, so the encoding changes before they exist. Castling layouts move from global tables into the position. A capture is a move to a square holding an enemy piece, or en passant. Standard UCI move text stays e1g1, through one move-text function used on every path, including the game-review tools and randommover.
- **Mate scores become inexact** once the TT, null move or LMR is added, so the Phase 2 rule of moving at once on a proven mate is re-tested then.
- **The TT is sized per searcher and cleared in constant time** (by generation), so Phase 5 can label positions with many small searchers: clearing a 16 MB table takes longer than a whole label.
- **A passed-pawn term** (the second exception in the Phase 2 Bench rule), right after the TT. Stone's piece-square tables reward every pawn advance alike, so v0.1.0 underrated its opponents' passed pawns and misjudged pawn races and pawn endings: the commonest cause of its lost and drawn endings on Lichess. Races also need the depth the TT brings; the term doesn't replace search.
- **Better time management**, last in the order above, starts with spending more, because Stone leaves much of its clock unused. In half of its games it ended with at least 70% of the base time left at 8+0.08, 51% at 40+0.4, and 37% to 46% in two gauntlet blocks at 75+0.6. The first figure is so high partly because the 100 ms `Move Overhead` is more than the 80 ms increment.
  1. **First, a test PR pins today's timed decisions** with a scripted clock: the best move, score, depth, nodes and how the search ended. Each later change then shows which decisions it moved.
  2. **Spend more with an increment.** Without `movestogo`, the soft limit's share of the clock is multiplied by 1.5, and the limit is still capped at the hard limit. The hard limit doesn't change, so a game that spends it on every move is no closer to losing on time. The factor is the largest of 1.25, 1.5 and 1.75 that leaves the slowest tenth of replayed games at least 10% of the base clock at 75+0.6, 40+0.4 and 3+2. A second, independent replay of the stored games confirms or corrects it before the first game, and it is then final. The change needs the gainer STC and the LTC guard.
  3. **A floor without increment, in the same PR.** Today the soft limit falls to 1 ms once the clock's share per move is below `Move Overhead`. The floor is (time left − 15 × `Move Overhead`) / (2 × moves left), where the time left is already less one `Move Overhead`. Neither limit falls below it. It acts only without an increment, where the change above never does, so each has its own test. The clock test must still last 90 moves at the hard limit, and 150 at 0.9 of the soft limit. If it doesn't last 90, the reserve becomes 20 × `Move Overhead`, once, and if that fails too the floor is dropped. Our SPRTs always have an increment, so the floor plays its own match, 2,000 games at 10+0 against the base: the lower end of the 95% interval must be above 0, with no time loss.
  4. **Play the better move of an unfinished depth,** in its own PR, with one attempt. When `stop`, the hard limit or a node limit ends a depth, Stone plays the last root move that raised alpha in it, if there is one, and otherwise the last completed depth's move, as now. That is safe because the old best move is searched first. Unfinished depths take 9% of Stone's thinking time at 8+0.08 and 14% at 40+0.4. Before any game, 1,000 positions are each cut at a random node count, and where the old and new moves differ, a reference engine must score the new ones better: the whole 95% interval of the mean gain above 0, over at least 40 such positions.
  - **There is no iteration predictor in this phase,** because it would hardly ever act. It would skip a depth predicted to pass the hard limit, but a depth starts only before half the soft limit, and the hard limit is usually three times the soft one. So the next depth would have to cost more than five times everything searched so far. On the bench positions a depth's nodes grow about 2.2 times from depth 8 to 9, and about 1.8 times a ply from there to depth 12. Phase 5 looks at it again.
- **Exit criteria:** every feature passed its SPRT under CONTRIBUTING section 4; the gauntlet estimate is about 2300–2500 CCRL, about 570–770 above `v0.1.0`. **`v0.3.0`** is released at the end of the phase.
- **Progress:** `v0.2.0`, released in December 2026 with the TT, PGO builds, the passed-pawn term, killer and history move ordering and null-move pruning, is estimated at **2146 ± 23 CCRL Blitz** (95%, covering the games and the anchors' rating errors) by its release gauntlet: 1,250 games at 75+0.6 against Rustic Alpha 2, Rustic Alpha 3.0.0, Halogen 3.0, Blunder 6.1.0 and Halogen 5, rated 1720 to 2281 on CCRL Blitz. On the three anchors and openings it shares with the earlier gauntlets (Rustic Alpha 2, Rustic Alpha 3.0.0 and Halogen 3.0), it is 134 ± 40 above the killers-and-history build at 8801b22 and 408 ± 39 above `v0.1.0`'s engine (games only).
  - **After LMP**, and before SEE pruning, the search at 891a5ee is estimated at **2434 ± 22 CCRL Blitz**, inside the exit band, in December 2026: 1,250 games without a fault, at 75+0.6, against Halogen 3.0, Blunder 6.1.0, Halogen 5, Halogen 6 and Zahak 4.0, rated 1991 to 2551. The five anchors disagreed more than these errors explain (about a 3% chance); allowing for that would widen the interval to about ± 36. On the three anchors and 125 openings it shares with the `v0.2.0` gauntlet (Halogen 3.0, Blunder 6.1.0 and Halogen 5), it is 251 ± 34 above `v0.2.0` (games only). It is a development build, so it has no row in the release table, and the phase still ends with its own exit gauntlet.
  - Both figures are our own estimates, not CCRL ratings, and their ± leaves out systematic error, such as the time control's estimated speed factor.
  - **The next anchors** follow from CONTRIBUTING's window of 350 around the estimate: Halogen 3.0 drops out, Blunder 6.1.0, Halogen 5, Halogen 6 and Zahak 4.0 stay, and Leorik 2.1 (2568) and Zahak 5.0 (2726) join, each once it has passed a protocol check and a 28-game trial without a fault.

### Phase 5: Evaluation, first NNUE, dedicated bot host
- **Build:**
  - **A staged move picker,** the phase's first search change: quiet moves are generated and scored only once the table's move and the captures have failed to cut. It can't keep the bench count, because the searches below the captures change the history table before the quiet moves are scored, so it is tested by its own SPRT.
  - A tuned HCE using Texel tuning, time-boxed to about two weeks: Texel tuning of the existing terms, the draw scale factors below, and only cheap terms whose absence biases labels in ways a 5,000-node search cannot fix, each passing SPRT. The HCE gets no work beyond this before the first net. Each later net relabels the data, so as long as the WDL comes from real game results, the first teacher's strength sets only the first net's start: Stormphrax trained its nets from random weights and Akimbo from material values.
  - **Draw scaling near the 50-move rule** (the first exception in the Phase 2 Bench rule), before any training data is labelled. In the v0.1.0 stress test Stone drew a won rook-and-three-pawns ending against a rook by the fifty-move rule without pushing a pawn, and it scored a KBB vs KN ending about +390 for 54 moves although the tablebase shows no win within the fifty-move rule. Scaling makes such scores honest and pushes the search toward the pawn moves and captures that make progress. The TT key leaves out the halfmove clock, the same compromise other engines accept.
    - It was planned for Phase 4, right after the TT, and moved here in December 2026. Built on the passed-pawn term, it failed its conversion gate: from that same rook-and-three-pawns ending it won 4 of 10 self-play games, against 9 of 10 without the scale. The two pawn sacrifices checked against the tablebase, which reset the clock, were the fastest wins, and the build without the scale plays the same ones. The wins were lost later, where the next pawn move or capture was 15 to 20 plies away and only one or two moves kept the win: a matter of search depth. Its expected gain is estimated at 0 to +5 Elo, against far more from the Phase 4 search features, so they come first.
    - It is tested again here, on the Phase 4 search, with a conversion gate fixed before any games are played. Self-play changed both sides at once, and the scale also changes how the side behind defends, so in each conversion position each build plays the winning side against the same defender: the build without the scale. At least 20 games are played per build and position, and the gate passes if the build with the scale wins no fewer than the build without it, minus 3 in 20, with test H and the KPK draw control as before.
  - Before the first training data is labelled, the tuned HCE gains scale factors for known draws, starting with this one: one side has only its king, pawns on a single rook file and perhaps bishops, none of which controls the queening square; the other side has no pieces, and its king controls that square or reaches it in time. Each case is specified by test positions and must pass a non-regression SPRT, because such endings are too rare for a gainer SPRT to show. The labels come from Stone, so a net trained on them would learn the HCE's +555 on such a dead draw. The scale rules stay available to act on the net's output if tests show it still misjudges these endings.
    - **The rook pawn without a bishop is covered too.** Otherwise the search gives the bishop away to avoid the zero, and scores the drawn pawn ending about +3.
    - **The defender may have pawns,** but none on the next file ahead of the rook pawn, which could capture it and become a knight pawn. The rule removes only the rook-pawn side's advantage, and test positions settle the remaining cases, won ones included. In a December 2026 game Stone scored such a draw at about +6 for over 100 moves. The defender still had a pawn when it arose, so a rule for a bare king would have missed it until that pawn was gone.
    - **The SPRT is needed even if the bench count doesn't change,** and then CI doesn't ask for it, so review does. In a trial, before the exception for pawns on the next file was added, the count stayed the same at bench depth 5.
    - **These corrections land as one change:** a probe without them still chose the drawn line, and gave the bishop away to escape the zero.
    - **Two positions from Stone's own games test conversion;** the wins are the reference engine's verdict. In `8/5Kp1/1P2p3/p2bPkP1/5P2/1P6/8/8 b - - 0 42`, g6 wins, while Kxf4, as played, heads for the wrong-bishop draw: the rule should make Stone choose g6. In `5R2/8/5b2/5kp1/3p3p/5P2/5K2/8 b - - 1 72`, d3 wins. That is a general conversion test, and this rule isn't expected to solve it.
  - The training-data pipeline, after the Phase 4 search and the Texel-tuned HCE: positions from the Lichess open database and from Stone's self-play, about half each for the first net, all scored by Stone at a soft node limit, starting at 5,000 nodes (P4). An SPRT between nets trained on the same positions labelled at 5,000 and at 20,000 nodes sets the limit. Confirm the CC0 terms on the official Lichess database site before the first download.
  - Data-generation rules, so labels and results describe the board the net sees:
    - Self-play games end only by checkmate, the draw rules or insufficient material, never by score, so the HCE's false wins never become WDL labels. Tablebase adjudication is added when Stone gets Syzygy (P7). A game that reaches a ply cap, set from the first run's length distribution and set high so that dropped games are rare and logged, has no result and is dropped whole.
    - Labels are computed with the 50-move scaling off, a setting of the data-generation searcher and never a UCI option, because the net cannot see the halfmove clock. From the first net on, the scaling acts on the net's output in play. The 50-move draw rate of self-play games is logged per generation; if it is clearly above the rate in Stone's own test games, moves are chosen with the scaling on and labels come from a separate search with it off.
    - Positions with a halfmove clock of 70 or more, positions repeated earlier in their game, and positions where the search found a mate are left out: the search and the game result there reflect the clock or the game's history, not the board. Lichess positions are labelled from the bare position.
    - Each generation's data is kept in separate files by source (HCE self-play, Lichess, net self-play), so whether to keep older generations' games can be settled by SPRT.
  - **Chess960 support**, after the Phase 4 exit and before the data-generation tool: Shredder-FEN and X-FEN parsing, the `UCI_Chess960` option with king-takes-rook move text only in that mode, the Chess960 perft suite and property tests from DFRC starts. Standard chess is unchanged, and so is the bench count.
  - **The bot accepts Chess960 games on Lichess** once this support is released, through lichess-bot's variant setting, on the mini PC. Its first Chess960 games are checked in the lichess-bot log for illegal moves and time losses, and its Chess960 rating is tracked apart from the standard ratings. Standard play stays the priority.
  - **MultiPV, for analysis with Stone** in a GUI or on our website, beside the Chess960 support. It adds no Elo, so it waits for the Phase 4 search, which reworks the root.
    - The `MultiPV` UCI option, 1 to 256, default 1. Each depth searches line k over the root moves that lines 1 to k−1 did not take, and reports min(N, legal moves) lines, sorted by score, each with its own exact score, mate distance and full principal variation. `bestmove` is line 1's first move; an interrupted depth is discarded, as today.
    - Rated play (SPRTs, gauntlets and the bot) never sets it, and the gauntlet script refuses an engine list that does.
    - At MultiPV 1 the engine plays exactly as before. Phase 4's test of timed decisions shows it: bestmove, score, depth, nodes and how the search ended, at fixed depth, at fixed nodes and under scripted `wtime`/`winc` and `movetime`, over a sample of the bench and regression-suite positions plus a single legal move and a proven mate. Another test stops a search at exactly half the soft limit. The MultiPV PR keeps that test, the bench count and zero allocation unchanged, and carries an `NPS:` neutral result with a placement control and `--concurrent 7` (the searcher grows by about 70 KB) and a 500-game stress run, with the bot stopped. If the pinned test has to change, the change alters play and needs the SPRTs of a changed bench count.
  - **Variant starts in self-play.** The start picker is a pure function of the run's seed and the game's index, so every game can be replayed. Starting weights: 70% standard, 20% DFRC, 10% Chess324, each followed by a few random legal plies (8 from the standard start, 6 for Chess324, 4 for DFRC, 2 from a Lichess position), then a start is rejected if a 5,000-node search scores it beyond ±300. Rejection rates are logged per class. Variant positions are kept only from ply 16 on, because the net cannot see castling rights, and the share of kept positions that still hold a castling right is logged.
  - **The first net trains on standard and Lichess positions only**, so its experiments stay clean. The variant files from the same run are kept separately. Their share (0%, 10% or 25% of positions, with the same total) is then settled by STC and LTC gainer SPRTs played on the standard book. Training-data files written by Stone are checked by decoding them with bullet's own reader and replaying every ply through Stone, for every castling layout.
  - An experiment that checks the first teacher's effect for Stone: the same positions are labelled by the Phase 4 HCE and by the tuned HCE, two first nets are trained and compared by SPRT, and the comparison is repeated after one relabelling generation.
  - The first `(768→N)×2→1` net, trained with bullet on the 3070 and embedded with `go:embed`.
  - **Time that follows the search, after the first net,** because it reads Stone's scores and the net changes how they move. It is one change, with one STC and one LTC guard. The soft limit shrinks while the best move stays the same from depth to depth, and grows when it changes or when the score drops. Both factors are divided by their means over a log of the search's depths, so they move time between moves without adding any, and the hard limit doesn't change.
    - **An iteration predictor returns only if that log shows that it pays:** it must free at least 5% of the thinking time, and at most a third of the depths it skips may be ones that would have changed the move.
- **Set up:** buy the mini PC, then move lichess-bot and the bot to it (P9). The 5800X now runs testing and data generation full time.
- **Releases:** the first release with the Texel-tuned HCE and its draw scale factors is **`v1.0.0`**, the complete classical engine. The first release whose evaluation is an NNUE that beats the last HCE release is **`v2.0.0`**. Go ignores a `v2` tag unless the module path ends in `/v2`, so the module path changes in its own PR before `v2.0.0`'s first candidate.
- **Exit criteria:** the NNUE beats the tuned HCE by SPRT; the bot plays rated games on the mini PC with no time losses; the gauntlet estimate is about 2600–2850 CCRL.

### Phase 6: Strength scaling
- **Build:** bigger nets, king and output buckets, more and better data (adding self-play), AVX2 inference (P8), singular extensions, correction histories, SPSA tuning through OpenBench, Lazy SMP.
- **Set up:** OpenBench; add testing capacity when testing limits progress (P9); the SPRT book calibration when its trigger fires (P6).
- **Exit criteria:** gauntlet estimate **about 3200 CCRL Blitz**, passing ≥ 3000 on the way.

### Phase 7: Production on Lichess
- **Build and set up:** Syzygy tablebases, pondering, an opening book, move overhead tuned per time control, and monitoring (P7).
- **Exit criteria:** the bot plays rated blitz and rapid until its rating deviation qualifies for the leaderboard, with no time losses.

### Phase 8: Top 100 on CCRL
- **Build:**
  - Larger nets: a first layer of 1024 or more, king input buckets with mirroring, output buckets and a multi-layer head, with an AVX2 inference kernel in archsimd or Go assembly behind a build tag (P8).
  - Billions of our own positions over many generations, older data rescored by newer nets (P4).
  - The modern search additions: continuation, capture and correction histories, multiple extensions and multicut, history pruning, node-based time management, and broad SPSA tuning.
  - Syzygy probing, written in Go, before Stone is offered to CCRL.
- **Set up:** testing capacity of several times one 5800X, through OpenBench workers or rented servers (P9). Gains near 3500 are a few Elo per change, so SPRT bounds narrow and each test needs many more games. fastchess's ± leaves out the speed difference between two builds from separately recorded PGO profiles, worth about 0.5 to 1 Elo, so narrower bounds must allow for it. Anchors between 3000 and 3550, each approved by the owner.
- **Exit criteria:** gauntlet estimates **≥ 3550 CCRL Blitz and ≥ 3480 CCRL 40/15** on one CPU, on the December 2026 scale, released as **`v3.0.0`**; the release is offered to the CCRL testers.

---

## 4. Main risks

| Risk | Mitigation |
|---|---|
| NNUE inference in Go is slower than in C++/Rust | Keep nets small at first; profile early; use archsimd or assembly behind build tags; PGO |
| Changes merged without testing make the engine weaker | Strict SPRT rule (P6); `bench` node count on every commit |
| Time losses and disconnects on Lichess | Move overhead tuned per time control, stress tests at blitz with no increment, game-log monitoring, a dedicated bot host from Phase 5 |
| Home internet or power is unreliable for the bot | Watch for disconnects in the game logs; fall back to an EU VPS with dedicated cores (P9) |
| One PC shared by the bot, testing and data generation (Phases 0–4) | Schedule the jobs; the bot plays in set time slots |
| Lichess bot ratings bunch together at the top and don't track CCRL strength | Use the CCRL gauntlet as the measure; use the Lichess rating only to catch problems |
| The goal is about 190 above the strongest Go engine on one CPU on today's lists, and gains near 3500 come a few Elo at a time | Pin the goal to fixed numbers on a dated scale; keep the 3000 and 3360 milestones as checkpoints; add testing capacity before Phase 8 |
| Not enough compute for data generation and testing | Bootstrap with public data; generate at fixed nodes; spend the planned $50–100 a month on data-generation bursts first and on bare-metal testing capacity from Phase 6 (P9) |
| Poor-quality training data | Filter positions; SPRT every dataset; log each net's data sources |
| Experimental Go SIMD API changes | Keep it behind build tags, with a scalar fallback that is always tested; Go upgrades go through the same tests as engine changes |

---

## 5. Key resources

- [Chess Programming Wiki](https://www.chessprogramming.org/): reference for every technique above
- [lichess-bot](https://github.com/lichess-bot-devs/lichess-bot) and the [Lichess API](https://lichess.org/api)
- [Lichess open database](https://database.lichess.org/): games for training data
- [bullet](https://github.com/jw1912/bullet): NNUE trainer
- [fastchess](https://github.com/Disservin/fastchess) and [OpenBench](https://github.com/AndyGrant/OpenBench): testing
- [Zahak](https://github.com/amanjpro/zahak): an archived Go engine at 3333 CCRL Blitz on 1 CPU (December 2026), useful for ideas
- [Go SIMD experiment](https://go.dev/blog/simd-experiment): `simd/archsimd`
- Stockfish Discord `#engines-dev`: where most current engine-development discussion happens
