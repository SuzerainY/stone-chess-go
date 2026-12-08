# Changelog

All notable changes to Stone are recorded here. The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow [CONTRIBUTING.md](CONTRIBUTING.md), section 6.

## [0.1.0] - 2026-12-07

### Strength
- Not measured: there is no earlier release to SPRT against and no gauntlet yet (the roadmap's Phase 2 exceptions). The Phase 3 gauntlet gives the first CCRL Blitz estimate.
- Stress test: 500 games of Stone against Stone at 10+0, 250 book lines with each colour, with 0 crashes, 0 illegal moves and 0 time losses.
- Conversion: 100 of 100 KRK and KQK starts at 10+0.1 ended in checkmate within the 50-move rule (the bar is 98%).
- Evaluation: hand-written; there is no network yet.

### Added
- A UCI engine: `uci`, `isready`, `ucinewgame`, `position` (from `startpos` or a FEN, plus moves), `go`, `stop` and `quit`. `go` takes `wtime`, `btime`, `winc`, `binc`, `movestogo`, `movetime`, `depth`, `nodes` and `infinite`.
- A `Move Overhead` option, 0 to 5000 ms, with a default of 100, taken off every move's time to cover lag.
- A search: iterative-deepening alpha-beta with a quiescence search, ordering moves by the principal variation, then captures (most valuable victim, then least valuable attacker), then queen promotions, with underpromotions tried last. It reports mates as `score mate <n>`.
- A hand-written evaluation: material and piece-square tables tapered from middlegame to endgame, the bishop pair, a tempo bonus, a mop-up term that drives a bare king to the edge, and a drawish scale for pawnless endings with a small material lead.
- Draws by rule: threefold repetition, the 50-move rule and insufficient material.
- Time management for games with and without increment, with a soft and a hard limit per move. Stone moves at once on a forced move or a proven mate.
- `bench`: a fixed search of 48 positions whose node count, 13333455, fingerprints the engine.
- `go perft <depth>`: move-generation counts in the standard divide format.
- Binaries for linux/amd64 and windows/amd64, built for x86-64-v3 (AVX2) processors.
