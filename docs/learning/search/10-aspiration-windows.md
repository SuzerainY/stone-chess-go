# Lesson 10: Aspiration windows

**The question:** can we guess the score first?

Written at commit `08949bc`. Every code link opens the code as it was at that commit, so the links and the quoted code always agree. The search code is the same as at `97069f0`, where lessons 5 to 8 were written. The search may have changed since: to find a function in today's code, search for its name.

## 1. A bet on the score

[Lesson 9](09-principal-variation-search.md) narrowed the window for every move but the first. The root's own window is still the widest possible, (−`Infinity`, +`Infinity`), and the root's first move passes that window on down its line.

Yet at the root we already have a good guess. Iterative deepening ([lesson 5](05-iterative-deepening-and-the-best-line.md)) has just finished the last depth, and the next depth's score is usually close to it. So search the root with a narrow window around the last score, called an **aspiration window**:

- the **centre** is the last completed depth's score;
- the **half-width** is how far the window reaches on each side, 30 centipawns at first.

A narrower window means more cutoffs, so the search is cheaper, as long as the bet comes off. Three outcomes are possible:

- **The score lands strictly inside the window.** It is exact, as it would have been with the full window, and the depth is done.
- **The score is at or below alpha**, a **fail low**: every root move scored at or below alpha. We only know that the position is worth at most that score. In chess terms, the search has just seen something it hadn't a ply earlier, often a threat.
- **The score is at or above beta**, a **fail high**: some root move reached beta and cut off. The position is worth at least that score: a move has turned out better than expected.

A fail is only a bound, so the depth is searched again with that side of the window **widened**.

Stone's widths are 30, then 120, then fully open. Only the side that failed widens, and always from the same centre.

## 2. A worked example by hand

The last depth scored 10, so the window is (10 − 30, 10 + 30) = (−20, 40).

| Search | Window | Score | What happens |
|---|---|---|---|
| 1 | (−20, 40) | 40 | on the high edge: a fail high. Widen the high side to 10 + 120 = 130 |
| 2 | (−20, 130) | 85 | strictly inside: exact. The depth scores 85 |

Two details matter:

- **A score on the edge is a fail.** A fail-soft search that returns exactly beta has proved only "at least beta". Only a score strictly between alpha and beta is exact.
- **The widening jumps straight to the first width that holds the failing score.** Suppose search 1 had returned −200. Widening the low side to 120 gives an alpha of 10 − 120 = −110, and −200 is still at or below that, so the low side goes straight to fully open: (−`Infinity`, 40).

Each side can widen twice, from 30 to 120 to open, and an open side can't fail, because no score reaches ±`Infinity`. So a depth takes at most five searches: the first, two widenings low and two high. Five needs two fails on each side. On the bench, no depth failed on both sides even once.

Lesson 9's real search from the starting position used exactly section 2's first window. Depth 8 scored 10, so depth 9 was searched with (−20, 40). It scored 19, inside, so no second search was needed.

## 3. The code

`Search` passes the last completed depth's score to `searchDepth`, [searcher.go:95-105](https://github.com/SuzerainY/stone-chess-go/blob/08949bc16b2e7420b505bc2f6b6edf7044fbb32f/internal/search/searcher.go#L95-L105):

```go
	for depth := 1; depth <= min(s.limits.Depth, MaxPly); depth++ {
		s.polling = depth >= firstPolledPly
		score := s.searchDepth(p, depth, result.Score)
		if s.aborted {
			break
		}
		result = s.complete(depth, score)
		if s.settled(p, score) || s.overdue(s.budget.soft/2) {
			break
		}
	}
```

`result.Score` starts at 0, but no window is used before depth 5, so that 0 is never a centre.

The rules are a table of constants, [aspiration.go:5-25](https://github.com/SuzerainY/stone-chess-go/blob/08949bc16b2e7420b505bc2f6b6edf7044fbb32f/internal/search/aspiration.go#L5-L25):

```go
const (
	WindowSteps        = 3
	firstWindowedDepth = 5
	firstHalfWidth     = 30
	secondHalfWidth    = 120
	openHalfWidth      = 2 * Infinity
)

type windowRules struct {
	firstDepth int
	halfWidths [WindowSteps]int
}

var aspirationWindows = windowRules{
	firstDepth: firstWindowedDepth,
	halfWidths: [WindowSteps]int{firstHalfWidth, secondHalfWidth, openHalfWidth},
}

func (r *windowRules) narrows(depth, last int) bool {
	return depth >= r.firstDepth && !isMate(last)
}
```

`narrows` says when a window is used: from `firstWindowedDepth`, 5, and never when the last score is a mate (`isMate`), for either side. Shallow depths cost little, and their scores jump the most: lesson 5's starting position scored 24, 10, 24, 10 at depths 1 to 4. A mate gets the full window so that the search either finds its exact distance or nothing. The package's documentation adds why the first half-width must be more than 20: the side to move gets a tempo bonus of up to 10 centipawns, so when the side to move at the leaves changes from one depth to the next, the score can move by 20 for that alone.

The window itself is `window`, [aspiration.go:27-51](https://github.com/SuzerainY/stone-chess-go/blob/08949bc16b2e7420b505bc2f6b6edf7044fbb32f/internal/search/aspiration.go#L27-L51):

```go
type window struct {
	rules             *windowRules
	centre, low, high int
}

func (w *window) alpha() int {
	return max(w.centre-w.rules.halfWidths[w.low], -Infinity)
}

func (w *window) beta() int {
	return min(w.centre+w.rules.halfWidths[w.high], Infinity)
}

func (w *window) holds(score int) bool {
	return w.alpha() < score && score < w.beta()
}

func (w *window) widen(score int) {
	for score <= w.alpha() {
		w.low++
	}
	for score >= w.beta() {
		w.high++
	}
}
```

`low` and `high` are each side's step in `halfWidths`: 0, 1 or 2. `holds` is strictly inside. `widen` raises only the step of the side that failed, and its loop keeps raising it until the failing score lies inside, which is section 2's jump. The open half-width, `2*Infinity`, is clamped by `max` and `min` to ±`Infinity`.

The searches themselves are `searchDepth` and `searchWindows`, [aspiration.go:53-72](https://github.com/SuzerainY/stone-chess-go/blob/08949bc16b2e7420b505bc2f6b6edf7044fbb32f/internal/search/aspiration.go#L53-L72):

```go
func (s *Searcher) searchDepth(p *board.Position, depth, last int) int {
	if !s.windows.narrows(depth, last) {
		return s.root(p, s.rootMoves.Moves(), depth, -Infinity, Infinity)
	}
	return s.searchWindows(p, depth, &window{rules: s.windows, centre: last})
}

func (s *Searcher) searchWindows(p *board.Position, depth int, w *window) int {
	for {
		score := s.root(p, s.rootMoves.Moves(), depth, w.alpha(), w.beta())
		if s.aborted {
			return score
		}
		if w.holds(score) {
			s.widenings[w.low][w.high]++
			return score
		}
		w.widen(score)
	}
}
```

Three things to read in `searchWindows`:

- **Whether the search was interrupted is asked first.** An interrupted search returns a draw score, which may lie outside the window and look like a fail. Asking first means no fail is ever read from an interrupted search.
- **A fail is not reported.** Only `Search` calls `complete`, after `searchDepth` returns a score that held. So `info` lines never show a bound.
- **`s.widenings[w.low][w.high]`** counts each completed depth by how far each side had to widen, for `searchstats`.

### What survives a fail

Nothing is cleared between the searches of a depth. The transposition table keeps what the failed search learnt, so the next search starts with more knowledge than the first:

- After a **fail high**, the root's table entry holds the move that failed high, so the next search tries it first.
- After a **fail low**, no move beat alpha, so there is no new move to store. The entry keeps its older move: the last completed depth's best, unless another move failed high in between.

A search interrupted while it searches a depth again, by the clock or the stop, keeps the last *completed* depth's move, score and line, even when a fail high had just found a better move. The roadmap's Phase 4 records the choice: playing the better move from an unfinished depth was tried as a time-management change and dropped, and thinking longer when the score drops waits for Phase 5.

### What to ignore for now

| Code | Lesson |
|---|---|
| `s.overdue(s.budget.soft/2)`, `settled` | 15 |
| `Widenings.AtLeast` and `Add`, used by `searchstats` | — |
| How `root` orders its moves | [6](06-move-ordering-captures.md), [7](07-transposition-table.md) |

## 4. Windows in real searches

These come from a one-off trace at commit `08949bc` that printed each root search's window, score and node count. The trace isn't kept in the repository. The scores and node counts of the completed depths are the ones `go depth` prints, so they can be checked (section 6).

**Fails low, seen and unseen.** In the position known as Kiwipete, `r3k2r/p1ppqpb1/bn2pnp1/3PN3/1p2P3/2N2Q1p/PPPBBPPP/R3K2R w KQkq - 0 1`, a favourite for testing move generators, Stone's depth-10 search went like this:

| Depth | Window | Score | Searches' nodes |
|---|---|---|---|
| 5 | (17, 77) | 17: fail low | 4,543 |
| 5 | (−73, 77) | **20** | 1,770 |
| 6 | (−10, 50) | **20** | 5,995 |
| 7 | (−10, 50) | −10: fail low | 23,382 |
| 7 | (−100, 50) | **−17** | 12,970 |
| 8 | (−47, 13) | **−17** | 39,563 |
| 9 | (−47, 13) | −47: fail low | 95,745 |
| 9 | (−137, 13) | **−7**, with a new best move, 1.dxe6 | 75,986 |
| 10 | (−37, 23) | −37: fail low | 196,712 |
| 10 | (−127, 23) | **−68** | 168,282 |

Depths 7 and 10 had to fail: their final scores, −17 and −68, lie outside their first windows. Depths 5 and 9 are a surprise. Their final scores, 20 and −7, lie *inside* the first windows, yet the first searches failed low. That is lesson 9's instability again: the table, the pruning and the reductions make a search with one window see a different tree from a search with another. Each second search started with everything the first had stored, and found a score the first had ruled out.

**A fail high that climbs.** In the first position of the Win at Chess test suite, `2rr3k/pp3pp1/1nnqbN1p/3pN3/2pP4/2P3Q1/PPB4P/R4RK1 w - - 0 1`, White mates in two with 1.Qg6. Stone saw it only at depth 11, exactly the bound the roadmap's mate contract sets for a mate in 2 in its mate suite once reverse futility pruning is on: depth 2N + 7 (lesson 11).

| Depth | Window | Score | Searches' nodes |
|---|---|---|---|
| 10 | (96, 156) | **127** | 10,229 |
| 11 | (97, 157) | 157: fail high | 46,046 |
| 11 | (97, 247) | 247: fail high | 5,022 |
| 11 | (97, +`Infinity`) | **mate in 2** | 738,930 |

The first search failed high with 157, exactly beta. `widen` sees only that failing score, a bound, not the mate behind it, and 157 lies below 127 + 120 = 247, so the high side went up one step, to 247. Then 247 failed again. Only the third search, with the high side open, could report the mate. From depth 12 on, the last score is a mate, so `narrows` gives the full window.

### Do windows pay?

On a single search, not always. In a one-off comparison at the same commit, with windows switched off, the starting position to depth 10, Kiwipete to depth 10 and the Win at Chess position to depth 11 each took *fewer* nodes than with them: 82,251 against 83,929; 479,814 against 628,904; 578,429 against 816,359.

Three positions prove nothing either way. The windows were measured over many positions before they were merged ([#159](https://github.com/SuzerainY/stone-chess-go/pull/159)): over 1,000 positions from games, searched to depth 15, deeper than the searches above, the nodes fell to 0.955 of the old count (geometric mean; 95% interval 0.930 to 0.980). Then an STC SPRT passed. A gain on average leaves room for single positions that lose, as these three did. On the bench, `searchstats` reports how often a window fails:

```
aspiration windows: 233 depths, 16 searched again, 6.87% of those depths, 7 failing low, 9 failing high, 0 both, 3 opened below, 3 opened above
```

"Opened below" counts depths whose low side reached the full width, and "opened above" likewise.

## 5. The chess in it

A fail low at the root is the search's alarm bell: the move it has been planning to play has just been refuted by something it couldn't see a ply earlier. Many engines answer it by thinking longer, and a strong human does the same. Stone doesn't yet; the roadmap leaves it for Phase 5. A fail high is good news, but it is only a bound until the depth completes, and Stone plays only completed depths.

## 6. Try it

Build Stone from the repository root, as in [AGENTS.md](../../../AGENTS.md): `go build -o stone ./cmd/stone` (`stone.exe` on Windows), then start `./stone`. Type each command, and `quit` only at the end. The `nps` and `time` figures depend on the machine.

1. Run the Kiwipete search of section 4:

```
ucinewgame
position fen r3k2r/p1ppqpb1/bn2pnp1/3PN3/1p2P3/2N2Q1p/PPPBBPPP/R3K2R w KQkq - 0 1
go depth 10
```

```
info depth 1 score cp 57 nodes 551 nps 551000 time 0 pv e2a6
info depth 2 score cp 57 nodes 1372 nps 1372000 time 0 pv e2a6 b4c3
info depth 3 score cp 47 nodes 2529 nps 2529000 time 1 pv e2a6 b4c3 d2c3
info depth 4 score cp 47 nodes 3956 nps 1978000 time 2 pv e2a6 b4c3 d2c3 h3g2
info depth 5 score cp 20 nodes 10269 nps 2567250 time 4 pv e2a6 e6d5 c3d5 f6d5 e5d3
info depth 6 score cp 20 nodes 16264 nps 2710666 time 6 pv e2a6 e6d5 c3d5 f6d5 e5d3 h3g2
info depth 7 score cp -17 nodes 52616 nps 2630800 time 20 pv e2a6 b4c3 d2c3 e6d5 e5g4 d5e4 g4f6
info depth 8 score cp -17 nodes 92179 nps 3178586 time 29 pv e2a6 b4c3 d2c3 e6d5 e5g4 d5e4 g4f6 g7f6
info depth 9 score cp -7 nodes 263910 nps 3383461 time 78 pv d5e6 a6e2 c3e2 e7e6 d2f4 b6c4 e5c4 e6c4 e4e5
info depth 10 score cp -68 nodes 628904 nps 3553129 time 177 pv e2a6 e6d5 c3d5 f6d5 e5c4 f7f5 c4b6 a7b6 a6d3 g7b2
bestmove e2a6
```

The fails don't appear, but the node counts match section 4's table: depth 7's two searches, 23,382 and 12,970 nodes, take it from 16,264 to 52,616. Depths 7 and 10 scored outside their first windows, so these lines alone prove that they failed. Nothing in them shows that depths 5 and 9 failed too.

2. Run the Win at Chess position:

```
ucinewgame
position fen 2rr3k/pp3pp1/1nnqbN1p/3pN3/2pP4/2P3Q1/PPB4P/R4RK1 w - - 0 1
go depth 11
```

```
info depth 1 score cp -199 nodes 362 nps 362000 time 0 pv e5c6
info depth 2 score cp -189 nodes 1356 nps 1356000 time 0 pv f6e8 d6f8
info depth 3 score cp 129 nodes 1948 nps 1948000 time 0 pv f6e8 d6e5 d4e5
info depth 4 score cp 129 nodes 2541 nps 2541000 time 1 pv f6e8 d6e5 d4e5 d8e8
info depth 5 score cp 125 nodes 3115 nps 3115000 time 1 pv f6e8 d6e5 d4e5 d8e8 c2f5
info depth 6 score cp 131 nodes 4699 nps 2349500 time 2 pv f6e8 d6e5 d4e5 d8e8 a1d1 h8g8
info depth 7 score cp 126 nodes 7512 nps 2504000 time 3 pv f6e8 d6e5 d4e5 d8e8 c2f5 e6f5 f1f5
info depth 8 score cp 126 nodes 10656 nps 2131200 time 5 pv f6e8 d6e5 d4e5 d8e8 c2f5 h8g8 a1d1 e6f5
info depth 9 score cp 126 nodes 16132 nps 2016500 time 8 pv f6e8 d6e5 d4e5 d8e8 c2f5 h8g8 a1d1 e6f5 f1f5
info depth 10 score cp 127 nodes 26361 nps 1882928 time 14 pv f6e8 d6e5 d4e5 d8e8 c2f5 h8g8 h2h4 b6d7 f5e6 f7e6
info depth 11 score mate 2 nodes 816359 nps 2805357 time 291 pv g3g6 g7f6 g6h7
bestmove g3g6
```

The search to depth 11 took 31 times the nodes of the search to depth 10, and 94% of depth 11's nodes went to its third search.

3. Run the tests:

```
go test ./internal/search -run "TestAFailWidensOnlyItsOwnSideFromTheSameCentre|TestADepthTakesAtMostFiveSearchesWhateverTheScores|TestOnlyDepthsFromFiveAroundAScoreShortOfMateGetAWindow|TestScoresWithWindowsMatchPlainAlphaBetaWithoutPruning|TestADepthThatFailsIsReportedOnceWithItsExactScore|TestANodeLimitInsideASecondSearchKeepsTheLastCompletedDepth" -v
```

```
=== RUN   TestAFailWidensOnlyItsOwnSideFromTheSameCentre
--- PASS: TestAFailWidensOnlyItsOwnSideFromTheSameCentre (0.00s)
=== RUN   TestADepthTakesAtMostFiveSearchesWhateverTheScores
--- PASS: TestADepthTakesAtMostFiveSearchesWhateverTheScores (0.00s)
=== RUN   TestOnlyDepthsFromFiveAroundAScoreShortOfMateGetAWindow
--- PASS: TestOnlyDepthsFromFiveAroundAScoreShortOfMateGetAWindow (0.00s)
=== RUN   TestScoresWithWindowsMatchPlainAlphaBetaWithoutPruning
--- PASS: TestScoresWithWindowsMatchPlainAlphaBetaWithoutPruning (2.39s)
=== RUN   TestANodeLimitInsideASecondSearchKeepsTheLastCompletedDepth
--- PASS: TestANodeLimitInsideASecondSearchKeepsTheLastCompletedDepth (0.39s)
=== RUN   TestADepthThatFailsIsReportedOnceWithItsExactScore
--- PASS: TestADepthThatFailsIsReportedOnceWithItsExactScore (0.01s)
PASS
```

`TestAFailWidensOnlyItsOwnSideFromTheSameCentre`, [aspiration_test.go:27](https://github.com/SuzerainY/stone-chess-go/blob/08949bc16b2e7420b505bc2f6b6edf7044fbb32f/internal/search/aspiration_test.go#L27), is a table of scores and the windows they lead to, worth reading after section 2.

**Find it in today's code.** Find the loop that searches a depth again after a fail. What are the half-widths now, and does a fail still widen only its own side?

## 7. Check your understanding

1. The last depth scored 50, and this is depth 7. What is the first window? The search returns 80. What is the next window? That search returns 300. And the next?
2. Depth 4 scored 35. What window does depth 5 get? And if depth 4 had scored mate in 3?
3. Why is a score exactly equal to alpha a fail, not an exact score?
4. In section 4's Kiwipete table, depth 9 failed low at −47 but then scored −7, inside the first window. Does that mean the first search was wrong?

### Answers

1. (20, 80). 80 is on the high edge, a fail high, so the high side widens to 50 + 120 = 170: (20, 170). 300 is at or above 170, so the high side opens fully: (20, +`Infinity`). The low side never moved.
2. (5, 65), the score ± 30, because depth 5 is the first windowed depth. After a mate score, the full window, (−`Infinity`, +`Infinity`).
3. A fail-soft search that fails low returns its best score, which is at most alpha, and that score is only an upper bound: the position is worth *at most* alpha. An exact score has to lie strictly inside the window.
4. Not wrong for the tree it searched. With its window, its pruning and the table as it stood, every root move scored −47 or below. The second search, with a wider window and a fuller table, searched a different tree and found 1.dxe6. In plain alpha-beta, with no table and nothing pruned, the two could not disagree. This is part of the price of the shortcuts.

**Next:** [lesson 11](11-reverse-futility-pruning.md), the frame and reverse futility pruning: when is a position too good to need searching?
