# Lesson 4: Static exchange evaluation

**The question:** does this capture lose material? And can we tell without searching it?

Written at commit `97069f0`. Every code link opens the code as it was at that commit, so the links and the quoted code always agree. The search may have changed since: to find a function in today's code, search for its name.

## 1. An exchange on one square

In [lesson 3](03-quiescence.md), quiescence dropped every capture that "loses material" before searching it. This lesson opens that black box.

An **exchange** is a series of captures on one square. Each capture can be answered by a recapture, and either side may stop whenever recapturing would cost more than it gains. **Static exchange evaluation (SEE)** works out the result of that exchange without making a single move: it only looks at which pieces attack the square. That is what "static" means here.

White to move: `3r2k1/8/8/3p4/8/8/3R4/3R2K1 w - - 0 1`

```
8  . . . r . . k .
7  . . . . . . . .
6  . . . . . . . .
5  . . . p . . . .
4  . . . . . . . .
3  . . . . . . . .
2  . . . R . . . .
1  . . . R . . K .
   a b c d e f g h
```

Can White take the pawn on d5? The rook on d1 stands behind the rook on d2. It attacks d5 only once the d2 rook has moved. A piece that attacks through another is an **x-ray** attacker, and two rooks on one file are a **battery**.

SEE uses fixed piece values: pawn 100, knight 300, bishop 300, rook 500, queen 900. Here is the exchange as a small tree, with each side free to stop:

| After | White's gain so far | Who decides next | Choices |
|---|---|---|---|
| 1.Rxd5 | +100 | Black | stop (+100), or 1...Rxd5 |
| 1...Rxd5 | +100 − 500 = −400 | White | stop (−400), or 2.Rxd5 |
| 2.Rxd5 | −400 + 500 = +100 | Black | nothing left to recapture with: +100 |

Working back from the bottom, as in [lesson 1](01-negamax-and-alpha-beta.md):

- White recaptures, because +100 beats −400.
- Black is then indifferent: stopping gives White +100, and recapturing gives White +100 too.

So SEE says 1.Rxd5 wins **+100**.

Each side always recaptures with its **least valuable attacker**: a pawn before a knight, a rook before a queen. Giving up the cheapest piece first is nearly always best.

## 2. Asking a yes-or-no question

Stone's SEE never computes the +100. It answers a narrower question: *does this capture gain at least t?* The number t is the **threshold**. Quiescence asks with t = 0: does the capture at least break even?

A yes-or-no question is cheaper, because SEE can stop as soon as the answer is certain. Often that happens before it has looked for a single attacker.

The value can still be recovered from two answers. SEE of 1.Rxd5 is exactly +100 because the answer is yes for t = 100 and no for t = 101. The tests use exactly that pair of calls.

## 3. The code

The values, [see.go:8-13](https://github.com/SuzerainY/stone-chess-go/blob/97069f01b6adbfd7476208e049c52396ad61cc8f/internal/search/see.go#L8-L13):

```go
const (
	pawnExchangeValue  = 100
	minorExchangeValue = 300
	rookExchangeValue  = 500
	queenExchangeValue = 900
)
```

The king has no entry, so its value is 0. A legal king capture never steps into an attack, so the king is never lost in an exchange.

The entry point is `see`, [see.go:44-56](https://github.com/SuzerainY/stone-chess-go/blob/97069f01b6adbfd7476208e049c52396ad61cc8f/internal/search/see.go#L44-L56):

```go
func see(p *board.Position, m chess.Move, threshold int) bool {
	from, to := m.From(), m.To()
	shift := exchangeShifts[m.Kind()][m.Promotion()]
	balance := exchangeValues[p.PieceOn(to).Type()] + shift.gain - threshold
	if balance < 0 {
		return false
	}
	balance = exchangeValues[p.PieceOn(from).Type()] + shift.risk - balance
	if balance <= 0 {
		return true
	}
	return exchangeHolds(p, m, balance)
}
```

It makes two quick tests before any real work:

1. `balance` starts as the victim's value less the threshold. If that is below 0, even a capture that nobody answers misses the threshold: **no**.
2. Then `balance` becomes our capturing piece's value less the first balance. That is how far short of the threshold we would fall if the opponent took our piece in return. If it is 0 or less, we meet the threshold even after losing the piece: **yes**.

`shift` adjusts both for special moves, through a table built by `newExchangeShifts`, [see.go:31-42](https://github.com/SuzerainY/stone-chess-go/blob/97069f01b6adbfd7476208e049c52396ad61cc8f/internal/search/see.go#L31-L42):

- **En passant** captures a pawn that isn't on the target square, so it gains 100.
- **A promotion** gains, and also risks, the new piece in place of the pawn.
- **Castling** is stored as the king capturing its own rook, and the shift of −500 cancels that "capture".

If neither quick test decides, `exchangeHolds` plays out the exchange, [see.go:58-80](https://github.com/SuzerainY/stone-chess-go/blob/97069f01b6adbfd7476208e049c52396ad61cc8f/internal/search/see.go#L58-L80):

```go
func exchangeHolds(p *board.Position, m chess.Move, balance int) bool {
	from, to := m.From(), m.To()
	victim := chess.NewSquare(to.File(), from.Rank()).Bitboard() & enPassantMasks[m.Kind()]
	occ := (p.Occupancy(chess.White) | p.Occupancy(chess.Black)) &^ from.Bitboard() &^ victim
	side, holds := p.Side(), 1
	for {
		side = side.Other()
		attackers := p.AttackersTo(to, occ) & occ
		ours := attackers & p.Occupancy(side)
		if ours == 0 {
			return holds == 1
		}
		holds ^= 1
		piece, sq := leastValuableAttacker(p, ours, side)
		if piece == chess.King {
			return (holds == 1) == (attackers == ours)
		}
		if balance = exchangeValues[piece] - balance; balance < holds {
			return holds == 1
		}
		occ &^= sq.Bitboard()
	}
}
```

Two new terms:

- A **bitboard** is a 64-bit number with one bit per square. `occ` is the bitboard of occupied squares.
- **Lifting** a piece means clearing its bit from `occ`, with Go's and-not operator: `occ &^= sq.Bitboard()` clears every bit of `occ` that is set in `sq.Bitboard()`. `AttackersTo(to, occ)` then finds the attackers as if that piece were gone, and so it finds the x-ray attackers behind it. The `& occ` drops the pieces already used up.

The loop, step by step:

- `side` alternates, starting with the opponent's recapture.
- `holds` is 1 when, if the exchange stopped now, the result would meet the threshold. Each capture flips it.
- If the side to recapture has no attacker left, the exchange stops, and `holds` is the answer.
- Otherwise it captures with its least valuable attacker, and `balance` becomes that piece's value less the old balance. That is how badly the side that has just captured would fare if its piece were taken in turn.
- If that is below `holds`, that side is safe even then, so the exchange is decided in its favour.

Why compare with `holds` instead of 0? A result exactly at the threshold counts as a success for us. So we are safe when `balance` is at most 0, which for whole numbers is `balance < 1`. The opponent is safe only when it is strictly below 0, `balance < 0`. After our capture `holds` is 1, and after theirs it is 0.

The **king** is special. It may recapture only if no enemy piece still attacks the square, `attackers == ours`. If it can't, its capture is cancelled, and the result stands as it was before it.

Finding the least valuable attacker, `leastValuableAttacker`, [see.go:82-89](https://github.com/SuzerainY/stone-chess-go/blob/97069f01b6adbfd7476208e049c52396ad61cc8f/internal/search/see.go#L82-L89):

```go
func leastValuableAttacker(p *board.Position, ours chess.Bitboard, side chess.Color) (chess.PieceType, chess.Square) {
	for piece := range chess.King {
		if found := ours & p.Pieces(chess.NewPiece(side, piece)); found != 0 {
			return piece, found.LSB()
		}
	}
	return chess.King, ours.LSB()
}
```

It tries pawns, then knights, bishops, rooks and queens, and the king last. `range chess.King` counts from 0 up to one below `King`, and the piece types are numbered in that order, so the loop covers pawn to queen. Among pieces of one type, `LSB` (least significant bit) picks the lowest square.

### 1.Rxd5, traced

Here is the battery position with t = 0, traced step by step. The numbers come from a one-off copy of `see.go` with print lines added. That copy isn't kept, but you can follow every step by hand from the code above.

| Step | Code | Computation | `balance` | `holds` | Decided? |
|---|---|---|---|---|---|
| 1 | first test | pawn 100 − threshold 0 | 100 | | no: 100 ≥ 0 |
| 2 | second test | rook 500 − 100 | 400 | | no: losing the rook would leave White 400 short |
| 3 | Black 1...Rxd5 | rook 500 − 400 | 100 | 0 | 100 < 0? no: if White retakes, Black is 100 short |
| 4 | White 2.Rxd5, the x-ray rook | rook 500 − 100 | 400 | 1 | 400 < 1? no |
| 5 | Black has no attacker | | | 1 | **yes**: `holds == 1` |

Two shorter cases:

- **The defended pawn of lesson 3**, 1.Qxd5 in `4k3/8/4p3/3p4/8/8/8/3QK3 w - - 0 1`. The first test gives 100, and the second 900 − 100 = 800. Black recaptures with the e6 pawn: 100 − 800 = −700, which is below `holds`, 0. Black is safe, so the answer is **no**. SEE is −800, and quiescence drops the capture.
- **A bishop takes a knight defended by a pawn**, in `4k3/8/2p5/3n4/8/5B2/8/4K3 w - - 0 1`. The first test gives 300, and the second 300 − 300 = 0, which is at most 0: **yes**, at once, without looking for a single attacker. Trading a bishop for a knight isn't "losing", because both are worth 300 to SEE.

## 4. What SEE gets wrong

SEE is fast because it ignores almost everything except the one square.

- **Pins.** A pinned piece still counts as an attacker. White to move: `4k3/3n4/8/1B2p3/8/8/8/4RK2 w - - 0 1`

  ```
  8  . . . . k . . .
  7  . . . n . . . .
  6  . . . . . . . .
  5  . B . . p . . .
  4  . . . . . . . .
  3  . . . . . . . .
  2  . . . . . . . .
  1  . . . . R K . .
     a b c d e f g h
  ```

  SEE counts 1.Rxe5 as 100 − 500 = −400, because the knight on d7 "recaptures". But the knight is pinned to its king by the bishop on b5, and 1.Rxe5+ is check besides. On the board White simply wins a pawn. [TestSEECountsPinnedPiecesAsAttackers](https://github.com/SuzerainY/stone-chess-go/blob/97069f01b6adbfd7476208e049c52396ad61cc8f/internal/search/see_test.go#L44) pins this behaviour down on purpose, and [TestQuiescenceSkipsCapturesThatLoseTheExchange](https://github.com/SuzerainY/stone-chess-go/blob/97069f01b6adbfd7476208e049c52396ad61cc8f/internal/search/quiesce_test.go#L57) shows quiescence dropping such a capture.
- **Cheapest first isn't always best.** Taking with a cheap piece can uncover an enemy slider behind it. According to the package notes, [doc.go:74-82](https://github.com/SuzerainY/stone-chess-go/blob/97069f01b6adbfd7476208e049c52396ad61cc8f/internal/search/doc.go#L74-L82), trying every order of capture changed the value of 88 of 718,469 test moves. That count was made when the test was written. [TestSEECapturesWithTheLeastValuableAttackerFirst](https://github.com/SuzerainY/stone-chess-go/blob/97069f01b6adbfd7476208e049c52396ad61cc8f/internal/search/see_test.go#L148) keeps one such case.
- **A pawn that recaptures on the last rank** is counted as a pawn, not as the queen it becomes.
- **Everything else on the board:** checks, mate threats, overloaded defenders, pieces left hanging elsewhere.

That is acceptable where SEE is used: as a cheap filter near the leaves, where a wrong answer costs a little accuracy, not a lost game. Out of check, quiescence drops every capture that SEE calls losing, rightly or wrongly. The main search skips one only through SEE pruning (section 5), at some nodes with at most 4 plies left, and never a capture that gives check, so SEE pruning never skips 1.Rxe5+. The pinned knight costs Stone nothing once the position is within its depth.

A test, [TestSEEAgreesWithAnExchangeMinimaxOnRandomPositions](https://github.com/SuzerainY/stone-chess-go/blob/97069f01b6adbfd7476208e049c52396ad61cc8f/internal/search/see_test.go#L137), checks SEE against a slow exchange minimax, like the table in section 1, on positions from random games. That reference shares SEE's blind spots, so it checks the arithmetic, not the chess.

## 5. Where Stone uses SEE

At this commit, `see` has two callers:

- **Quiescence** drops captures below t = 0, in `withoutLosingCaptures`, [quiesce.go:36-44](https://github.com/SuzerainY/stone-chess-go/blob/97069f01b6adbfd7476208e049c52396ad61cc8f/internal/search/quiesce.go#L36-L44) ([lesson 3](03-quiescence.md)).
- **SEE pruning** skips captures below t = −100 × depth at shallow nodes of the main search, unless they give check, in `skipLosingCaptures`, [losingcaptures.go:34-39](https://github.com/SuzerainY/stone-chess-go/blob/97069f01b6adbfd7476208e049c52396ad61cc8f/internal/search/losingcaptures.go#L34-L39) (lesson 14).

Move ordering doesn't use it yet. It orders captures by the victim's and the attacker's type alone (lesson 6).

### What to ignore for now

| Code | Where |
|---|---|
| How `AttackersTo` finds the attackers with attack tables | `internal/board`, not part of the search |
| `enPassantMasks` and the `victim` line in `exchangeHolds`: lift the pawn taken en passant, which can uncover a rook behind it | details of en passant |
| `see`'s second caller, SEE pruning | 14 |

## 6. Try it

SEE has no UCI command, so its tests are the way to try it. First work out three cases of [TestSEEScoresTheExchangeOnTheTargetSquare](https://github.com/SuzerainY/stone-chess-go/blob/97069f01b6adbfd7476208e049c52396ad61cc8f/internal/search/see_test.go#L14) by hand, say "a rook battery recaptures through the first rook", "the king does not recapture into an attack" and "a queen recaptures behind its bishop". Then run:

```
go test ./internal/search -run "TestSEE" -v
```

```
=== RUN   TestSEEScoresTheExchangeOnTheTargetSquare
--- PASS: TestSEEScoresTheExchangeOnTheTargetSquare (0.00s)
=== RUN   TestSEECountsPinnedPiecesAsAttackers
--- PASS: TestSEECountsPinnedPiecesAsAttackers (0.00s)
=== RUN   TestSEEValuesBishopAndKnightAlike
--- PASS: TestSEEValuesBishopAndKnightAlike (0.00s)
=== RUN   TestSEEAgreesWithAnExchangeMinimaxOnRandomPositions
--- PASS: TestSEEAgreesWithAnExchangeMinimaxOnRandomPositions (0.12s)
=== RUN   TestSEECapturesWithTheLeastValuableAttackerFirst
--- PASS: TestSEECapturesWithTheLeastValuableAttackerFirst (0.00s)
PASS
```

At the root, Stone searches every move, whatever SEE says. Ask Stone about the pinned-knight position, starting it as in [lesson 3](03-quiescence.md#6-try-it):

```
position fen 4k3/3n4/8/1B2p3/8/8/8/4RK2 w - - 0 1
go depth 1
```

```
info depth 1 score cp 604 nodes 31 nps 31000 time 0 pv b5d7
bestmove b5d7
```

Stone plays 1.Bxd7+, removing the pinned knight first. Its score already counts the e5 pawn as well: after 1...Kxd7, the knight is gone, SEE now calls 2.Rxe5 safe, and quiescence takes it. You can check that the pawn falls after either capture:

```
position fen 4k3/3n4/8/1B2p3/8/8/8/4RK2 w - - 0 1 moves b5d7 e8d7
go depth 1
```

```
info depth 1 score cp 604 nodes 14 nps 14000 time 0 pv e1e5
bestmove e1e5
```

```
position fen 4k3/3n4/8/1B2p3/8/8/8/4RK2 w - - 0 1 moves e1e5
go depth 1
```

```
info depth 1 score cp -604 nodes 10 nps 10000 time 0 pv e8d8
bestmove e8d8
```

After 1.Rxe5+ itself, Black's best is worth -604: the same as 1.Bxd7+, seen from Black's side. At the root, where every move is searched, SEE's mistake about the pin costs nothing.

**Find it in today's code.** Search `internal/search` for calls to `see(`. Are there still two callers? Has move ordering started to use it?

## 7. Check your understanding

1. `6k1/5p2/8/8/8/8/8/5RK1 w - - 0 1`: what is the SEE of 1.Rxf7? And what if a white bishop stood on c4?
2. Why does `see` return yes or no instead of the exchange's value?
3. Quiescence drops 1.Rxe5+ in the pinned-knight position, which in fact wins a pawn. Why is that an acceptable price?

### Answers

1. Without the bishop, the king recaptures: 100 − 500 = **−400**. With a bishop on c4, the bishop guards f7, so the king may not recapture, and White keeps the pawn: **+100**. Both cases are in the test table.
2. Because the callers only need yes or no, and a yes-or-no answer can often be given early. The bishop-for-knight case was settled by the second test, without looking for a single attacker.
3. Quiescence only judges the leaves, where a wrong answer costs a little accuracy in one line. In the main search, SEE pruning never skips a capture that gives check, so once the position is within the main search's depth, 1.Rxe5+ is tried like any other move. Nobody has measured how often pins fool SEE in quiescence. The roadmap's Phase 4 measured pins for the other caller, SEE pruning: a pinned defender was behind 14% of the captures it skipped wrongly on the bench positions at depth 8, and the rule was kept as it is.

**Next:** [lesson 5](05-iterative-deepening-and-the-best-line.md), iterative deepening and the best line: why Stone searches depth 1, then 2, then 3, instead of going straight to depth 10.
