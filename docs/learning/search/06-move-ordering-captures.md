# Lesson 6: Move ordering: captures

**The question:** which moves should we try first, and how does Stone rank captures?

Written at commit `97069f0`. Every code link opens the code as it was at that commit, so the links and the quoted code always agree. The search may have changed since: to find a function in today's code, search for its name.

## 1. Why order matters

[Lesson 1](01-negamax-and-alpha-beta.md) showed that alpha-beta's savings depend on the order of the moves. If a node's best move comes first, its siblings are refuted quickly. If it comes last, nothing is saved. A node that will fail high wants its refutation first. And a refutation is very often a capture: the opponent has just left something hanging, and we take it.

**Move ordering** is the ranking of a node's moves before they are searched. Stone's order, from first to last:

1. the transposition table's move ([lesson 7](07-transposition-table.md));
2. the previous iteration's PV move, along that line ([lesson 5](05-iterative-deepening-and-the-best-line.md));
3. captures, by **MVV-LVA**, with captures that promote to a queen first;
4. quiet promotions to a queen;
5. the two killer moves, then the other quiet moves by their history ([lesson 8](08-killers-and-history.md));
6. underpromotions, capturing or not, last.

This lesson covers the captures and how the whole order is built.

## 2. MVV-LVA: the biggest victim, the smallest attacker

**MVV-LVA** stands for "most valuable victim, least valuable attacker". Captures are ranked first by what they take, queen before rook before minor piece before pawn. Among captures of the same piece, the one made with the cheaper piece comes first.

The chess logic: taking a queen is most likely to matter. And if the victim is defended, losing a pawn in the recapture costs less than losing a queen.

Stone builds the rank from piece numbers, in `mvvLva`, [order.go:28-30](https://github.com/SuzerainY/stone-chess-go/blob/97069f01b6adbfd7476208e049c52396ad61cc8f/internal/search/order.go#L28-L30):

```go
func mvvLva(victim, attacker chess.PieceType) int {
	return captureKey + victimWeight*int(victim) - int(attacker)
}
```

The piece types are numbered pawn 0, knight 1, bishop 2, rook 3, queen 4, king 5. `victimWeight` is 8, larger than any attacker's number, so the victim always decides first, and the attacker only breaks ties. `captureKey` is 65,536, which puts every capture above every quiet move.

### Working out an order by hand

White to move: `r1q1k3/1P6/3p1b2/8/4N3/8/5Q2/4K3 w - - 0 1`

```
8  r . q . k . . .
7  . P . . . . . .
6  . . . p . b . .
5  . . . . . . . .
4  . . . . N . . .
3  . . . . . . . .
2  . . . . . Q . .
1  . . . . K . . .
   a b c d e f g h
```

White has 43 legal moves. Here are the keys of the interesting ones, by hand. The two other constants are `queenPromotionKey`, 32,768, and `underpromotionKey`, −131,072:

| Move | Victim, attacker | Capture part | Kind part | Key |
|---|---|---|---|---|
| bxc8=Q+ | queen 4, pawn 0 | 65536 + 32 − 0 = 65568 | queen promotion +32768 | **98336** |
| bxa8=Q | rook 3, pawn 0 | 65536 + 24 − 0 = 65560 | +32768 | **98328** |
| Nxf6+ | bishop 2, knight 1 | 65536 + 16 − 1 | 0 | **65551** |
| Qxf6 | bishop 2, queen 4 | 65536 + 16 − 4 | 0 | **65548** |
| Nxd6+ | pawn 0, knight 1 | 65536 + 0 − 1 | 0 | **65535** |
| b8=Q | none | 0 | +32768 | **32768** |
| quiet moves, e.g. Ke2 | none | 0 | 0 | **0** |
| bxc8=R | queen 4, pawn 0 | 65568 | −131072 | **−65504** |
| b8=N | none | 0 | −131072 | **−131072** |

A one-off test at commit `97069f0`, not kept in the repository, printed exactly this order and these keys. The 28 quiet moves, at key 0, follow in the order the move generator produced them, because nothing has taught the history anything yet.

Notice what MVV-LVA can't see. 1.Nxd6+ forks the king and the queen on c8, yet it comes fifth, because it only takes a pawn. Here that costs nothing, since 1.bxc8=Q+ comes first anyway. But MVV-LVA judges a capture only by the two pieces involved.

## 3. The code: one key per move

Every move gets one integer key, the sum of two table lookups, in `orderKey`, [order.go:55-59](https://github.com/SuzerainY/stone-chess-go/blob/97069f01b6adbfd7476208e049c52396ad61cc8f/internal/search/order.go#L55-L59):

```go
func orderKey(p *board.Position, m chess.Move) int {
	victim := p.PieceOn(m.To()).Type()
	attacker := p.PieceOn(m.From()).Type()
	return captureKeys[victim][attacker] + kindKeys[m.Kind()][m.Promotion()]
}
```

- `captureKeys[victim][attacker]` holds `mvvLva` for every pair, and 0 when the target square is empty: `NoPieceType` has no row filled in.
- `kindKeys[kind][promotion]` adjusts for the special moves.

The kind table is built once, by `newKindKeys`, [order.go:42-53](https://github.com/SuzerainY/stone-chess-go/blob/97069f01b6adbfd7476208e049c52396ad61cc8f/internal/search/order.go#L42-L53):

```go
func newKindKeys() [chess.NumMoveKinds][chess.NoPieceType + 1]int {
	var keys [chess.NumMoveKinds][chess.NoPieceType + 1]int
	for promoted := chess.Knight; promoted < chess.Queen; promoted++ {
		keys[chess.Promotion][promoted] = underpromotionKey
	}
	keys[chess.Promotion][chess.Queen] = queenPromotionKey
	for promoted := range chess.NoPieceType + 1 {
		keys[chess.EnPassant][promoted] = mvvLva(chess.Pawn, chess.Pawn)
		keys[chess.Castling][promoted] = -mvvLva(chess.Rook, chess.King)
	}
	return keys
}
```

- **Promotions:** +32,768 for a queen, −131,072 for a knight, bishop or rook. That puts an underpromotion below every quiet move, even one that captures a queen.
- **En passant:** the target square is empty, so the capture part is 0, and the kind adds a pawn takes pawn.
- **Castling:** Stone stores castling as the king taking its own rook. The capture part would rank it as "king takes rook", so the kind part subtracts exactly that, and castling ends at 0, like any quiet move.

The constants, [order.go:10-21](https://github.com/SuzerainY/stone-chess-go/blob/97069f01b6adbfd7476208e049c52396ad61cc8f/internal/search/order.go#L10-L21):

```go
const (
	quietKey          = 0
	queenPromotionKey = 1 << 15
	captureKey        = 1 << 16
	underpromotionKey = -(1 << 17)
	pvKey             = 1 << 18
	tableKey          = pvKey + 1
	victimWeight      = 8
	keyBias           = 1 << 18
	keyShift          = 32
	indexShift        = 16
)
```

`pvKey` and `tableKey` are the largest keys of all, so the old PV move and the table's move come first. The killers' and the history's keys, lesson 8, lie between −16,384 and 16,386: above the underpromotions and below the quiet queen promotions.

### Filling and picking

`fill` computes the keys for a node's moves, [order.go:66-82](https://github.com/SuzerainY/stone-chess-go/blob/97069f01b6adbfd7476208e049c52396ad61cc8f/internal/search/order.go#L66-L82):

```go
func (o *moveOrder) fill(p *board.Position, moves []chess.Move, pv, tableMove chess.Move, quiet *quietOrder) {
	o.count = len(moves)
	entries := o.entries[:len(moves)]
	for i, m := range moves {
		key := orderKey(p, m)
		if key == quietKey {
			key = quiet.key(m)
		}
		if m == pv {
			key = pvKey
		}
		if m == tableMove {
			key = tableKey
		}
		entries[i] = uint64(key+keyBias)<<keyShift | uint64(board.MaxMoves-1-i)<<indexShift | uint64(m)
	}
}
```

- A move with the quiet key 0 asks the killers and the history instead (lesson 8).
- The PV move and the table's move override the key. They can only raise a move that was generated in this position, so a stale move from the table or the old line is never played.
- Each entry packs three things into one 64-bit number: the key, shifted up by `keyBias` so that it is never negative, in the top 32 bits; then 511 minus the move's place in the generated list; then the move itself in the low 16 bits. Comparing two entries as plain numbers compares their keys first, and among equal keys, the move generated first wins.

Then `next` picks the best remaining move, just before it is searched, [order.go:109-119](https://github.com/SuzerainY/stone-chess-go/blob/97069f01b6adbfd7476208e049c52396ad61cc8f/internal/search/order.go#L109-L119):

```go
func (o *moveOrder) next(i int) chess.Move {
	entries := o.entries[i:o.count]
	best := 0
	for j, e := range entries {
		if e > entries[best] {
			best = j
		}
	}
	entries[0], entries[best] = entries[best], entries[0]
	return chess.Move(entries[0])
}
```

It scans the moves not yet searched for the largest entry and swaps it into place `i`. That is one step of a selection sort, done lazily. Why not sort everything up front? Because most nodes that cut off do so on the first move or two. A node that cuts off on its first move pays for one scan, not for a full sort of 40 moves.

`orderMoves`, the function the main search calls, [negamax.go:61-69](https://github.com/SuzerainY/stone-chess-go/blob/97069f01b6adbfd7476208e049c52396ad61cc8f/internal/search/negamax.go#L61-L69), finds the PV move and the killers and history for the ply, then calls `fill`. Quiescence calls `fill` directly, with no PV or table move.

## 4. How good is the order?

Stone's tool `searchstats` runs the bench positions and counts where in the order each cutoff happened. Its first rows, from `go run ./cmd/searchstats`:

```
move	hash	noisy	quiet	all	all cumulative	quiet cumulative
1	92942	196723	36400	326065	81.65%	40.39%
2	0	16741	29149	45890	93.14%	72.73%
3	0	2406	12096	14502	96.77%	86.15%
```

- 81.65% of the main search's cutoffs come from the **first** move searched. That is the **first-move cutoff rate**, the usual single measure of move ordering.
- The "hash" column counts the table's move or the old PV move, "noisy" the captures and promotions, and "quiet" the quiet moves.
- Most first-move cutoffs, 196,723 of 326,065, are captures, which supports the chess intuition above.

## 5. What Stone doesn't do yet

Today, every capture except an underpromotion is searched before every quiet move, even a capture that loses material, like a queen taking a defended pawn. [Lesson 4](04-static-exchange-evaluation.md)'s SEE could tell those apart, but the ordering doesn't use it. The roadmap's Phase 5 plans a **staged move picker**, which generates the quiet moves only once the table's move and the captures have failed to cut. Straight after it comes a change that puts **captures that lose material after the quiet moves**.

### What to ignore for now

| Code | Lesson |
|---|---|
| `quiet.key(m)` and `quietOrderAt`: the killers and the history | 8 |
| The table's move, `tableMove` | 7 |
| `drop`: removing moves that will be skipped | 14 |
| `searched`: reading back the move at a place, used after a cutoff | 8 |

## 6. Try it

Build Stone from the repository root, as in [AGENTS.md](../../../AGENTS.md): `go build -o stone ./cmd/stone` (`stone.exe` on Windows).

The move order is not visible through UCI, so this lesson's exercises are a tool, the tests and a computation by hand. First run the statistics (a few seconds):

```
go run ./cmd/searchstats
```

The rows above are part of its output.

Then the ordering tests:

```
go test ./internal/search -run "TestMovesAreOrderedByTheRoadmapThenByGeneration|TestCastlingOrdersAsAQuietMove|TestWithoutAPVMoveTheOrderStartsWithTheBestCapture|TestTableMoveRanksFirstAndThePVMoveSecond" -v
```

```
=== RUN   TestMovesAreOrderedByTheRoadmapThenByGeneration
--- PASS: TestMovesAreOrderedByTheRoadmapThenByGeneration (0.00s)
=== RUN   TestCastlingOrdersAsAQuietMove
--- PASS: TestCastlingOrdersAsAQuietMove (0.00s)
=== RUN   TestWithoutAPVMoveTheOrderStartsWithTheBestCapture
--- PASS: TestWithoutAPVMoveTheOrderStartsWithTheBestCapture (0.00s)
=== RUN   TestTableMoveRanksFirstAndThePVMoveSecond
--- PASS: TestTableMoveRanksFirstAndThePVMoveSecond (0.00s)
PASS
```

[TestMovesAreOrderedByTheRoadmapThenByGeneration](https://github.com/SuzerainY/stone-chess-go/blob/97069f01b6adbfd7476208e049c52396ad61cc8f/internal/search/order_test.go#L89) checks the whole order against a plain sort by class, victim and attacker, written separately in the test. Section 2's position is the first of its `orderFENs`.

**Find it in today's code.** Find the two tables `orderKey` reads, and check whether captures are still ranked by MVV-LVA alone, or whether a staged picker or SEE has arrived.

## 7. Check your understanding

1. Compute the keys of "pawn takes knight" and "queen takes rook". Which is searched first?
2. A node has 40 moves and cuts off on its second move. How many entries does `next` examine in all, and how many would a full sort have handled?
3. Why does castling end with the key 0, when on Stone's board it looks like the king capturing a rook?

### Answers

1. Pawn takes knight: 65,536 + 8 × 1 − 0 = 65,544. Queen takes rook: 65,536 + 8 × 3 − 4 = 65,556. Queen takes rook comes first: the victim decides, and a rook outranks a knight.
2. `next(0)` scans all 40 entries and `next(1)` the remaining 39, so 79 in all. A full sort would have ordered all 40 moves, though 38 of them are never searched.
3. The capture table gives "king takes rook" its `mvvLva` key, and the castling row of the kind table adds exactly minus that. The two cancel, so castling ranks with the quiet moves, where it belongs.

**Next:** [lesson 7](07-transposition-table.md), the transposition table: what to do when the search reaches a position it has already searched.
