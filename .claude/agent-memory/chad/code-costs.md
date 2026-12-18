---
name: code-costs
description: Measured costs of move generation, make/unmake, evaluation and quiescence, and ideas already tried and rejected
metadata:
  type: project
---

All on the 5800X with `GOAMD64=v3`, December 2026. Measure again before relying on one; they are here so that a rejected idea isn't tried twice.

| What | Cost |
|---|---|
| Make and unmake | 17-19 ns a move |
| `GenerateLegal` | 100-116 ns a position |
| Magic lookup | 2.3-2.4 ns |
| `Between` from its table | 0.5 ns (2.5 computed from attacks) |
| Evaluation before the passed-pawn term | 54 ns |
| Evaluation with it | 68 ns |
| `IsDraw` | 6 ns, 29 for the longest scan |

**Rejected, with the reason**
- **Copy-make:** 12% slower even without the key ring, and 49 ns with it. Only worth another look if the ring leaves Position.
- **Padding the Zobrist rows to 256:** removed no bounds check.
- **Searching for magics at startup:** 183 ms, against 1.2 ms from stored factors.
- **Incremental piece-square scores:** an estimated +12-14% NPS, but the values would live below the evaluation, and the net's accumulator replaces them.
- **Per-pawn masks for passed pawns:** 30 ns, against 11 for set-wise fills with each side flipped into White's view. Use fills for any pawn-structure term.
- **Linear draw scaling by the halfmove clock:** with a kept table it hides the clock below 90, and Stone gave away pawns to reset the clock. The roadmap covers its return in Phase 5.

**Candidates, not measured**
- Packing Undo's small fields into one word: building it field by field cost about 0.8 ns when one was added.
- Per-ply move lists owned by the caller in perft: each `MoveList` on the stack zeroes about 1 KB.
- Slider generation through a function value, pawns generated one by one, and the pin finder running with no snipers.

**Quiescence:** about half of the bench CPU after LMP and 47% with SEE pruning. Evaluation is the largest part, and SEE there takes about 2.6%.

**Clearing:** the TT clears by generation (0.26 µs). The 1.125 MiB continuation table takes about 47 µs, about 4% of one 5,000-node labelling search (2026-12-18, loaded machine). The quiet scorer with PieceOn and two row lookups costs 100 against the inline budget of 80.
