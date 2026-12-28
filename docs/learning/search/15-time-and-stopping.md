# Lesson 15: Time and stopping

**The question:** when do we stop thinking?

Written at commit `08949bc`. Every code link opens the code as it was at that commit, so the links and the quoted code always agree. The search may have changed since: to find a function in today's code, search for its name.

## 1. Four ways to end a search

Every lesson so far searched to a depth we chose. In a game nobody chooses the depth: the clock does. Stone's search can end in four ways:

- **A depth limit:** `go depth 12` stops after depth 12.
- **A node limit:** `go nodes 5000000` stops at exactly that many nodes. A **node** is one position the search enters.
- **A time limit:** `go wtime 60000 btime 60000 winc 600 binc 600` gives each side's clock and **increment**, the time added after each move, in milliseconds. Stone works out how long to think.
- **A `stop` command** from the GUI or the bot.

Three time terms come up again and again:

- The **soft limit** is a target. After each completed depth, Stone asks whether it has time for another.
- The **hard limit** is a wall. If it passes in the middle of a depth, that depth is abandoned.
- **Move Overhead** is time Stone keeps back for everything outside its own search: the bot's network lag, the GUI's reaction. It is a UCI option, 100 ms by default.

The `uci` package reads the `go` command and picks a **time mode**, `mode` in [golimits.go:92-105](https://github.com/SuzerainY/stone-chess-go/blob/08949bc16b2e7420b505bc2f6b6edf7044fbb32f/internal/uci/golimits.go#L92-L105):

```go
func (f *goFields) mode(side chess.Color) search.TimeMode {
	switch {
	case f.inf:
		return search.Untimed
	case f.moveTimeGiven:
		return search.MoveTime
	case f.clockGiven && f.increment[side] > 0 && f.movesToGo <= 0:
		return search.Increment
	case f.clockGiven:
		return search.Clock
	default:
		return search.Untimed
	}
}
```

- **MoveTime**: `go movetime 1000`, think for one second.
- **Increment**: a clock with an increment for the side to move, and no `movestogo`.
- **Clock**: every other clock, such as `go wtime 60000 btime 60000`, or a clock with `movestogo`, the number of moves before the next time control.
- **Untimed**: `go depth`, `go nodes` and `go infinite`. An untimed search never reads the clock.

The time counts from the moment `go` arrives, read before anything else is done ([searching.go:25](https://github.com/SuzerainY/stone-chess-go/blob/08949bc16b2e7420b505bc2f6b6edf7044fbb32f/internal/uci/searching.go#L25)), so the time Stone spends parsing is part of its budget.

## 2. A budget by hand

Take a game at one minute and 0.6 seconds a move, at the start, with the default 100 ms Move Overhead: `go wtime 60000 btime 60000 winc 600 binc 600`.

**How many moves are left?** Stone doesn't know, so it guesses from the material. The **phase** counts the pieces: 1 for a knight or bishop, 2 for a rook, 4 for a queen, 24 at the start. The guess runs from 50 moves at the start to 30 with only kings and pawns:

moves left = 30 + 20 × phase / 24 = 30 + 20 × 24 / 24 = **50**

**An even share** of the clock, after the overhead: (60,000 − 100) / 50 = **1,198 ms**.

**The soft limit.** The Clock mode's soft limit is the share, less the overhead, plus three quarters of the increment. Stone works it out here too, because the hard limit below is built from it. The Increment mode spends more freely, multiplying the share by 1.5 first:

| | Clock | Increment |
|---|---|---|
| Share | 1,198 | 1.5 × 1,198 = 1,797 |
| Less the overhead | 1,098 | 1,697 |
| Plus 3/4 of the 600 ms increment | 1,548 | **2,147** |

**The hard limit** is the Clock mode's: three times its soft limit, but never more than two fifths of the clock:

hard = min(3 × 1,548, (60,000 − 100) × 2/5) = min(4,644, 23,960) = **4,644 ms**

The soft limit is also capped at the hard limit, which matters only on a nearly empty clock.

**When does Stone stop deepening?** It starts a new depth only while less than half the soft limit has passed: **1,073 ms** here.

Without an increment, `go wtime 60000 btime 60000` gives a soft limit of 1,098 ms and a hard limit of 3,294 ms: one row of the test `TestClockBudgetsFollowTheRoadmapFormula`, [timecontrol_test.go:138](https://github.com/SuzerainY/stone-chess-go/blob/08949bc16b2e7420b505bc2f6b6edf7044fbb32f/internal/search/timecontrol_test.go#L138).

## 3. The budget in the code

The formulas are [timecontrol.go:43-92](https://github.com/SuzerainY/stone-chess-go/blob/08949bc16b2e7420b505bc2f6b6edf7044fbb32f/internal/search/timecontrol.go#L43-L92):

```go
var budgets = [numTimeModes]func(*TimeControl, int) budget{
	Untimed:   untimedBudget,
	Clock:     clockBudget,
	Increment: incrementBudget,
	MoveTime:  moveTimeBudget,
}

func (tc *TimeControl) budget(phase int) budget {
	return budgets[tc.Mode](tc, phase)
}

func untimedBudget(*TimeControl, int) budget {
	return budget{soft: NoTimeLimit, hard: NoTimeLimit}
}

func moveTimeBudget(tc *TimeControl, _ int) budget {
	limit := afterOverhead(tc.MoveTime, tc.Overhead)
	return budget{soft: limit, hard: limit, timed: true}
}

func clockBudget(tc *TimeControl, phase int) budget {
	soft := tc.softLimit(tc.evenShare(phase))
	hard := min(min(soft, NoTimeLimit/3)*3, afterOverhead(tc.Left, tc.Overhead)/5*2)
	return budget{soft: min(soft, hard), hard: hard, timed: true}
}

func incrementBudget(tc *TimeControl, phase int) budget {
	b, share := clockBudget(tc, phase), tc.evenShare(phase)
	b.soft = min(tc.softLimit(share+share/2), b.hard)
	return b
}

func (tc *TimeControl) evenShare(phase int) time.Duration {
	return afterOverhead(tc.Left, tc.Overhead) / time.Duration(movesLeft(tc.MovesToGo, phase))
}

func (tc *TimeControl) softLimit(share time.Duration) time.Duration {
	return max(saturatingAdd(share-tc.Overhead, tc.Increment-tc.Increment/4), minimumTime)
}

func afterOverhead(t, overhead time.Duration) time.Duration {
	return max(t-overhead, minimumTime)
}

func movesLeft(movesToGo, phase int) int {
	if movesToGo > 0 {
		return min(movesToGo, maxMovesToGo)
	}
	return fewMovesLeft + (manyMovesLeft-fewMovesLeft)*phase/eval.MaxPhase
}
```

- `budgets` is a table indexed by the time mode, not a `switch`: each mode's function sits at its own index.
- `evenShare` and `movesLeft` give the share. `movesToGo`, when the GUI sends it, replaces the guess, capped at 50.
- `softLimit` takes the overhead from every move's share, adds three quarters of the increment, and never gives less than 1 ms, so even an empty clock gets a move.
- `clockBudget` sets the hard limit and caps the soft one. `incrementBudget` keeps that hard limit and only raises the soft one, so a game that hits the hard limit on every move is no closer to losing on time.
- `afterOverhead` and `saturatingAdd` keep the arithmetic sane: a clock below the overhead still leaves 1 ms, and a huge clock can't overflow.

## 4. Where the search checks the time

The budget is set once, when the search starts. `Search`, [searcher.go:86-108](https://github.com/SuzerainY/stone-chess-go/blob/08949bc16b2e7420b505bc2f6b6edf7044fbb32f/internal/search/searcher.go#L86-L108), is lesson 5's iterative deepening loop with its stopping rules in place:

```go
func (s *Searcher) Search(p *board.Position, limits *Limits) Result {
	s.limits, s.nodes, s.aborted, s.previous.length = *limits, 0, false, 0
	s.cutoffs, s.researches, s.reduced, s.prunings = Cutoffs{}, Researches{}, Reductions{}, Prunings{}
	s.widenings = Widenings{}
	s.clearKillers()
	s.budget = s.limits.Time.budget(eval.Phase(p))
	s.tt.advance()
	p.GenerateLegal(&s.rootMoves)
	var result Result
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
	result.Nodes = s.nodes
	return result
}
```

The time is checked in two places.

**Between depths**, after `complete` has reported a finished depth, the loop stops if the search is `settled` or if half the soft limit has passed. Why half? A new depth usually costs about as much as all the depths before it together; on the bench positions, depth 9 costs about 1.2 times everything before it, and depths 10 to 12 about 0.8 times each (roadmap, Phase 4). A depth started just before half the soft limit therefore tends to finish near the soft limit, not far beyond it.

**Inside a depth**, every node starts with `aborting`, in `enter` ([negamax.go:31-38](https://github.com/SuzerainY/stone-chess-go/blob/08949bc16b2e7420b505bc2f6b6edf7044fbb32f/internal/search/negamax.go#L31-L38)) and in `root`. It and its helpers are [searcher.go:137-171](https://github.com/SuzerainY/stone-chess-go/blob/08949bc16b2e7420b505bc2f6b6edf7044fbb32f/internal/search/searcher.go#L137-L171):

```go
func (s *Searcher) aborting() bool {
	if s.polling && (s.nodes >= s.limits.Nodes || s.nodes&pollMask == 0 && s.interrupted()) {
		s.aborted = true
	}
	return s.aborted
}

func (s *Searcher) interrupted() bool {
	return s.stop.Load() || s.overdue(s.budget.hard)
}

func (s *Searcher) overdue(limit time.Duration) bool {
	return s.budget.timed && s.now().Sub(s.limits.Time.Start) >= limit
}

func (s *Searcher) settled(p *board.Position, score int) bool {
	return s.budget.timed && (s.rootMoves.Len() <= 1 || s.provenMate(p, score))
}

func (s *Searcher) provenMate(p *board.Position, score int) bool {
	line := s.pv.line()
	return score >= MateBound && len(line) == Mate-score && s.endsInMate(p, line)
}

func (s *Searcher) endsInMate(p *board.Position, line []chess.Move) bool {
	for i, m := range line {
		s.undo[i] = p.Make(m)
	}
	p.GenerateLegal(&s.generated)
	mated := s.generated.Len() == 0 && p.InCheck()
	for i, m := range slices.Backward(line) {
		p.Unmake(m, s.undo[i])
	}
	return mated
}
```

- `aborting` checks the node limit at every node, so a node limit is exact.
- It checks `interrupted`, the `stop` request and the hard limit, only every 1,024 nodes: `s.nodes&pollMask == 0`, with `pollMask` = 1023 ([searcher.go:13-16](https://github.com/SuzerainY/stone-chess-go/blob/08949bc16b2e7420b505bc2f6b6edf7044fbb32f/internal/search/searcher.go#L13-L16)). At the bench's speed, about 3 million nodes a second on the machine this lesson was written on, 1,024 nodes take about a third of a millisecond.
- None of this happens at depth 1: `polling` is false until depth 2 (`firstPolledPly`). Depth 1 always completes, so there is always a move to play.
- `overdue` returns false at once in an untimed search, before reading the clock.

**An abandoned depth is thrown away.** Once `s.aborted` is set, every function on the way back up returns at once with a score that means nothing, `Draw`: `enter` returns `Draw, true`, the move loop returns `Draw, noMove` ([negamax.go:92-94](https://github.com/SuzerainY/stone-chess-go/blob/08949bc16b2e7420b505bc2f6b6edf7044fbb32f/internal/search/negamax.go#L92-L94)), and the null move of lesson 12 returns `Draw, true`. `remember` stores nothing in the table once the search is aborted ([negamax.go:71-75](https://github.com/SuzerainY/stone-chess-go/blob/08949bc16b2e7420b505bc2f6b6edf7044fbb32f/internal/search/negamax.go#L71-L75)), and `Search` breaks out of its loop before `complete`, so the move played is the last completed depth's.

## 5. Moving at once: `settled`

In a timed search, two things end the search after any completed depth, whatever the clock:

- **One legal move** (or none): there is nothing to decide, so thinking is wasted.
- **A proven mate for the side to move.** `provenMate` accepts a mate score only if the principal variation is exactly as long as the score says, and playing it out on the board ends in checkmate (`endsInMate`). From lesson 7 on, table cutoffs and pruning make mate scores less exact, so Stone trusts only a mate it can show.

Being mated never ends a search early: a longer search may find a longer defence, and the opponent may not find the mate.

An untimed search ignores both: `go depth 5` searches five depths even with one legal move, because whoever asked for depth 5 wants depth 5.

**Since then (2026-12-27, [#289](https://github.com/SuzerainY/stone-chess-go/pull/289)):** a proven mate no longer always ends a timed search at once. A mate in 1 still does, since nothing is shorter. A proven mate in N ends the search only once depth 2N + 7 has completed: 2N + L + 1, the mate contract of lesson 11, with L = 6 ([`settled`, `noShorterMateHides` and `mateExactDepth`, searcher.go:163-174](https://github.com/SuzerainY/stone-chess-go/blob/e500d02c457b1775745c243c81950d3148619b0c/internal/search/searcher.go#L163-L174)). Before that depth, the clock rules of section 4 decide as in any other position, so a short clock can still end the search sooner, and Stone then plays the mate it has.

The reason is that pruning can hide a short mate for a depth while a longer one is already proven. In the mate suite, with the network evaluation then being built on a branch, a king-and-queen ending proved a mate in 5 at depth 8 and found the mate in 3 only at depth 9; a king-and-rook ending proved a mate in 4 at depth 6 and found the mate in 3 at depth 7. The old rule stopped at the first proof and played the longer mate. With main's own evaluation no row changed its move or score, only its stop depth.

A longer mate still wins, so why does it matter? Every move starts a new search. If pruning hides the shortest mate again and Stone picks another long one, the distance to mate need not fall, and Stone can stay "winning" without getting closer until the fifty-move rule or a repetition draws the game. Playing the shortest mate makes the distance fall by at least one every move, and near the fifty-move limit a longer mate can land past it while the shortest lands in time. Waiting costs little: in #289's tests, the mate in 2 of Try it item 3 below stops at depth 11 within 60,000 nodes, and a test checks that waiting never costs a mate that lands exactly on the fifty-move limit.

## 6. What the clock rules cost and won

The numbers in `timecontrol.go` were measured, in Phase 4 of the roadmap:

- **Stone left much of its clock unused.** Before the change, the median game at 8+0.08 ended with 70% of the base time still on Stone's clock.
- **1.5 shares with an increment** was chosen by replaying Stone's moves in 500 gauntlet games: the largest of 1.25, 1.5 and 1.75 that still left the slowest tenth of replayed games at least 10% of the base clock at 75+0.6, 40+0.4 and 3+2. It scored +47.42 ± 23.33 nElo over 852 games in its STC.
- **No floor without an increment.** A rule meant to keep Stone from playing at 1 ms on a low clock scored −13.84 ± 15.23 nElo over 2,000 games at 10+0, and isn't in the engine.
- **The better move of an unfinished depth isn't played.** In 1,000 positions cut at a random node count, it differed from the last completed depth's move only 18 times: too rarely for our tests to show a gain.

Two tests play whole games at the hard limit on every move, on an arithmetic clock:

- `TestZeroIncrementClockLastsALongEndgameAtTheHardLimitEveryMove`, [timecontrol_test.go:81-88](https://github.com/SuzerainY/stone-chess-go/blob/08949bc16b2e7420b505bc2f6b6edf7044fbb32f/internal/search/timecontrol_test.go#L81-L88): 3+0 with Lichess's lag modelled as 150 or 400 ms a move and a 300 ms overhead must last 90 moves.
- `TestIncrementClocksNeverFlagAtTheHardLimitEveryMove`, [timecontrol_test.go:90-109](https://github.com/SuzerainY/stone-chess-go/blob/08949bc16b2e7420b505bc2f6b6edf7044fbb32f/internal/search/timecontrol_test.go#L90-L109): six time controls, from 8+0.08 to 10+5, must last 200 moves, with at least one second on the clock after every increment.

The search tests drive time without waiting for it. `searcherOnClock`, [searcher_test.go:351-356](https://github.com/SuzerainY/stone-chess-go/blob/08949bc16b2e7420b505bc2f6b6edf7044fbb32f/internal/search/searcher_test.go#L351-L356), gives the searcher a clock that reads the number of nodes searched, one microsecond each, so a test such as `TestHardLimitInterruptsADepthAtItsFirstPoll` can say exactly at which node the hard limit must stop the search.

### What to ignore for now

| Code | Where |
|---|---|
| `s.cutoffs`, `s.researches` and the other counters reset in `Search` | lesson 16 |
| `s.tt.advance()` | lesson 7 |
| `s.clearKillers()` | lesson 8 |
| `ClearStop`, and how `uci` makes sure a `stop` reaches the right search | the `doc.go` of the search and uci packages |

## 7. Try it

Build Stone from the repository root, as in [AGENTS.md](../../../AGENTS.md): `go build -o stone ./cmd/stone` (`stone.exe` on Windows), then start `./stone`. Type each command, and `quit` only at the end.

1. The one-minute game of section 2:

```
ucinewgame
position startpos
go wtime 60000 btime 60000 winc 600 binc 600
```

On the machine this lesson was written on, the end of the output was as follows (the times and nps are from that one run, and yours will differ):

```
info depth 15 score cp 6 nodes 1898405 nps 2755304 time 689 pv e2e4 e7e5 b1c3 b8c6 g1f3 f8d6 f1c4 g8f6
info depth 16 score cp 12 nodes 2225808 nps 2764978 time 805 pv e2e4 e7e5 b1c3 b8c6 g1f3 f8d6 f1c4 g8f6 e1g1 e8g8 d2d4 e5d4 f3d4 c6e5 c4b5 c7c5
info depth 17 score cp 8 nodes 3282713 nps 2758582 time 1190 pv e2e4 e7e5 b1c3 b8c6 g1f3 g8f6 f1c4 f8d6
bestmove e2e4
```

Depth 16 finished at 805 ms, before 1,073 ms, so depth 17 started. It finished at 1,190 ms, after 1,073, so Stone moved. It used 1.19 seconds of a 2.147-second soft limit. On a faster machine it would reach a deeper depth before stopping; on a slower one, a shallower one. The nodes at each depth are the same on every machine: time decides only where the search stops.

2. A fixed time per move. `go movetime 1000` gives both limits 1,000 − 100 = 900 ms, so no depth starts after 450 ms:

```
ucinewgame
position startpos
go movetime 1000
```

On that machine, depth 15 finished at 690 ms and Stone moved, at the same 1,898,405 nodes as above.

3. A proven mate in a timed search, and the same position untimed:

```
ucinewgame
position fen 3k4/8/4K3/8/8/8/8/7R w - - 0 1
go wtime 60000 btime 60000
ucinewgame
position fen 3k4/8/4K3/8/8/8/8/7R w - - 0 1
go depth 5
```

```
info depth 1 score cp 674 nodes 25 nps 25000 time 0 pv h1h7
info depth 2 score cp 682 nodes 69 nps 69000 time 0 pv h1h7 d8e8
info depth 3 score mate 2 nodes 317 nps 317000 time 0 pv h1c1 d8e8 c1c8
bestmove h1c1
info depth 1 score cp 674 nodes 25 nps 25000 time 0 pv h1h7
info depth 2 score cp 682 nodes 69 nps 69000 time 0 pv h1h7 d8e8
info depth 3 score mate 2 nodes 317 nps 317000 time 0 pv h1c1 d8e8 c1c8
info depth 4 score mate 2 nodes 573 nps 573000 time 0 pv h1c1 d8e8 c1c8
info depth 5 score mate 2 nodes 1261 nps 1261000 time 0 pv h1c1 d8e8 c1c8
bestmove h1c1
```

The timed search plays 1.Rc1 as soon as depth 3 shows the mate; the untimed one searches all five depths.

**Since then (2026-12-27, [#289](https://github.com/SuzerainY/stone-chess-go/pull/289)):** on today's code the timed search doesn't stop at depth 3. It keeps the mate and searches on to depth 11 (2 × 2 + 7) before playing 1.Rc1. `TestTimedSearchesMoveAtOnceWhenTheMoveIsDecided` checks that depth for this position under a one-hour move time. At this clock Stone starts no depth after 549 ms, far more than depth 11 needs, so here the timed search goes deeper than `go depth 5`. The output above is from 08949bc.

4. Run the time tests:

```
go test ./internal/search -run "TestClockBudgetsFollowTheRoadmapFormula|TestZeroIncrementClockLastsALongEndgameAtTheHardLimitEveryMove|TestIncrementClocksNeverFlagAtTheHardLimitEveryMove|TestNoNewDepthStartsOnceHalfTheSoftLimitHasPassed|TestHardLimitInterruptsADepthAtItsFirstPoll|TestDepthOneCompletesWhateverTheTimeLimit|TestTimedSearchesMoveAtOnceWhenTheMoveIsDecided|TestBeingMatedDoesNotEndATimedSearch|TestUntimedSearchesNeverReadTheClock"
```

```
ok  	github.com/SuzerainY/stone-chess-go/internal/search	0.478s
```

**Find it in today's code.** Phase 5 of the roadmap plans time that follows the search: a soft limit that shrinks while the best move stays the same from depth to depth, and grows when it changes or the score drops. Find `Search` and `clockBudget`. Is the soft limit still fixed once per search, and is the rule still "no new depth after half the soft limit"?

## 8. Check your understanding

1. At the start, with the default overhead: `go wtime 10000 btime 10000 winc 1000 binc 1000`. Which mode, and what are the soft and hard limits? After how long does Stone stop starting new depths?
2. The same, with `movestogo 50` added. What changes?
3. Why is depth 1 never interrupted, even by `stop`?
4. In a timed search, depth 8 scores Stone as mated in 3. Does Stone move at once?
5. During `go infinite`, the search reaches its maximum depth before any `stop` arrives. When is `bestmove` sent?
6. The hard limit passes in the middle of depth 14, while a new best move has just been found at the root. Which move does Stone play?

### Answers

1. Increment. The share is (10,000 − 100) / 50 = 198 ms. Soft: 1.5 × 198 − 100 + 750 = 947 ms. Hard: the Clock soft limit is 198 − 100 + 750 = 848, so min(3 × 848, 9,900 × 2/5) = min(2,544, 3,960) = 2,544 ms. New depths start only before about 473 ms. (The test table has this row: "1.5 shares and 3/4 of the increment".)
2. With `movestogo`, the mode is Clock, so the soft limit is the even share: 848 ms. The hard limit stays 2,544 ms.
3. `polling` is false at depth 1, so `aborting` never sets `aborted` there. An interrupted depth is thrown away, so without a complete depth 1 there would be no move to play.
4. No. Only a proven mate *for* the side to move settles the search. A longer search may find a longer defence.
5. Only after `stop`. The search has finished, but `uci` holds the `bestmove` until the `stop` arrives.
6. Depth 13's best move. Everything from the abandoned depth 14 is thrown away.

**Next:** [lesson 16](16-how-we-know-it-works.md), how we know it works: how do we check a search that's allowed to be wrong?
