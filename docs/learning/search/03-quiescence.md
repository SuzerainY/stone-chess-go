# Lesson 3: Quiescence

**The question:** why can't we just evaluate at depth 0?

Written at commit `97069f0`. Every code link opens the code as it was at that commit, so the links and the quoted code always agree. The search may have changed since: to find a function in today's code, search for its name.

## 1. The horizon

A search to depth *d* sees exactly *d* plies ahead. The point where it stops is its **horizon**. In [lesson 1](01-negamax-and-alpha-beta.md), the leaves at the horizon were simply evaluated. That is fine in a calm position, but dangerous in the middle of an exchange.

White to move: `4k3/8/4p3/3p4/8/8/8/3QK3 w - - 0 1`

```
8  . . . . k . . .
7  . . . . . . . .
6  . . . . p . . .
5  . . . p . . . .
4  . . . . . . . .
3  . . . . . . . .
2  . . . . . . . .
1  . . . Q K . . .
   a b c d e f g h
```

To keep the arithmetic easy, this section counts **material only**: pawn 100, queen 900. That is simplified and is not Stone's evaluation, which also counts where the pieces stand. White starts at +700.

Search to depth 1 and just evaluate the leaves:

| White's move | Material after it | Score |
|---|---|---|
| 1.Qd4 | queen against two pawns | +700 |
| 1.Qxd5 | queen against one pawn | **+800** |

So 1.Qxd5 looks best, and White loses the queen to 1...exd5. The search stopped one ply too early and evaluated a position where a capture was hanging in the air. Stopping in the middle of a fight and believing the result is the **horizon effect**.

A deeper search doesn't cure it. Every depth has a last ply, and an exchange can always start there.

## 2. Quiescence: play out the captures

The cure is a second, smaller search at the horizon: the **quiescence search**. Its name means "search until quiet". A **quiet** position is one where nothing is about to be captured. Quiescence looks only at **noisy** moves, the ones that change the material: captures and promotions.

At each quiescence node, the side to move has a choice:

- **Stand pat**: accept the evaluation as it is, as if it would now make a quiet move. The term comes from poker: keep the cards you hold.
- **Or try a capture**, if one scores better.

Standing pat is allowed because no one is forced to capture. A side usually has some quiet move that is at least as good as doing nothing. That is an assumption, and section 5 shows where it fails.

Now the same position, with quiescence at the leaves. After 1.Qxd5 it is Black's turn, at depth 0:

| Step | Node | Stand pat | Captures | Result |
|---|---|---|---|---|
| 1 | Black, after 1.Qxd5 | -800 | 1...exd5 | try it |
| 2 | White, after 1...exd5 | -100 (a pawn down) | none | returns -100 |
| 3 | Black, after 1.Qxd5 | | 1...exd5 scores +100 | best is max(-800, 100) = **+100** |

The root negates it: 1.Qxd5 is worth **-100** to White.

After 1.Qd4, Black stands pat at -700 and has no capture, so 1.Qd4 is worth **+700**. White plays 1.Qd4.

Stone's real evaluation adds position and a small bonus for having the move, so its numbers are close but not the same:

```
position fen 4k3/8/4p3/3p4/8/8/8/3QK3 w - - 0 1
go depth 1
info depth 1 score cp 676 nodes 25 nps 25000 time 0 pv d1d4
```

From Black's side after 1.Qxd5, a depth-1 search finds 1...exd5 worth +171 to Black. That is the same calculation, seen one ply up:

```
position fen 4k3/8/4p3/3p4/8/8/8/3QK3 w - - 0 1 moves d1d5
go depth 1
info depth 1 score cp 171 nodes 6 nps 6000 time 0 pv e6d5
```

### Standing pat with a window

Quiescence uses alpha and beta like any other node:

- If the stand-pat score is already at least beta, the node returns at once, without generating a move. The opponent won't allow even the position as it stands.
- Otherwise the stand-pat score raises alpha. A capture must beat doing nothing before it counts.

## 3. In check, you can't stand pat

A side in check can't "do nothing": it must get out of check, and maybe it can't. So in check, quiescence has no stand pat and searches *every* legal move, quiet ones included. Those moves are **evasions**. If there are none, the side is checkmated.

Black to move: `r3k3/2N5/8/8/8/8/8/4K3 b - - 0 1`

```
8  r . . . k . . .
7  . . N . . . . .
6  . . . . . . . .
5  . . . . . . . .
4  . . . . . . . .
3  . . . . . . . .
2  . . . . . . . .
1  . . . . K . . .
   a b c d e f g h
```

Black is a rook against a knight, so standing pat would look good for Black. But the knight checks the king and forks the rook. Every evasion is a king move, then White takes on a8. King and knight against a bare king is a draw by insufficient material ([lesson 2](02-mate-stalemate-and-draws.md)):

```
position fen r3k3/2N5/8/8/8/8/8/4K3 b - - 0 1
go depth 1
info depth 1 score cp 0 nodes 11 nps 11000 time 0 pv e8d7
```

Because evasions are searched, quiescence also finds mates. A mate in *N* moves can be found from depth 2*N* − 1: the mating move is the last ply of the main search, and the mated side's node, at depth 0, is a quiescence node that looks for an escape and finds none.

## 4. The code

At depth 0, `negamax` hands over to `quiesce`, [negamax.go:10-12](https://github.com/SuzerainY/stone-chess-go/blob/97069f01b6adbfd7476208e049c52396ad61cc8f/internal/search/negamax.go#L10-L12):

```go
	if depth == 0 {
		return s.quiesce(p, ply, alpha, beta)
	}
```

`quiesce` itself, [quiesce.go:9-17](https://github.com/SuzerainY/stone-chess-go/blob/97069f01b6adbfd7476208e049c52396ad61cc8f/internal/search/quiesce.go#L9-L17):

```go
func (s *Searcher) quiesce(p *board.Position, ply, alpha, beta int) int {
	if score, done := s.enter(p, ply); done {
		return score
	}
	if p.InCheck() {
		return s.evasions(p, ply, alpha, beta)
	}
	return s.captures(p, ply, alpha, beta)
}
```

It starts with `enter`, so a quiescence node also obeys the ply limit and the draw rules of lesson 2. Then it splits: in check, `evasions`; otherwise, `captures`.

`evasions`, [quiesce.go:19-25](https://github.com/SuzerainY/stone-chess-go/blob/97069f01b6adbfd7476208e049c52396ad61cc8f/internal/search/quiesce.go#L19-L25):

```go
func (s *Searcher) evasions(p *board.Position, ply, alpha, beta int) int {
	p.GenerateLegal(&s.generated)
	if s.generated.Len() == 0 {
		return mated(ply)
	}
	return s.quiesceMoves(p, ply, alpha, beta, -Infinity, s.generated.Moves())
}
```

It generates every legal move. With none, the side is mated. Otherwise the best score starts at `-Infinity`: there is no stand pat.

`captures`, [quiesce.go:27-34](https://github.com/SuzerainY/stone-chess-go/blob/97069f01b6adbfd7476208e049c52396ad61cc8f/internal/search/quiesce.go#L27-L34):

```go
func (s *Searcher) captures(p *board.Position, ply, alpha, beta int) int {
	standPat := eval.Evaluate(p)
	if standPat >= beta {
		return standPat
	}
	p.GenerateNoisy(&s.generated)
	return s.quiesceMoves(p, ply, max(alpha, standPat), beta, standPat, withoutLosingCaptures(p, s.generated.Moves()))
}
```

Line by line:

- `standPat` is the evaluation, from the side to move's view.
- `standPat >= beta`: return at once.
- `GenerateNoisy` lists the captures, en passant included, and the promotions to a queen, in [movegen.go:75-85](https://github.com/SuzerainY/stone-chess-go/blob/97069f01b6adbfd7476208e049c52396ad61cc8f/internal/board/movegen.go#L75-L85). Underpromotions are left out: a knight, rook or bishop instead of a queen matters only in rare cases, such as a knight's check or avoiding stalemate, and the main search still tries them.
- `max(alpha, standPat)` is the raised alpha, and `standPat` is passed again as the starting best score.
- `withoutLosingCaptures` drops captures that lose material, [quiesce.go:36-44](https://github.com/SuzerainY/stone-chess-go/blob/97069f01b6adbfd7476208e049c52396ad61cc8f/internal/search/quiesce.go#L36-L44):

```go
func withoutLosingCaptures(p *board.Position, moves []chess.Move) []chess.Move {
	kept := moves[:0]
	for _, m := range moves {
		if m.Kind() == chess.Promotion || see(p, m, 0) {
			kept = append(kept, m)
		}
	}
	return kept
}
```

`see(p, m, 0)` asks whether the capture at least breaks even if both sides keep capturing on that square. [Lesson 4](04-static-exchange-evaluation.md) opens that black box. Promotions are always kept. According to the package notes, [doc.go:26-32](https://github.com/SuzerainY/stone-chess-go/blob/97069f01b6adbfd7476208e049c52396ad61cc8f/internal/search/doc.go#L26-L32), this filter cut the share of the bench's nodes spent beyond the horizon from 52% to 25% when it was added. That figure was measured then and can't be reproduced from today's code alone.

Finally, the loop, `quiesceMoves`, [quiesce.go:46-65](https://github.com/SuzerainY/stone-chess-go/blob/97069f01b6adbfd7476208e049c52396ad61cc8f/internal/search/quiesce.go#L46-L65):

```go
func (s *Searcher) quiesceMoves(p *board.Position, ply, alpha, beta, best int, moves []chess.Move) int {
	order := &s.frames[ply].order
	quiet := s.quietOrderAt(p, ply)
	order.fill(p, moves, noMove, noMove, &quiet)
	for i := range order.count {
		m := order.next(i)
		u := p.Make(m)
		score := -s.quiesce(p, ply+1, -beta, -alpha)
		p.Unmake(m, u)
		if s.aborted {
			return Draw
		}
		best = max(best, score)
		alpha = max(alpha, score)
		if alpha >= beta {
			break
		}
	}
	return best
}
```

Compare it with plain alpha-beta in lesson 1. It is the same skeleton: make, negate, unmake, keep the best, raise alpha, stop at beta. The differences:

- There is no depth. Quiescence goes on until no capture is left that is worth trying.
- `best` starts at the stand-pat score, or at `-Infinity` in check.
- Its own child is `quiesce`, never `negamax`.

Does it always end? Every capture removes a piece, and every promotion uses up a pawn, so the captures run out. A check evasion can be a quiet move, and it is followed by the other side's captures only, unless the evasion gives check in turn. A series of such cross-checks can't go on for ever either: it repeats a position, a draw by the rules of lesson 2, or reaches `MaxPly`, which stops everything at 128 plies.

### What to ignore for now

| Code | Lesson |
|---|---|
| `order.fill`, `order.next`: orders the moves, best capture first ([order.go](https://github.com/SuzerainY/stone-chess-go/blob/97069f01b6adbfd7476208e049c52396ad61cc8f/internal/search/order.go)) | 6 |
| `s.quietOrderAt`: ranks the quiet evasions ([history.go](https://github.com/SuzerainY/stone-chess-go/blob/97069f01b6adbfd7476208e049c52396ad61cc8f/internal/search/history.go)) | 8 |
| `s.aborted`: time ran out | 15 |

Quiescence never reads or writes the transposition table (lesson 7), and its cutoffs teach the move ordering nothing.

## 5. What quiescence can't see

Quiescence pushes the horizon back only for captures and checks. Everything quiet is still invisible to it:

- **Stalemate.** Not in check, it never asks whether a move exists at all. That is why depth 1 fell for the stalemate in [lesson 2](02-mate-stalemate-and-draws.md).
- **Quiet checks.** Quiescence answers checks but never gives a quiet one. A long series of checks beyond the horizon, such as a perpetual against an extra queen, is seen late. The roadmap's Phase 4 records a check extension that was tried and didn't pass its test.
- **Quiet threats:** forks, pins and mating nets that start with a quiet move.

### A fork beyond the horizon

White to move: `8/5pkp/6p1/4p3/1n6/5N2/5PPP/R3K3 w - - 0 1`

```
8  . . . . . . . .
7  . . . . . p k p
6  . . . . . . p .
5  . . . . p . . .
4  . n . . . . . .
3  . . . . . N . .
2  . . . . . P P P
1  R . . . K . . .
   a b c d e f g h
```

1.Nxe5 wins a pawn. But then 1...Nc2+ forks the king and the rook, and 2...Nxa1 wins the rook back.

```
info depth 1 score cp 525 nodes 25 nps 25000 time 0 pv f3e5
info depth 2 score cp 394 nodes 357 nps 357000 time 0 pv a1a7 e5e4
info depth 3 score cp 397 nodes 701 nps 701000 time 0 pv a1a7 e5e4 f3d4
bestmove a1a7
```

- **At depth 1**, Black's reply to 1.Nxe5 is a quiescence node. 1...Nc2+ is a quiet move, so it isn't searched, and Stone happily takes the pawn.
- **At depth 2**, Black's reply is a full node, so 1...Nc2+ is searched. After it, White is in check, so its node searches the evasions, and Black's 2...Nxa1 is a capture: all of it within quiescence. Stone plays 1.Ra7 instead, which takes the rook off a1, out of the fork, and attacks the f7 pawn.

From a player's point of view, this is the price of the design: quiescence settles the material, and depth settles the tactics. Engines are strong at tactics because they search deep, not because quiescence sees them.

## 6. Try it

Build Stone from the repository root, as in [AGENTS.md](../../../AGENTS.md): `go build -o stone ./cmd/stone` (`stone.exe` on Windows), then start `./stone`. Type each command, and `quit` only at the end. Type `ucinewgame` before each new `position`: Stone keeps its transposition table and move history from one search to the next, so without it the node counts can differ from those shown. The `nps` and `time` figures depend on the machine.

Run the three positions above: the defended pawn with `go depth 1`, the knight fork with check with `go depth 1`, and the fork beyond the horizon with `go depth 3`. The outputs are shown in each section. Then play the fork out and watch quiescence finish it:

```
position fen 8/5pkp/6p1/4p3/1n6/5N2/5PPP/R3K3 w - - 0 1 moves f3e5
go depth 2
```

```
info depth 1 score cp -49 nodes 36 nps 36000 time 0 pv b4c2
info depth 2 score cp -49 nodes 64 nps 64000 time 0 pv b4c2 e1d2
bestmove b4c2
```

Black's -49 means that once the rook is won back, White is only half a pawn up.

The tests for quiescence:

```
go test ./internal/search -run "TestQuiescence|TestDepthZeroEntersQuiescence" -v
```

```
=== RUN   TestQuiescenceCutoffsAreNotCounted
--- PASS: TestQuiescenceCutoffsAreNotCounted (0.00s)
=== RUN   TestDepthZeroEntersQuiescence
--- PASS: TestDepthZeroEntersQuiescence (0.00s)
=== RUN   TestQuiescenceStandsPatWhenNoCaptureHelps
--- PASS: TestQuiescenceStandsPatWhenNoCaptureHelps (0.00s)
=== RUN   TestQuiescenceSearchesEveryEvasionWithoutStandingPat
--- PASS: TestQuiescenceSearchesEveryEvasionWithoutStandingPat (0.00s)
=== RUN   TestQuiescenceScoresCheckmate
--- PASS: TestQuiescenceScoresCheckmate (0.00s)
=== RUN   TestQuiescenceScoresInsufficientMaterialAsADraw
--- PASS: TestQuiescenceScoresInsufficientMaterialAsADraw (0.00s)
=== RUN   TestQuiescenceEvaluatesAtThePlyLimit
--- PASS: TestQuiescenceEvaluatesAtThePlyLimit (0.00s)
=== RUN   TestQuiescenceSkipsCapturesThatLoseTheExchange
--- PASS: TestQuiescenceSkipsCapturesThatLoseTheExchange (0.00s)
=== RUN   TestQuiescenceSearchesEvasionsThatLoseTheExchange
--- PASS: TestQuiescenceSearchesEvasionsThatLoseTheExchange (0.00s)
=== RUN   TestQuiescenceSearchesPromotionsThatLoseTheExchange
--- PASS: TestQuiescenceSearchesPromotionsThatLoseTheExchange (0.00s)
=== RUN   TestQuiescenceSeesThePawnRecaptureAtDepthOne
--- PASS: TestQuiescenceSeesThePawnRecaptureAtDepthOne (0.00s)
PASS
```

Read [TestQuiescenceStandsPatWhenNoCaptureHelps](https://github.com/SuzerainY/stone-chess-go/blob/97069f01b6adbfd7476208e049c52396ad61cc8f/internal/search/quiesce_test.go#L16): it is section 2's position, checked against the stand pat.

**Find it in today's code.** Find the move generator that quiescence uses, in `internal/board`. Which promotions does it generate, and does it generate checks?

## 7. Check your understanding

1. Use section 2's material-only numbers. Suppose White has already searched 1.Qd4 and secured +700, and now tries the quiet 1.Ke2. Material is unchanged. What window does Black's quiescence node get, and what does it do?
2. Why may a side stand pat when it is not in check, but not when it is?
3. In the fork position, why does a depth-1 search miss 1...Nc2+, while a depth-2 search sees the whole line, through 2...Nxa1?

### Answers

1. White's alpha is 700, so Black's window is (-∞, -700). Black's stand-pat score is -700, which is already at least beta. The node returns -700 at once, without generating a move, and 1.Ke2 is worth 700 to White: no better than 1.Qd4.
2. Out of check, a side is never forced to capture, and some quiet move is usually at least as good as the current position, so the evaluation is a fair floor. In check, it must answer the check, and every answer might be bad, or there might be none. The evaluation is no floor at all.
3. At depth 1, Black's reply is in quiescence, which only tries captures when not in check, and 1...Nc2+ is quiet. At depth 2, Black's reply is a full node and tries every move. After 1...Nc2+, White is in check, so its quiescence node searches every evasion. Then 2...Nxa1 is a capture, which quiescence searches too.

**Next:** [lesson 4](04-static-exchange-evaluation.md), static exchange evaluation: how Stone decides, without searching, whether a capture loses material.
