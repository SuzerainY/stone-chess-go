---
name: speed-elo-judgments
description: 2026-12-10 speed-vs-Elo per phase (sourced SF time-odds data), where speed matters (NNUE inference), perf measurement rules, purist-optimisation traps
metadata:
  type: project
---

Angela asked 2026-12-10 (owner wants "purist" Go performance work, eventually asm). My answer, all estimates:

**Sources I verified:** Stockfish wiki "Useful data": Elo_stc = 2.10 x %speedup, Elo_ltc = 1.43 x % (fishtest
nElo; nElo ~ 1.9x Elo there); 20% time odds = +29 Elo / +56 nElo for SF17.1 at STC; SF14 at 10+0.1 gains ~60
Elo per doubling, at 60+0.6 ~40 (UHO); removing NNUE incremental update: -46% NPS = -67.5 nElo LTC.
Talkchess: Levy/Newborn 1991 "50-70 per doubling"; Hair 77-85; Osterlund 144-182 first doublings, fast TC.

**Per-doubling estimates (Elo, balanced book):** now HCE ~2000: STC 70-110, LTC 60-90 (I REVISED my earlier
"+60" upward; unmeasured). Phase 5: 60-85 / 50-70. Phase 6: 55-75 / 40-60, 40/15 35-50. Phase 8: 50-65 /
35-50, 40/15 25-40. 1% NPS ~ doubling x 0.0144.

**Rulings:** bench-identical perf < ~10%: NPS (bench wall time, interleaved, plus concurrency-7 + 128/256 MB hash
check) is enough. >= 10% claimed, or touches TT/net memory layout, GC, time checks: also an STC gainer SPRT.
Bench-changing "speed" work (TT packing/replacement, approximations): normal SPRT, TT also LTC + small-hash test.
Per phase: time-odds calibration (1x vs 2x, 1x vs 1.2x) = conversion factor; doubles as UHO probe.
Net size chosen by Elo at time, fixed-node test only as a diagnostic.

**Priorities:** Phase 4 speed work low (PGO, BCE, zero alloc only; HCE is thrown away; TM waste 11.7% is a
cheaper "speed-up"). Phase 5: incremental lazy accumulator mandatory, SIMD-friendly layout. Phase 6: AVX2
inference = biggest engineering Elo item (+60-120 est, enables wider nets), finny tables, TT prefetch. Phase 8:
perf is relatively MORE attractive (costs no SPRT games, the binding constraint); asm only where archsimd falls
> ~15% short and only after net arch freezes. Traps: asm on < 5% profile share, kernels rewritten per arch
experiment, AVX-512 code untestable on 5800X, L3 thrash of big nets under concurrency, SMP (0 for 1-CPU goal).

**How to apply:** when a perf PR or net-size decision comes, use these rules; replace estimates with the
time-odds calibration once run, and record where I was wrong. Related: [[perft-speed-judgment]],
[[uho-book-trigger]], [[goal-top100-versioning]], [[variants-and-budget]].

**Chad's measurements + my concessions (same day):** PGO +10.4% bench-identical (helpers over inline budget due to
lint limits); 1024-wide add+sub scalar 790 ns / archsimd 49 / asm 27; SCReLU 2x1024 scalar 2770 / archsimd 130.
I CONCEDED: (1) "scalar fine for 768->256" was C++ thinking; Go has no auto-vectoriser, first net uses archsimd
with scalar as bit-identical reference. (2) asm rule on whole bench (share >= 5%, projected >= 3%, arch frozen),
not kernel gap. (3) Phase 4 layouts (TT entry, Undo, picker) designed for speed now; PGO largest free item.
(4) concurrency check only for memory-footprint changes, incl. new lookup tables and big code-size growth.
PGO profile: bench-derived OK (deterministic), validate once vs a game-derived profile on game NPS.

**PGO STC SPRT (2026-12-11, 25fdd84 vs 0400a26, base exe byte-identical to the gauntlet Stone):** +41.03 +-21.34
nElo (24.3 Elo) at 1018 games, [0,10]. Stop arithmetic predicts ~40 printed at that SE: an early-stop artefact, not
evidence of a big gain. My prediction for 11% NPS (conc. 7): ~18-28 nElo (z ~1.6 vs observed). nElo/Elo here 1.69.
Counted +41 (mechanical: reported value; the bias fires the +100 trigger early, the safe direction). Raised with
chad: the committed profile is refreshed only at release gates, so in SPRTs new code paths run unprofiled while old
hot paths are PGO-optimised: a bias against the new side, maybe 1-3% NPS (= 2-5 nElo, half a [0,10] window), worst
for features that replace hot code (picker, TT). Check it on the first Phase 4 bench-changing PR (nps-ab: committed
vs own fresh profile); record what chad measured.
Same day I ACCEPTED chad's better fix over my measure-then-decide: sprt.sh records a fresh bench profile per side
every run (~1 min each), matches what ships. Profile-sampling noise is a per-RUN offset (one draw per side), not
per-game noise: ~1.7 nElo per 1% NPS here, so SD <= ~0.5% NPS is fine; measure it before small-effect SPRTs
(draw scaling, passer), not before the TT (+100-200 est). TT SPRT may run on the committed profile; if it fails,
rerun with the tool before concluding. Agreed chad's general non-match CPU check: REVIEW above 0.5 core, settle wait.
