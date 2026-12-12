---
name: tt-prefetch-cost
description: Measured asm PREFETCHT0 stub vs no prefetch, real TT probe latency (65 ns at 16 MB, 75 at 256 MB), and the pre-fault result: page faults were ~80% of the TT's 7-process NPS gap (2026-12-11)
metadata:
  type: project
---

Scratch, 2026-12-10, 5800X, Windows (no large pages), 64 MB table of 16 B entries, each probe's key depends on the last probe, `work(n)` = n dependent multiply-adds (~0.9 ns each), medians of 5, shared machine (noisy, ±20%):
- work 0: 23 ns no prefetch vs 28 ns with (the stub only costs).
- work 15: 52 → 32 ns with asm prefetch; early demand load (`v := t[k]` before the work) 26 ns.
- work 40: 82 → 45 ns with prefetch; early load ~55 ns (the ROB fills and stalls).
- The stub costs ~1.1 ns per call (ABI0 wrapper). Independent probes need no prefetch at all: the out-of-order core overlaps them (3 ns/probe).

Zahak shipped exactly this: `engine/prefetcher_amd64.s`, PREFETCHNTA, from dgryski/go-prefetch.

**How to apply:** prefetch pays only with ≥ ~15 ns of work between knowing the key and probing; issue it in Make right after the key update, or compute the child key before ordering. Measure in the real search. Related: [[go-compiler-hot-code]].

Real table, 2026-12-10 (feat/transposition-table, `BenchmarkProbe`: each probe's key XORs the last result, so latency is exposed; machine 99% loaded by 16 Stockfish processes, so treat as rough): about 65 ns per probe at 16 MB and 75 ns at 256 MB, GOAMD64=v3. 16 MB is near DRAM latency, not L3, probably because 4 KB pages need 4096 TLB entries (Zen 3 L2 TLB: 2048) and Windows gives no large pages. So the default 16 MB table does not hide the miss either; the prefetch matters at every size. Probe inlines (cost 61); one bounds check stays on the Mul64 index.

Bench profile share, 2026-12-11 (TT branch merged with main, 20× BenchmarkRun, pgo off): `(*table).probe` 2.07% cum, all in the inlined `find` (mostly the miss), `store` 0.21%, cutoff rules no samples. qsearch is 70% of samples and does not probe, so a prefetch can win at most ~2% of bench NPS today; in games with deeper searches and qsearch TT probes it may matter more. Measure before building it.

Footprint, 2026-12-11 night chain (7aaa66f): 1 pinned at 16 MB → 7 concurrent at 256 MB cost the TT −26.8% NPS vs main −17.8%; 14-sample ranges do not overlap (gap ≥ 6.4 points). The extra is ~96 ms per bench run. Unverified hypothesis: first-touch page faults, not bandwidth (< 1 GB/s per process even if every node touched two lines). `newTable` is a bare `make`, the runtime does not zero fresh OS memory, and bench.Run allocates before its timer, so the 65,536 demand-zero faults of 256 MB land inside the timed search (~1.5 µs each fits 96 ms). A prefetch cannot remove faults (x86 drops a prefetch to a not-present page). Test: pre-fault in newTable and rerun `nps-ab.sh --concurrent 7`.

**Pre-fault result (2026-12-11, perf/tt-prefault dfce149, one zero entry per 4 KB in newTable):** hypothesis held. nps-ab at 7 concurrent, 256 MB: main 5.87/5.92/6.01M vs branch 6.56/6.46/6.52M (+8.5 to +11.8%); 1 process 16 MB neutral (8.06–8.10 both). 1→7 drop: TT main 26.6%, pre-faulted 19.3%, pre-TT e22f987 17.6% same session, so faults were ~80% of the gap. All six runs refused on spread (2–9.5%, owner at desk, Balanced plan), so no trailer yet. Fault-in cost: scratch probe 16 ms/256 MB, 68 ms/GB page stride vs 115 ms/GB with clear(); via setoption+isready 150 ms at 1 GB, 384 ms at 4 GB, 806 ms at 8 GB (~0.1 s/GB). Pagefile is auto-managed here, so a 32 GB Hash could commit and then page: never test it on the owner's desktop.
