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
GOAMD64=v3 go build -trimpath -o stone ./cmd/stone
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

To compare two builds, interleave their runs on the same pinned CPU (A, B, A, B, ...) rather than measuring one build and then the other. Drift in clock speed and temperature then affects both equally.

## Results

The first baseline will be recorded from the `main` commit that adds this file.
