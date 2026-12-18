# Lesson 12: Null move and zugzwang

**The question:** if I could pass and still be winning, must I search?

Written at commit `08949bc`. Every code link opens the code as it was at that commit, so the links and the quoted code always agree. The search may have changed since: to find a function in today's code, search for its name.

## 1. The bet: passing is the worst move

In almost every chess position, the side to move has some move better than doing nothing. A developing move, a capture, a pawn push: something improves the position. So if a side could **pass**, give the move to the opponent, and *still* be doing well enough, then with a real move it would surely be doing even better.

**Null-move pruning** turns that into a test. At a node that needs only to prove "at least beta", the side to move plays a **null move**: it passes. The opponent then gets a search, made shallower than usual to keep it cheap. If even after passing the side to move still scores at least beta, the node fails high at once, without searching a single real move.

The bet is the **null-move observation**: passing is the worst move available. It is cheap to check and usually right. It is wrong in exactly one kind of position: one where every move makes things worse, so passing would be best. That is **zugzwang**, German for "compulsion to move".

Compared with [lesson 11](11-reverse-futility-pruning.md)'s reverse futility pruning, which trusts the static evaluation alone, the null move asks a real question: a small search of what the opponent can do with a free move. So it notices threats that a single evaluation can't, and it works at any depth from 3 up, not just near the leaves.

## 2. A worked example by hand

A zero-window node at depth 8 has beta = 50. White is to move, a knight up, and the static evaluation is 300.

1. The evaluation, 300, is at least beta, so a null move is worth trying.
2. White passes. The reduction is R = 3 + depth / 3 = 3 + 2 = 5, so Black's search is at depth 8 − 1 − 5 = 2, instead of 7 for a real move.
3. Black's window is (−50, −49): Black is asked only whether it can get White below 50.
4. If Black's depth-2 search can't, it scores at most −50 for Black, so at least 50 for White: the node fails high on that score.

The whole node cost one depth-2 search instead of a depth-7 search of one move or more.

The depth after passing, `nullDepth`, for each depth:

| Depth | 3 to 6 | 7 | 8, 9 | 10 | 11, 12 | 13 | 14, 15 |
|---|---|---|---|---|---|---|---|
| Depth after passing | 0 | 1 | 2 | 3 | 4 | 5 | 6 |

Up to depth 6, the opponent's answer is only quiescence: captures and check evasions.

## 3. The code

`nullMove` and its rules are [nullmove.go:8-55](https://github.com/SuzerainY/stone-chess-go/blob/08949bc16b2e7420b505bc2f6b6edf7044fbb32f/internal/search/nullmove.go#L8-L55):

```go
const (
	nullMinDepth      = 3
	nullBaseReduction = 3
	nullDepthDivisor  = 3
)

func (s *Searcher) nullMove(p *board.Position, depth, ply, alpha, beta int) (int, bool) {
	if !s.nullAllowed(p, depth, ply, alpha, beta) {
		return 0, false
	}
	u := p.MakeNull()
	child := &s.frames[ply+1]
	child.afterNull = true
	score := -s.negamax(p, nullDepth(depth), ply+1, -beta, 1-beta, false)
	child.afterNull = false
	p.UnmakeNull(u)
	if s.aborted {
		return Draw, true
	}
	return unprovenMate(score, beta), score >= beta
}

func (s *Searcher) nullAllowed(p *board.Position, depth, ply, alpha, beta int) bool {
	f := &s.frames[ply]
	return depth >= nullMinDepth && zeroWindow(alpha, beta) && !f.afterNull && p.Halfmove() < untrustedHalfmove &&
		!isMate(beta) && hasPieces(p) && f.eval >= beta
}

func nullDepth(depth int) int {
	return max(depth-1-nullBaseReduction-depth/nullDepthDivisor, 0)
}

func isMate(score int) bool {
	return score >= MateBound || score <= -MateBound
}

func hasPieces(p *board.Position) bool {
	us := p.Side()
	kingAndPawns := p.Pieces(chess.NewPiece(us, chess.King)) | p.Pieces(chess.NewPiece(us, chess.Pawn))
	return p.Occupancy(us)&^kingAndPawns != 0
}

func unprovenMate(score, beta int) int {
	if score >= MateBound {
		return beta
	}
	return score
}
```

`nullMove` makes the null move with board's `MakeNull`, which hands the move to the other side, clears the en passant square and restarts the halfmove clock. It marks the child's frame `afterNull`, searches, and takes the pass back. The child's window is (−beta, 1 − beta): a zero window at beta, seen from the opponent.

`nullAllowed` tries the null move only when every condition holds, cheapest first:

1. **Depth at least 3.**
2. **A zero window.** A PV node carries the line the search reports, and a pass must never stand in for it.
3. **Not right after a null move** (`afterNull`). Two passes in a row would give back the same position two plies shallower, and prove nothing.
4. **The halfmove clock below 90.** The null move restarts the clock, which would hide the fifty-move rule inside its subtree (lesson 7).
5. **Beta not a mate score** (`isMate`).
6. **A piece besides king and pawns** (`hasPieces`): the zugzwang guard, section 4.
7. **The static evaluation at least beta.** If the side to move is already below beta, a pass won't lift it. In check the frame holds `noEval` ([lesson 11](11-reverse-futility-pruning.md)), so a side in check never passes, which would be illegal anyway.

When the search after passing reaches beta, the node fails high, on that score, like any fail-soft cutoff, with one exception: `unprovenMate`. If the search found a mate after a pass, it is not a mate in the real game, where the pass is not a legal move. So a mate score is cut back to beta. And like RFP, a null-move cutoff stores nothing in the table.

### What to ignore for now

| Code | Lesson |
|---|---|
| `MakeNull` and `UnmakeNull` inside board, and how repetition scans stop at a null move | the board package |
| The aborted case, `Draw, true` | 15 |

## 4. Zugzwang, and why pawn endings are excluded

In zugzwang the bet is wrong by definition: the side to move would like to pass, and the null move lets it. The search then concludes that the position holds, when in the real game the side must move and lose.

Zugzwang is common in pawn endings, where a king move can lose the opposition or a pawn move can lose a tempo for good. So Stone never passes, and never prunes by RFP, when the side to move has only its king and pawns. That is `hasPieces`.

The test of the guard uses this position: `8/1P6/p7/8/8/8/4K3/7k w - - 0 1`.

```
8  . . . . . . . .
7  . P . . . . . .
6  p . . . . . . .
5  . . . . . . . .
4  . . . . . . . .
3  . . . . . . . .
2  . . . . K . . .
1  . . . . . . . k
   a b c d e f g h
```

1.b8=Q is the natural move, but the quiet 1.Kf2 mates in three: it takes g1 and g2 from the black king, so Black has only ...Kh2 and ...a5. Stone's line is 1.Kf2 a5 2.b8=Q a4 3.Qh8#. `TestKingAndPawnZugzwangsAreFoundWithNullMovesOn` requires Stone to find it at depth 5, [nullmove_test.go:97-103](https://github.com/SuzerainY/stone-chess-go/blob/08949bc16b2e7420b505bc2f6b6edf7044fbb32f/internal/search/nullmove_test.go#L97-L103):

```go
var zugzwangMates = []struct {
	name, fen, best string
	depth, mateIn   int
}{
	{"Kf2 leaves Black only king and pawn moves", "8/1P6/p7/8/8/8/4K3/7k w - - 0 1", "e2f2", 5, 3},
	{"Kf6 leaves Black only king and pawn moves", "7k/4Pp2/8/5K2/8/8/3P4/8 w - - 0 1", "f5f6", 7, 4},
}
```

Black has only a king and a pawn, so the guard stops Black from passing. In a one-off build at commit `08949bc`, not kept in the repository, the guard was removed. Black then passed and cut off 281 times, White not once, and Stone found 1.Kf2 only at depth 9. In a pawn ending, a search that lets a side pass is searching a different game.

## 5. When the bet fails anyway: a rook on the board

The guard only covers pawn endings. Zugzwang can happen with pieces too, and then nothing protects the search. This position, `8/8/p1p5/1p5p/1P5p/8/PPP2K1p/4R1rk w - - 0 1`, is a standard test of null moves in zugzwang:

```
8  . . . . . . . .
7  . . . . . . . .
6  p . p . . . . .
5  . p . . . . . p
4  . P . . . . . p
3  . . . . . . . .
2  P P P . . K . p
1  . . . . R . r k
   a b c d e f g h
```

The winning move is 1.Rf1! Then Black's rook is pinned against its king, and the king has no square: g1 holds its own rook, h2 its own pawn, and g2 is White's. Black has four legal moves: ...a5, ...c5, ...h3 and ...Rxf1+. Black would love to pass. With the null move, the search lets it.

The table compares two searches with the default 16 MB table. The first row is Stone as it is: `go depth 18` shows its first two columns (section 7), and the mate column comes from a longer one-off run. The second row is a one-off run with only the null move switched off. Both runs were at commit `08949bc` and aren't kept in the repository.

| | 1.Rf1 from | Its score | Mate found |
|---|---|---|---|
| Stone as it is | depth 17, 597,767 nodes | 0, a draw | not within 30 million nodes (depth 44) |
| Without the null move | depth 12, 155,282 nodes | −257 at first | mate in 10, at depth 19, 3.3 million nodes |

Up to depth 16, Stone thinks White is lost, about −4, and plays 1.Re5. A trace of the search after 1.Rf1 to depth 18 counted the null-move cutoffs: 2,366 by Black and 232 by White. Black passing is what hides the win.

The team knows this one. The roadmap's Phase 5 considers a **verification search**, which repeats a null-move cutoff with a real search before trusting it, at nodes where the side that passes has exactly one piece besides its king and pawns, as Black does here. It is built only if an audit shows that null-move cutoffs are clearly worse there, and kept only if it converts at least 5 more of about 60 won endings from Stone's own games.

## 6. Does it pay?

The null move was merged in [#121](https://github.com/SuzerainY/stone-chess-go/pull/121). The bench, searched to the same depth, fell from 3,189,991 nodes to 2,388,943, 25.1% fewer. Its description quotes both SPRTs:

```
STC: +132.79 ± 37.83 nElo, LLR 2.96 (-2.94, 2.94) [0.00, 10.00], 324 games, 8+0.08
LTC: +213.83 ± 43.77 nElo, LLR 2.97 (-2.94, 2.94) [0.00, 10.00], 242 games, 40+0.4
```

Both stopped early, when the evidence crossed the bound, so the PR warns that the values overstate the gain. The PR's game review found no loss to zugzwang in the 566 SPRT games, and one miss caused by the null move, in a game already lost.

That is the trade: a zugzwang like section 5's is missed, and the SPRTs say that the depth gained everywhere else is worth far more.

## 7. Try it

Build Stone from the repository root, as in [AGENTS.md](../../../AGENTS.md): `go build -o stone ./cmd/stone` (`stone.exe` on Windows), then start `./stone`. Type each command, and `quit` only at the end. The `nps` and `time` figures depend on the machine.

1. The pawn ending of section 4:

```
ucinewgame
position fen 8/1P6/p7/8/8/8/4K3/7k w - - 0 1
go depth 5
```

```
info depth 1 score cp 870 nodes 13 nps 13000 time 0 pv b7b8q
info depth 2 score cp 845 nodes 106 nps 106000 time 0 pv e2d3 a6a5
info depth 3 score cp 1089 nodes 429 nps 429000 time 0 pv b7b8q h1g2 b8a8
info depth 4 score cp 1089 nodes 730 nps 730000 time 0 pv b7b8q h1g2 b8a8 g2g3
info depth 5 score mate 3 nodes 1973 nps 1973000 time 0 pv e2f2 a6a5 b7b8q a5a4 b8h8
bestmove e2f2
```

Until depth 4, Stone prefers the natural 1.b8=Q, except for 1.Kd3 at depth 2. Depth 5 finds the mate in three.

2. The rook ending of section 5:

```
ucinewgame
position fen 8/8/p1p5/1p5p/1P5p/8/PPP2K1p/4R1rk w - - 0 1
go depth 18
```

```
info depth 1 score cp -419 nodes 76 nps 76000 time 0 pv e1e7
info depth 2 score cp -505 nodes 339 nps 339000 time 0 pv e1e5 g1g2
info depth 3 score cp -505 nodes 623 nps 623000 time 0 pv e1e5 g1g2 f2f3
info depth 4 score cp -505 nodes 933 nps 933000 time 0 pv e1e5 g1g2 f2f3 g2c2
info depth 5 score cp -434 nodes 2499 nps 2499000 time 1 pv e1e5 g1c1 c2c3 c1c2 f2f3
info depth 6 score cp -427 nodes 4107 nps 4107000 time 1 pv e1e5 g1c1 e5c5 c1b1 b2b3 b1b2
info depth 7 score cp -427 nodes 6519 nps 3259500 time 2 pv e1e5 g1c1 e5c5 c1b1 b2b3 b1b2 c5c6
info depth 8 score cp -433 nodes 11430 nps 2857500 time 4 pv e1e5 g1g2 f2f3 g2g4 c2c3 g4g3 f3f2 g3g2
info depth 9 score cp -433 nodes 16604 nps 3320800 time 5 pv e1e5 g1g2 f2f3 g2g4 c2c3 g4g3 f3f2 g3g2 f2f3
info depth 10 score cp -441 nodes 25343 nps 3167875 time 8 pv e1e5 g1g2 f2f3 h4h3 e5h5 g2c2 h5h3 c2b2 h3h6 h1g1
info depth 11 score cp -454 nodes 37917 nps 3447000 time 11 pv e1e5 g1g2 f2f3 h4h3 e5e1 g2g1 e1e6 g1b1 e6c6 b1b2 a2a3
info depth 12 score cp -416 nodes 84831 nps 3855954 time 22 pv e1e5 g1g2 f2f3 g2g3 f3f2 g3g1 e5h5 g1g2 f2f1 g2c2 h5h4 c2b2
info depth 13 score cp -408 nodes 150201 nps 4291457 time 35 pv e1e5 g1g2 f2f3 g2g3 f3f2 g3g1 e5h5 g1g2 f2f1 g2c2 b2b3 c2a2 h5h4
info depth 14 score cp -409 nodes 198839 nps 4418644 time 45 pv e1e5 g1g2 f2f3 g2g3 f3f2 g3g1 c2c3 g1b1 e5h5 b1b2 f2f1 b2a2 h5h4 a6a5
info depth 15 score cp -424 nodes 259522 nps 5190440 time 50 pv e1e5 g1g2 f2f3 g2g6 e5h5 g6g3 f3f2 g3g4 f2f3
info depth 16 score cp -424 nodes 308621 nps 4676075 time 66 pv e1e5 g1g2 f2f3 g2g6 e5h5 g6g3 f3f2 g3g4 f2f3
info depth 17 score cp 0 nodes 597767 nps 4899729 time 122 pv e1f1 h4h3 a2a3 h5h4 c2c3 a6a5 b4a5 b5b4 a3b4 g1f1 f2f1
info depth 18 score cp 0 nodes 603694 nps 4868500 time 124 pv e1f1 h4h3 a2a3 h5h4 c2c3 a6a5 b4a5 b5b4 a3b4 c6c5 b4c5 g1f1 f2f1
bestmove e1f1
```

3. Run the tests:

```
go test ./internal/search -run "TestNullDepthReducesByThreePlusAThirdOfTheDepth|TestNullMoveCutsWhenPassingStillReachesBeta|TestNullMoveFailsHighAtBetaRatherThanOnAMateFoundAfterPassing|TestKingAndPawnZugzwangsAreFoundWithNullMovesOn" -v
```

```
=== RUN   TestNullDepthReducesByThreePlusAThirdOfTheDepth
--- PASS: TestNullDepthReducesByThreePlusAThirdOfTheDepth (0.00s)
=== RUN   TestNullMoveCutsWhenPassingStillReachesBeta
--- PASS: TestNullMoveCutsWhenPassingStillReachesBeta (0.00s)
=== RUN   TestNullMoveFailsHighAtBetaRatherThanOnAMateFoundAfterPassing
--- PASS: TestNullMoveFailsHighAtBetaRatherThanOnAMateFoundAfterPassing (0.00s)
=== RUN   TestKingAndPawnZugzwangsAreFoundWithNullMovesOn
--- PASS: TestKingAndPawnZugzwangsAreFoundWithNullMovesOn (0.00s)
PASS
```

`TestNullMoveIsTriedOnlyWhenEveryConditionHolds`, [nullmove_test.go:28](https://github.com/SuzerainY/stone-chess-go/blob/08949bc16b2e7420b505bc2f6b6edf7044fbb32f/internal/search/nullmove_test.go#L28), has one row per condition of section 3.

**Find it in today's code.** Find the function that decides whether a node may pass. Is the king-and-pawns guard still there, and has a verification search been added?

## 8. Check your understanding

1. A zero-window node at depth 10 has beta = 20 and a static evaluation of 15. Is a null move tried?
2. At depth 10 with an evaluation of 40, what depth does the search after the pass get, and with which window for the opponent?
3. The search after passing finds that the opponent is mated. What score does the node return, and why not the mate?
4. In section 5, why doesn't the `hasPieces` guard help?

### Answers

1. No: 15 is below beta, and a pass won't lift the side to move above it.
2. R = 3 + 10 / 3 = 6, so depth 10 − 1 − 6 = 3. The opponent's window is (−20, −19).
3. Beta, through `unprovenMate`. The mate came after an illegal pass, so it proves nothing about the real game, only that the node reaches beta.
4. The side that passes, Black, has a rook, so `hasPieces` allows the null move. Its rook is pinned and useless, which no simple count of pieces can see.

**Next:** [lesson 13](13-late-move-reductions.md), late move reductions: must every move be searched equally deep?
