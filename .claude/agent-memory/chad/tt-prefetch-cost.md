---
name: tt-prefetch-cost
description: Measured asm PREFETCHT0 stub vs no prefetch vs early demand load on a dependent 64 MB chain, and real TT probe latency (65 ns at 16 MB, 75 at 256 MB) (2026-12-10)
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
