---
name: code-costs
description: Measured costs of move generation, make/unmake, evaluation and quiescence, and ideas already tried and rejected
metadata:
  type: project
---

On the 5800X with `GOAMD64=v3`, December 2026; measure again before relying on one.

| What | Cost |
|---|---|
| Make and unmake | 17-19 ns a move |
| `GenerateLegal` | 100-116 ns a position |
| Magic lookup | 2.3-2.4 ns |
| `Between` from its table | 0.5 ns (2.5 computed from attacks) |
| `IsDraw` | 6 ns, 29 for the longest scan |

**Rejected, with the reason**
- **Copy-make:** 12% slower even without the key ring, and 49 ns with it. Only worth another look if the ring leaves Position.
- **Padding the Zobrist rows to 256:** removed no bounds check.
- **Per-pawn masks for passed pawns:** 30 ns, against 11 for set-wise fills with each side flipped into White's view. Use fills for any pawn-structure term.
- **Unpinned bench beside the bot:** paired ratios ranged ±40%; pin the parent to one CPU (±3%).
- **Linear draw scaling by the halfmove clock:** with a kept table it hides the clock below 90, and Stone gave away pawns to reset the clock. The roadmap covers its return in Phase 5.

**An unexplained -1.48 ± 0.54%** (placement weights, 2026-12-18) came with every hot function instruction-identical to main and only BSS moved; pads restoring the old offsets mod 4096 gave 0.0 ± 0.6%. Compare normalised objdump before guessing a code cause; the linker sorts BSS by size (`go tool nm -size -sort address`).

**The HCE (now on `classic`):** Evaluate cost 105-137 ns, 34.5% of the bench; 1 ns of Evaluate was about 0.9 ns per node. A pawn cache keyed by both pawn bitboards (4K entries) cut Evaluate by 23 ns.

**Quiescence:** about half of the bench CPU after LMP and 47% with SEE pruning. Evaluation is the largest part, and SEE there takes about 2.6%.

**Clearing:** the TT clears by generation (0.26 µs); the 1.125 MiB continuation table takes about 47 µs.

**Position types tagger:** Of was 989 ns; with the proof recorder (off) and both sides and every piece evaluated it is 1,265 ns (+28%), still 0 allocs. countMoves is about a third of it.
