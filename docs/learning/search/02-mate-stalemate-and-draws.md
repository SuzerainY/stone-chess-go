# Lesson 2: Mate, stalemate and draws

**The question:** what is a position worth when the game is over?

Written at commit `97069f0`. Every code link opens the code as it was at that commit, so the links and the quoted code always agree. The search may have changed since: to find a function in today's code, search for its name.

## 1. Where a line ends

In [lesson 1](01-negamax-and-alpha-beta.md), every line ended at a leaf, where the evaluation gave a score. But some lines end because the game itself is over:

- **Checkmate:** the side to move is in check and has no legal move. It has lost.
- **Stalemate:** the side to move is *not* in check and has no legal move. It is a draw.
- **A draw by rule:** the fifty-move rule, a repetition, or too little material left to mate.

A position where the game is over is a **terminal node**. Its value is exact, so the search returns it and looks no further. Asking the evaluation would be wrong: it would count a queen up in a stalemate as winning.

## 2. Scoring a mate: count the plies

Stone's scores live on one scale, set in [score.go:3-9](https://github.com/SuzerainY/stone-chess-go/blob/97069f01b6adbfd7476208e049c52396ad61cc8f/internal/search/score.go#L3-L9):

```go
const (
	MaxPly    = 128
	Mate      = 32000
	MateBound = Mate - MaxPly
	Infinity  = Mate + 1
	Draw      = 0
)
```

- `Mate` is 32,000 centipawns, far beyond any evaluation.
- A side that is mated at `ply` plies from the root scores `-Mate + ply`.
- `MateBound` is 31,872. Any score at least that far from 0 is a mate score, and a test, [TestEvaluationStaysBelowMateScores](https://github.com/SuzerainY/stone-chess-go/blob/97069f01b6adbfd7476208e049c52396ad61cc8f/internal/search/score_test.go#L17), checks that even nine queens against a bare king evaluate below it.
- `Infinity` is one more than `Mate`, so every real score fits strictly inside (-`Infinity`, +`Infinity`).
- `Draw` is 0.

Why add the ply? Here is a tree by hand. White can mate at once with move A. Move B also mates, but a move later: Black has one reply, then White mates.

| Line | Black is mated at | Black's score there | Seen from the root |
|---|---|---|---|
| A, mate | ply 1 | -32000 + 1 = **-31999** | **31999** |
| B, reply, mate | ply 3 | -32000 + 3 = **-31997** | **31997** |

In line B, the score is negated three times on the way up: -31997 for Black at ply 3, 31997 for White at ply 2, -31997 for Black at ply 1, and 31997 at the root.

The root takes max(31999, 31997) and plays A, the faster mate. Without the ply, both lines would score 32,000 and look equal. An engine can then play a move that keeps a mate in 2 for ever without ever giving it: a well-known way to fail to win a won game.

The same rule helps the side that is losing. Among its replies, Black prefers one that is mated at ply 3 (-31997) to one mated at ply 1 (-31999): it puts off the mate as long as it can. That is good practice against people, who don't always find the longest mate.

The UCI protocol reports mates in moves, not plies. `MateIn` converts, [score.go:11-19](https://github.com/SuzerainY/stone-chess-go/blob/97069f01b6adbfd7476208e049c52396ad61cc8f/internal/search/score.go#L11-L19):

```go
func MateIn(score int) (int, bool) {
	if score >= MateBound {
		return (Mate - score + 1) / 2, true
	}
	if score <= -MateBound {
		return -(Mate + score) / 2, true
	}
	return 0, false
}
```

| Score | Plies to mate | `MateIn` | UCI prints |
|---|---|---|---|
| 31999 | 1 | (1 + 1) / 2 = 1 | `mate 1` |
| 31997 | 3 | (3 + 1) / 2 = 2 | `mate 2` |
| -31998 | 2 | -(2) / 2 = -1 | `mate -1`: we are mated after our move and the reply |
| -32000 | 0 | 0 | `mate 0`: the root itself is checkmate |

The conversion happens at the boundary, in `scoreText`, [searching.go:89-94](https://github.com/SuzerainY/stone-chess-go/blob/97069f01b6adbfd7476208e049c52396ad61cc8f/internal/uci/searching.go#L89-L94):

```go
func scoreText(score int) string {
	if moves, mate := search.MateIn(score); mate {
		return "mate " + strconv.Itoa(moves)
	}
	return "cp " + strconv.Itoa(score)
}
```

## 3. No legal move: mate or stalemate

When a node generates its moves and finds none, `noMoveScore` decides which way the game ended, [negamax.go:161-170](https://github.com/SuzerainY/stone-chess-go/blob/97069f01b6adbfd7476208e049c52396ad61cc8f/internal/search/negamax.go#L161-L170):

```go
func noMoveScore(p *board.Position, ply int) int {
	if p.InCheck() {
		return mated(ply)
	}
	return Draw
}

func mated(ply int) int {
	return -Mate + ply
}
```

It is called by `moves`, the function that runs a node's move loop, [negamax.go:53-55](https://github.com/SuzerainY/stone-chess-go/blob/97069f01b6adbfd7476208e049c52396ad61cc8f/internal/search/negamax.go#L53-L55):

```go
	if order.count == 0 {
		return noMoveScore(p, ply)
	}
```

and in the same way by `root` at [searcher.go:118-120](https://github.com/SuzerainY/stone-chess-go/blob/97069f01b6adbfd7476208e049c52396ad61cc8f/internal/search/searcher.go#L118-L120).

### A stalemate on the board

White to move: `7k/7p/7P/6r1/8/8/2K5/6Q1 w - - 0 1`

```
8  . . . . . . . k
7  . . . . . . . p
6  . . . . . . . P
5  . . . . . . r .
4  . . . . . . . .
3  . . . . . . . .
2  . . K . . . . .
1  . . . . . . Q .
   a b c d e f g h
```

The black rook attacks the queen. 1.Qxg5 wins the rook, but then Black has no legal move and is not in check: the king can't go to g8 or g7, and the h7 pawn is blocked. Stalemate.

At depth 1, Stone takes the rook:

```
info depth 1 score cp 1019 nodes 29 nps 29000 time 0 pv g1g5
info depth 2 score cp 507 nodes 214 nps 214000 time 0 pv g1d4 h8g8
bestmove g1d4
```

At depth 2 it plays 1.Qd4+ instead, still winning by about five pawns. Why does depth 1 miss the stalemate? After 1.Qxg5, Black's node is at depth 0, where quiescence takes over, and quiescence looks only at captures when the side to move is not in check. It never asks whether Black has a legal move at all. At depth 2, Black's node is a full node: it generates every legal move, finds none, sees no check, and returns `Draw`. [Lesson 3](03-quiescence.md) explains quiescence and what else it can't see.

## 4. Draws by rule

Every node below the root starts with `enter`, which calls `terminal`, [negamax.go:31-48](https://github.com/SuzerainY/stone-chess-go/blob/97069f01b6adbfd7476208e049c52396ad61cc8f/internal/search/negamax.go#L31-L48):

```go
func (s *Searcher) enter(p *board.Position, ply int) (int, bool) {
	s.nodes++
	s.pv.clear(ply)
	if s.aborting() {
		return Draw, true
	}
	return terminal(p, ply)
}

func terminal(p *board.Position, ply int) (int, bool) {
	if ply == MaxPly {
		return eval.Evaluate(p), true
	}
	if p.IsDraw(ply) {
		return Draw, true
	}
	return 0, false
}
```

`terminal` asks two things:

- **Have we reached `MaxPly`, 128 plies from the root?** Then the search stops and evaluates, so it can never run off the end of its arrays. In practice no line gets that deep, but the limit must exist.
- **Is the position drawn by rule?** That is `IsDraw`, in the board package, [draw.go:12-17](https://github.com/SuzerainY/stone-chess-go/blob/97069f01b6adbfd7476208e049c52396ad61cc8f/internal/board/draw.go#L12-L17):

```go
func (p *Position) IsDraw(ply int) bool {
	if p.halfmove >= FiftyMovePlies {
		return !p.checkmated()
	}
	return p.insufficientMaterial() || p.repetition(ply)
}
```

It checks three rules, in this order.

**The fifty-move rule.** The **halfmove clock** counts the plies since the last capture or pawn move. At `FiftyMovePlies`, which is 100, the game is a draw, unless the side to move is checkmated. Checkmate ends the game at once, so a mate given on the hundredth ply still wins.

**Insufficient material** (`insufficientMaterial`): the two kings alone, the kings and a single knight, or the kings and bishops that all stand on squares of one colour. Two knights against a bare king are *not* a draw here: mate is impossible to force, but it can still happen.

**Repetition** (`repetition`), [draw.go:42-56](https://github.com/SuzerainY/stone-chess-go/blob/97069f01b6adbfd7476208e049c52396ad61cc8f/internal/board/draw.go#L42-L56):

```go
func (p *Position) repetition(ply int) bool {
	reach := min(int(p.halfmove), int(p.history.plies))
	head := uint8(p.history.plies)
	earlier := 0
	for back := pliesToRepeat; back <= reach; back += sameSideStride {
		if p.history.keys[head-uint8(back)] != p.hash {
			continue
		}
		earlier++
		if back < ply || earlier == earlierForThreefold {
			return true
		}
	}
	return false
}
```

To compare positions quickly, each one has a **hash**, or key: a 64-bit number computed from the pieces, the side to move, the castling rights and the en passant square. The same position always gives the same key. The board keeps the keys of the plies played so far, and `repetition` compares the current key with earlier ones:

- `back` is how many plies ago the earlier position stood. It starts at 4, because no position can repeat sooner, and steps by 2, so only positions with the same side to move are compared.
- It reaches back no further than the halfmove clock, because a capture or pawn move can never be undone, so nothing before it can come back.
- If the earlier occurrence lies inside the search tree, `back < ply`, the position is a draw at once. That is a **twofold** repetition.
- If it lies at the root or before it, in the game itself, it is history, and two such occurrences are needed. That is the real **threefold** rule.

A Go detail: the keys are kept in a ring of 256 entries, indexed by a `uint8`. Arithmetic on a `uint8` wraps around at 256, so `head-uint8(back)` always lands inside the ring, with no check needed.

Why is twofold enough inside the tree? If a line returns to a position, the side that wanted to avoid a draw had its chance the first time, and every choice it had then is still there. In a search with no clock, deviating later is no better than deviating now, so the cycle may as well go on for ever: a draw.

### Following a perpetual check by hand

White to move: `5r1k/8/6Q1/8/8/3K4/1p6/q7 w - - 0 1`

```
8  . . . . . r . k
7  . . . . . . . .
6  . . . . . . Q .
5  . . . . . . . .
4  . . . . . . . .
3  . . . K . . . .
2  . p . . . . . .
1  q . . . . . . .
   a b c d e f g h
```

Black has a queen, a rook and a pawn against a queen. White's only hope is perpetual check: 1.Qh6+ Kg8 2.Qg6+ Kh8 3.Qh6+, and so on. Each black king move is the only legal one. `go perft 1` after 1.Qh6+ and after 2.Qg6+ lists exactly one reply.

Count the plies from the root:

| Ply | After | Same position as | `back` | Earlier one is | Draw? |
|---|---|---|---|---|---|
| 1 | 1.Qh6+ | | | | |
| 2 | 1...Kg8 | | | | |
| 3 | 2.Qg6+ | | | | |
| 4 | 2...Kh8 | the root | 4 | the root itself: history | no, needs two |
| 5 | 3.Qh6+ | ply 1 | 4 | inside the tree: 4 < 5 | **yes** |

So a search must reach ply 5 to see this draw, and Stone sees it at depth 5:

```
info depth 4 score cp -752 nodes 877 nps 877000 time 0 pv g6h5 h8g8 h5d5 f8f7
info depth 5 score cp 0 nodes 2774 nps 2774000 time 1 pv g6h6 h8g8 h6g6 g8h8 g6h6
```

At depth 4 White thinks it is lost, and its best move is a queen retreat. At depth 5 it finds the perpetual and scores 0. A test, [TestPerpetualCheckScoresADrawOnceTheRepetitionIsInTheTree](https://github.com/SuzerainY/stone-chess-go/blob/97069f01b6adbfd7476208e049c52396ad61cc8f/internal/search/searcher_test.go#L253), pins exactly this.

### Draw is 0, whoever is ahead

`Draw` is always 0. Stone has no **contempt**, a setting some engines use to score a draw below 0 so that they avoid it. So Stone takes a draw when it thinks it is losing and avoids one when it thinks it is winning, by the same rule. You can see it avoid a threefold repetition in the game history, in section 6.

### The root never asks

`root` doesn't call `enter` or `terminal`, and so never asks `IsDraw`. Even in a position that is already drawn by rule, Stone always returns a legal move, which is what a GUI needs. Each move is then searched as usual, and its own node asks `IsDraw`. In the fifty-move example of section 6, no move is a capture or a pawn move, so none resets the clock, and every move scores as a draw.

## 5. What to ignore for now

| Code | Lesson |
|---|---|
| `s.pv.clear(ply)` in `enter`: starts the best line afresh at this ply | 5 |
| Mate scores in the transposition table, which must be shifted by the ply when stored and read back ([ttrules.go:7-23](https://github.com/SuzerainY/stone-chess-go/blob/97069f01b6adbfd7476208e049c52396ad61cc8f/internal/search/ttrules.go#L7-L23)) | 7 |
| `s.aborting()` in `enter`, which returns `Draw` when time runs out, and moving at once on a proven mate (`settled`, [searcher.go:152-159](https://github.com/SuzerainY/stone-chess-go/blob/97069f01b6adbfd7476208e049c52396ad61cc8f/internal/search/searcher.go#L152-L159)) | 15 |
| `s.nodes++`: counting the nodes | 16 |

## 6. Try it

Build Stone from the repository root, as in [AGENTS.md](../../../AGENTS.md): `go build -o stone ./cmd/stone` (`stone.exe` on Windows), then start `./stone`. Type each command, and `quit` only at the end, because it stops a running search. Type `ucinewgame` before each new `position`: Stone keeps its transposition table and move history from one search to the next, so without it the node counts can differ from those shown. The `nps` and `time` figures depend on the machine.

**A mate in 1, and being mated.**

```
position fen 6k1/5ppp/8/8/8/8/8/R5K1 w - - 0 1
go depth 3
```

```
info depth 1 score mate 1 nodes 20 nps 20000 time 0 pv a1a8
info depth 2 score mate 1 nodes 54 nps 54000 time 0 pv a1a8
info depth 3 score mate 1 nodes 186 nps 186000 time 0 pv a1a8
bestmove a1a8
```

```
position fen k7/8/1K6/8/8/8/8/7R b - - 0 1
go depth 3
```

```
info depth 1 score cp -711 nodes 2 nps 2000 time 0 pv a8b8
info depth 2 score mate -1 nodes 28 nps 28000 time 0 pv a8b8 h1h8
info depth 3 score mate -1 nodes 67 nps 67000 time 0 pv a8b8 h1h8
bestmove a8b8
```

At depth 1, Black sees only that it is a rook down. At depth 2 it sees 2.Rh8#.

**Checkmate and stalemate at the root.** No move to play, so `bestmove 0000`:

```
position fen k6R/8/1K6/8/8/8/8/8 b - - 0 1
go depth 1
```

```
info depth 1 score mate 0 nodes 1 nps 1000 time 0
bestmove 0000
```

```
position fen k7/8/1Q6/8/8/8/8/K7 b - - 0 1
go depth 1
```

```
info depth 1 score cp 0 nodes 1 nps 1000 time 0
bestmove 0000
```

**The fifty-move rule.** With the clock at 99, the mate on the hundredth ply still counts:

```
position fen 6k1/5ppp/8/8/8/8/8/R5K1 w - - 99 80
go depth 2
```

```
info depth 1 score mate 1 nodes 19 nps 19000 time 0 pv a1a8
info depth 2 score mate 1 nodes 37 nps 37000 time 0 pv a1a8
bestmove a1a8
```

With the clock already at 100, a rook up is worth nothing, but the root still plays a move:

```
position fen 4k3/8/8/8/8/8/8/R3K3 w - - 100 80
go depth 2
```

```
info depth 1 score cp 0 nodes 16 nps 16000 time 0 pv e1d1
info depth 2 score cp 0 nodes 32 nps 32000 time 0 pv e1d1
bestmove e1d1
```

**Threefold repetition from the game's history.** White is a queen up, and the queen has shuffled between d4 and d2. After one round, going back to d4 repeats the position only once, so Stone plays it:

```
position fen 4k3/8/8/8/3Q4/8/8/4K3 b - - 0 1 moves e8f8 d4d2 f8e8
go depth 1
```

```
info depth 1 score cp 1073 nodes 33 nps 33000 time 0 pv d2d4
bestmove d2d4
```

After two rounds, d4 would be the third occurrence, a draw, so Stone plays something else:

```
position fen 4k3/8/8/8/3Q4/8/8/4K3 b - - 0 1 moves e8f8 d4d2 f8e8 d2d4 e8f8 d4d2 f8e8
go depth 1
```

```
info depth 1 score cp 1073 nodes 33 nps 33000 time 0 pv d2d5
bestmove d2d5
```

Then the perpetual from section 4, `position fen 5r1k/8/6Q1/8/8/3K4/1p6/q7 w - - 0 1` and `go depth 6`, and the stalemate from section 3 with `go depth 2`.

**Tests.**

```
go test ./internal/search -run "TestMateInCountsMovesFromTheRoot|TestNoLegalMoveScoresMateOrStalemate|TestPerpetualCheckScoresADrawOnceTheRepetitionIsInTheTree|TestSearchAvoidsStalematingWhenWinningFromDepthTwo" -v
```

```
=== RUN   TestNoLegalMoveScoresMateOrStalemate
--- PASS: TestNoLegalMoveScoresMateOrStalemate (0.00s)
=== RUN   TestMateInCountsMovesFromTheRoot
--- PASS: TestMateInCountsMovesFromTheRoot (0.00s)
=== RUN   TestPerpetualCheckScoresADrawOnceTheRepetitionIsInTheTree
--- PASS: TestPerpetualCheckScoresADrawOnceTheRepetitionIsInTheTree (0.00s)
=== RUN   TestSearchAvoidsStalematingWhenWinningFromDepthTwo
--- PASS: TestSearchAvoidsStalematingWhenWinningFromDepthTwo (0.00s)
PASS
```

**Find it in today's code.** Find the function that decides whether a position is drawn by rule, and the constant for the fifty-move rule. Both are in `internal/board`. Is the repetition rule still twofold inside the tree?

## 7. Check your understanding

1. White has two mates: move A mates in 3, and move B mates in 2. What does each score at the root, and what does UCI print for each?
2. In the perpetual above, suppose the root position had already occurred once earlier in the game. At which ply does the search now find the draw, and why?
3. A node at ply 3 has no legal moves. What does Stone return if the side to move is in check, and what if it isn't?

### Answers

1. Black is mated at ply 5 in A and at ply 3 in B. A scores -(-32000 + 5) = 31995, and B scores 31997. UCI prints `mate 3` for A, since (5 + 1) / 2 = 3, and `mate 2` for B. Stone plays B.
2. At ply 4, after 2...Kh8. That position is the root, and now also the earlier one in the game: two occurrences in the history, so it is a threefold repetition. In practice Stone already reports 0 at depth 3, because at depth 3 the last black king move is an escape from check, which quiescence searches ([lesson 3](03-quiescence.md)). You can see it with `position fen 5r1k/8/6Q1/8/8/3K4/1p6/q7 w - - 0 1 moves g6h6 h8g8 h6g6 g8h8` and `go depth 4`.
3. In check, it is checkmate: `mated(3)` = -32000 + 3 = -31997. Not in check, it is stalemate: `Draw`, 0.

**Next:** [lesson 3](03-quiescence.md), quiescence: why the search can't simply stop and evaluate at depth 0.
