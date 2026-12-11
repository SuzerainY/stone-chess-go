---
name: code-placement-noise
description: Moving unchanged hot code shifts stone bench NPS by about 1-2%; measured control on 2026-12-09 (castling refactor), and how to tell placement from real cost
metadata:
  type: project
---

Castling king-takes-rook refactor (branch refactor/castling-king-takes-rook, 1df36b2, 2026-12-09, Ryzen 7 5800X, GOAMD64=v3 -trimpath, prebuilt binaries run interleaved):
- Microbenchmarks: GenerateLegal 104.0 → 100.2 ns/position (precomputed empty and king-path masks replace a Between lookup per call); BenchmarkPerft 133 → 139 Mnps; BenchmarkMakeUnmake 18.6 → 19.0 ns/move.
- `stone bench` median, 3 sets of 9–11 runs: -1.3% to -2.5%. The bench *test* binary's CPU profile, on the same code, was 1.6% *faster*. `search.(*Searcher).moves` was byte-for-byte the same size but 0x640 further on, and the unchanged inlined `moveOrder.next` took 14% more samples.
- **Control:** base with only two cold FEN error messages lengthened (code shifted, no hot change) measured -1.1% against base in the same interleaved set.
- During the evening the whole machine's bench fell from about 6.9M to 5.5M nps with only Firefox and VS Code visible (each process used under 1% CPU). Compare only within one interleaved set.

**Why:** a ±1–2% stone-bench NPS change can be code placement, not work done. Go aligns functions to 32 bytes but not loops.
**How to apply:** for a change that must be NPS-neutral, report microbenchmarks of the changed functions, plus interleaved stone-bench medians, plus a placement control (base with a cold-code change) when the difference is under about 2%. PGO for releases (P8) may reduce this noise; untested. Related: [[make-unmake-cost]], [[movegen-cost]].

nps-ab.sh first real runs (2026-12-10, PGO vs main, Defender scanning at about 1 core for over an hour): spreads 2.8%/7.2% on logical CPU 2, then 6.5%/5.0% on CPU 12, so the 2% rule refused both. Medians were +10.6% and +14.3%. Pinned runs were slower than unpinned ones (5.3–5.7M vs 6.2M), probably because Defender shared the pinned core. Wait for MsMpEng to go idle before an evidence run.

nps-ab.sh on 2026-12-10 (night and day chains): each run took about 40 s, not minutes. Every first run of a chain was refused as noisy and every retry after a 2 h gauntlet block passed (spreads 0.6%/0.7% single, 1.2%/1.6% at --concurrent 7). In the refused runs the base, not the new build, carried the spread: base runs in rounds where it ran first were about 1.5% slower (7.34–7.42M vs 7.50–7.53M). A warm-up of one round is not enough on a machine that was just busy; schedule evidence runs after something long, or after a quiet wait.
