# Performance

This file records Stone's speed over time, as numbers anyone can reproduce. Each measurement is added as a new section at the end, and earlier sections are never edited.

## What is measured

Phase 1 measures perft speed: how many positions per second the engine can generate and play.
- **The four cases** are the roadmap's Phase 1 baseline: Kiwipete at depth 5 and the start position at depth 6, each with bulk counting and with every leaf made.
- **The headline number is Kiwipete depth 5 with every leaf made.** Every node pays for move generation, make and the hash update, and Kiwipete has captures, checks, pins, en passant and castling.
- **Start position with bulk counting is a sanity check, not a headline.** It has none of those, so it flatters the generator.
- **Each case is reported on its own.** NPS is per position and per mode, and is never averaged or combined across cases.

Perft uses the same `GenerateLegal` and `Make` that search uses. The only perft-only step is bulk counting, which counts the generated list at depth 1 instead of making each move. There are no other shortcuts, such as counting moves by popcount without building the list.

The perft baseline is not a forecast of search speed. From Phase 2, the number that counts is bench NPS.

## How to reproduce

Run `make perft-baseline`. On a machine without `make`, run the same steps by hand:

```sh
GOEXPERIMENT=simd GOAMD64=v3 go build -trimpath -o stone ./cmd/stone
sh scripts/perft-baseline.sh ./stone
```

The script does the following:
- It refuses a binary built from a modified tree. It reads the commit, Go version, `GOAMD64`, `-trimpath` and PGO setting from the binary itself (`go version -m`), so the record can't disagree with what was measured.
- It pins itself, and every run it starts, to one logical CPU other than CPU 0: CPU 2 by default, or `PERFT_CORE` if set. It uses `taskset` on Linux and `ProcessorAffinity` on Windows. Where it can't pin, it records "not pinned".
- It runs one untimed warm-up round, then 5 timed rounds. Each round runs the four cases in turn, so drift in clock speed and temperature spreads across all of them instead of landing on whichever case runs last. Every run is a new process, started after a 3-second pause.
- A bulk-counting run is 2 consecutive perfts in one process; an every-leaf run is 1. A single bulk perft takes under a second on the reference machine, and runs that short spread by 2 to 4% while runs of several seconds stay under 1%. The run's NPS is its total nodes over its total time. The record shows the perfts per run.
- It checks every perft's node count against the known value, so a broken build can't record a speed.
- It reports all 5 times, the median NPS and the spread, which is (max − min) / median. If any case spreads by more than 2%, it prints no record. Find the source of the noise, such as other programs, power settings or thermal limits, rather than adding runs.
- It prints the machine details: the CPU, OS build and power plan.

Run the script from a plain terminal, with IDEs, coding agents and game launchers closed. Started from a coding agent's tool call inside VS Code, the same build failed the 2% check three times, each time because of one slow bulk run near the end. Started from Git Bash with the agent idle, every case stayed within 0.9%.

To compare two builds, interleave their runs on the same pinned CPU (A, B, A, B, ...) rather than measuring one build and then the other. Drift in clock speed and temperature then affects both equally. For bench NPS, `scripts/nps-ab.sh` does this and prints the `NPS:` trailer ([CONTRIBUTING.md](../CONTRIBUTING.md), section 4).

## Results

### 2026-12-07, 8fdaec7

The Phase 1 baseline.

- Build: commit 8fdaec7718ed80869726f30ac04688eed86ebd21, go1.27.4, GOAMD64=v3, -trimpath=true, PGO off
- Machine: AMD Ryzen 7 5800X 8-Core Processor, Microsoft Windows [Version 10.0.26300.9974], power plan High performance, pinned to logical CPU 2 (ProcessorAffinity)
- Method: one warm-up round, then 5 rounds running the cases in turn, each run in a new process after a 3 s pause

| Case | Nodes per perft | Perfts per run | Times per run (ms) | Median Mnps | Spread |
|---|---|---|---|---|---|
| Kiwipete d5, every leaf made | 193690690 | 1 | 5950 5951 5954 5943 5944 | 32.6 | 0.2% |
| Kiwipete d5, bulk counting | 193690690 | 2 | 1781 1780 1779 1768 1779 | 217.8 | 0.7% |
| Start position d6, every leaf made | 119060324 | 1 | 3605 3610 3603 3611 3603 | 33.0 | 0.2% |
| Start position d6, bulk counting | 119060324 | 2 | 1599 1599 1613 1599 1612 | 148.9 | 0.9% |
