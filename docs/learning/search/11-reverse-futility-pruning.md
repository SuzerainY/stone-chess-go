# Lesson 11: The frame and reverse futility pruning

**The question:** when is a position so good that we needn't search it?

Written at commit `08949bc`. Every code link opens the code as it was at that commit, so the links and the quoted code always agree. The search may have changed since: to find a function in today's code, search for its name.

## 1. From exact to wrong on purpose

Lessons 1 to 10 changed how fast the answer is found, not what it is. With the table and the shortcuts of lessons 11 to 14 switched off, `TestPVSScoresMatchPlainAlphaBetaWithoutPruning` holds Stone to exactly plain alpha-beta's scores, and lesson 10's twin test does the same with aspiration windows.

From here, the search makes **bets**. Each shortcut guesses that some part of the tree can't change the answer, and skips it. When the guess is wrong, the search can miss a move. It is worth it because the time saved buys depth everywhere else, and depth finds more than the shortcuts lose. Each of these four lessons gives a shortcut's bet, a real position where the bet fails, and how the team measured that it pays.

The first shortcut, **reverse futility pruning** (RFP), is the simplest. It needs one number for every node, the static evaluation, so first we look at where that number lives.

## 2. The frame: what a ply remembers

Every ply of the search has a **frame**, a small record kept in the `Searcher`, one per ply, so nothing is allocated during the search. `frame`, `assess` and `staticEval` are in [frame.go:8-29](https://github.com/SuzerainY/stone-chess-go/blob/08949bc16b2e7420b505bc2f6b6edf7044fbb32f/internal/search/frame.go#L8-L29):

```go
const noEval = -Infinity

type frame struct {
	order     moveOrder
	killers   killerPair
	eval      int
	inCheck   bool
	afterNull bool
}

func (s *Searcher) assess(p *board.Position, ply int) {
	f := &s.frames[ply]
	f.inCheck = p.InCheck()
	f.eval = staticEval(p, f.inCheck)
}

func staticEval(p *board.Position, inCheck bool) int {
	if inCheck {
		return noEval
	}
	return eval.Evaluate(p)
}
```

- `order` is the ply's move list, [lesson 6](06-move-ordering-captures.md), and `killers` its killer pair, [lesson 8](08-killers-and-history.md).
- `eval` is the **static evaluation**: the evaluation of the position as it stands, without searching a move.
- `inCheck` says whether the side to move is in check.
- `afterNull` says whether this node was reached by a null move, [lesson 12](12-null-move-and-zugzwang.md).

`assess` fills `inCheck` and `eval` once per node. In check there is no evaluation: `staticEval` gives `noEval`, which is −`Infinity`. Every rule that asks "is the evaluation at least beta?" then gets no, without a test of its own for check.

`negamax` calls `assess` after the table and before the two pruning rules, [negamax.go:9-29](https://github.com/SuzerainY/stone-chess-go/blob/08949bc16b2e7420b505bc2f6b6edf7044fbb32f/internal/search/negamax.go#L9-L29):

```go
func (s *Searcher) negamax(p *board.Position, depth, ply, alpha, beta int, onPrevious bool) int {
	if depth == 0 {
		return s.quiesce(p, ply, alpha, beta)
	}
	if score, done := s.enter(p, ply); done {
		return score
	}
	hit := s.tt.probe(p.Key())
	if score, cut := tableCutoff(p, hit, depth, ply, alpha, beta); cut {
		return score
	}
	s.assess(p, ply)
	if s.reverseFutilityPrunes(p, depth, ply, alpha, beta) {
		s.prunings.ReverseFutility[depth]++
		return beta
	}
	if score, cut := s.nullMove(p, depth, ply, alpha, beta); cut {
		return score
	}
	return s.moves(p, depth, ply, alpha, beta, onPrevious, hit.move())
}
```

This is the order every main-search node follows: depth 0 goes to quiescence; then the node count, the stop and the draw rules (`enter`); the table (lesson 7); the frame; reverse futility pruning; the null move (lesson 12); and only then the moves. A node that the table answers never pays for an evaluation.

## 3. The bet

Suppose a node's window is (alpha, beta), and the static evaluation is already far above beta: the side to move is a rook up and nothing is attacked. The node only has to prove "at least beta". Searching every move to prove it seems wasteful.

**Reverse futility pruning** bets that if the static evaluation, less a margin for the depth left, is still at least beta, then a search would also reach beta, so it returns beta at once. The margin is what the opponent could plausibly win back in the plies left: Stone uses 100 centipawns, a pawn, per ply.

It rests on two assumptions:

- **Having the move is worth something.** The side to move can at least keep what it has, so the static evaluation is roughly a floor. In a pawn ending that can be false: being forced to move can lose, which is **zugzwang** (lesson 12). So RFP is off when the side to move has only its king and pawns.
- **The opponent can't win back more than a pawn a ply.** Close to the leaves, that is usually true. A mating attack is the big exception, as section 5 shows.

A worked example. A zero-window node has beta = 200, and its static evaluation is 450.

| Depth left | Margin | Evaluation − margin | At least beta? | What happens |
|---|---|---|---|---|
| 1 | 100 | 350 | yes | return 200, no move searched |
| 2 | 200 | 250 | yes | return 200 |
| 3 | 300 | 150 | no | search the moves |
| 7 | never | — | no | search the moves |

It is "reverse" futility because classic futility pruning works the other way, at nodes far *below* alpha, skipping moves that can't raise the score enough. Stone tried that too, and it is not in the engine (lesson 17).

## 4. The code

`reverseFutilityPrunes` and its margins are [reversefutility.go:5-34](https://github.com/SuzerainY/stone-chess-go/blob/08949bc16b2e7420b505bc2f6b6edf7044fbb32f/internal/search/reversefutility.go#L5-L34):

```go
const (
	reverseFutilityMaxDepth     = 6
	reverseFutilityMarginPerPly = 100
	neverPrunes                 = 2 * Infinity
)

type futilityMargins [MaxPly + 1]int

var reverseFutilityMargins = newReverseFutilityMargins()

func newReverseFutilityMargins() futilityMargins {
	m := neverPruningMargins()
	for depth := 1; depth <= reverseFutilityMaxDepth; depth++ {
		m[depth] = reverseFutilityMarginPerPly * depth
	}
	return m
}

func neverPruningMargins() futilityMargins {
	var m futilityMargins
	for depth := range m {
		m[depth] = neverPrunes
	}
	return m
}

func (s *Searcher) reverseFutilityPrunes(p *board.Position, depth, ply, alpha, beta int) bool {
	return zeroWindow(alpha, beta) && beta > -MateBound && p.Halfmove() < untrustedHalfmove &&
		s.frames[ply].eval-s.futility[depth] >= beta && hasPieces(p)
}
```

The margins are a table by depth: 100 × depth for depths 1 to 6, and `neverPrunes`, 2 × `Infinity`, everywhere else. No evaluation minus 2 × `Infinity` can reach a beta, so the depth needs no test of its own.

The conditions, in the order the code asks them:

1. **A zero window** (`zeroWindow`): never at a PV node, so never at the root. PV nodes carry the line the search reports.
2. **Beta above −`MateBound`**: when beta is a mated score, the question is whether the side to move escapes a mate, which no static evaluation can answer.
3. **The halfmove clock below 90** (`untrustedHalfmove`, lesson 7): near the fifty-move rule a big evaluation can be a draw.
4. **Evaluation − margin ≥ beta**: the bet itself.
5. **A piece besides king and pawns** (`hasPieces`): the zugzwang guard. It is asked last because it costs the most, so only a node that would otherwise be pruned pays for it.

When all five hold, `negamax` counts the pruning, returns beta, and stores nothing in the table. A pruned node didn't search, so it has no result worth keeping.

### What to ignore for now

| Code | Lesson |
|---|---|
| `nullMove` | [12](12-null-move-and-zugzwang.md) |
| `Prunings.LateMoves`, `Prunings.LosingCaptures` | [14](14-late-move-and-see-pruning.md) |
| `afterNull` | [12](12-null-move-and-zugzwang.md) |

## 5. When the bet fails: a mate in two

The mate suite's row m2-10 is `7k/6pp/4N3/8/1n6/8/8/1B2K2R w K - 0 1`. White is a rook and a bishop up, and mates in two by castling: 1.O-O, and 2.Rf8# follows.

```
8  . . . . . . . k
7  . . . . . . p p
6  . . . . N . . .
5  . . . . . . . .
4  . n . . . . . .
3  . . . . . . . .
2  . . . . . . . .
1  . B . . K . . R
   a b c d e f g h
```

Stone finds 1.Rxh7+ at once, winning a pawn, and keeps it until depth 7. It reports the mate only at depth 8 (section 7). In a one-off run at commit `08949bc`, not kept in the repository, a build with RFP switched off found the mate at depth 3, after 743 nodes. With RFP on it took 24,400.

Why? A one-off trace of the same commit counted where RFP fired below 1.O-O. Every pruning it counted, at plies 1 to 5 below 1.O-O, was at one node: Black's, straight after 1.O-O. At the root, 1.O-O is a later move, so it gets a scout whose bar is set by 1.Rxh7+: Black only has to show that it does no worse than after 1.Rxh7+. Black's static evaluation, minus the margin, clears that bar, so RFP declares that Black holds, and nobody looks at 2.Rf8#. That is the bet's second assumption failing: White doesn't win back a pawn a ply, it mates in one.

RFP stops at depth 6. At a root depth of 8, Black's node after 1.O-O has 7 plies left, RFP no longer fires there, and the mate appears at once. The trace confirms it: no pruning at that node in the eighth iteration.

The team allowed for delays like this in advance. The roadmap's **mate contract** says that once these rules are in, a mate in N of the mate suite must be found by depth 2N + L + 1, where L is the deepest depth any of them prunes at: 6, RFP's. So a mate in 2 may wait until depth 11; this one came at 8. `TestMateInNIsExactByTwoNPlusTheDeepestForwardPruningPlusOneAndStaysExactWithOneTable` holds every mate of the suite to that bound, [mate_test.go:69-73](https://github.com/SuzerainY/stone-chess-go/blob/08949bc16b2e7420b505bc2f6b6edf7044fbb32f/internal/search/mate_test.go#L69-L73):

```go
const deepestForwardPruning = max(reverseFutilityMaxDepth, lateMoveMaxDepth, losingCaptureMaxDepth)

func mateDepths(moves int) (int, int) {
	return 2*moves - 1, 2*moves + deepestForwardPruning + 1
}
```

The contract also says what pruning must never do: claim a false or shorter mate, or lose a mate once found. Delay is the price; a wrong mate is a bug.

## 6. Does it pay?

RFP was merged in [#141](https://github.com/SuzerainY/stone-chess-go/pull/141). Its description gives the nodes needed to complete each depth, summed over the 48 bench positions:

| Depth | Before | With RFP | Change |
|---|---|---|---|
| 4 | 231,066 | 203,896 | −11.8% |
| 6 | 1,146,745 | 922,629 | −19.5% |
| 8 | 5,112,836 | 3,645,074 | −28.7% |

The saving grows with depth. Nodes per second fell by about 4.7%: evaluating every node costs time too. Then it played games. The STC SPRT passed: "+73.51 ± 29.30 nElo, LLR 2.95 (-2.94, 2.94) [0.00, 10.00], 540 games, 8+0.08". So did the LTC guard, at 40+0.4. Both stopped early, which the PR notes makes the estimates read high. Lesson 16 explains how to read these lines; for now, "passed" means the games showed, to the test's confidence, that the change is stronger.

At 08949bc, on the bench, `searchstats` reports how often it fires:

```
reverse futility: 328276 nodes pruned, 10.32% of nodes, by depth 1: 248129, 2: 62697, 3: 14177, 4: 2588, 5: 547, 6: 138
```

Three quarters of the pruned nodes are at depth 1, where the margin is one pawn.

## 7. Try it

Build Stone from the repository root, as in [AGENTS.md](../../../AGENTS.md): `go build -o stone ./cmd/stone` (`stone.exe` on Windows), then start `./stone`. Type each command, and `quit` only at the end. The `nps` and `time` figures depend on the machine.

1. Run the mate in two of section 5:

```
ucinewgame
position fen 7k/6pp/4N3/8/1n6/8/8/1B2K2R w K - 0 1
go depth 8
```

```
info depth 1 score cp 856 nodes 43 nps 43000 time 0 pv h1h7
info depth 2 score cp 856 nodes 77 nps 77000 time 0 pv h1h7 h8g8
info depth 3 score cp 856 nodes 177 nps 177000 time 0 pv h1h7 h8g8 h7g7
info depth 4 score cp 856 nodes 329 nps 329000 time 0 pv h1h7 h8g8 h7g7 g8h8
info depth 5 score cp 873 nodes 939 nps 939000 time 0 pv h1h7 h8g8 h7g7 g8h8 b1e4
info depth 6 score cp 889 nodes 1343 nps 1343000 time 0 pv h1h7 h8g8 h7g7 g8h8 b1e4 b4a6
info depth 7 score cp 1289 nodes 1888 nps 1888000 time 0 pv h1h7 h8g8 h7g7 g8h8 g7f7 b4c2 b1c2
info depth 8 score mate 2 nodes 24400 nps 3050000 time 8 pv e1g1 b4d5 f1f8
bestmove e1g1
```

The score climbs from 856 to 1289 at depth 7 as Stone sees more of what 1.Rxh7+ wins, then jumps to `mate 2` with 1.O-O.

2. Run `go run ./cmd/searchstats` and find the reverse futility line.

3. Run the tests:

```
go test ./internal/search -run "TestReverseFutilityMarginsAreAHundredPerPlyUpToDepthSixAndNeverPruneBeyond|TestReverseFutilityReturnsBetaWithoutSearchingAMoveOrStoringAnEntry|TestAMainSearchNodeKeepsItsStaticEvaluationInItsFrameAndNoneInCheck|TestMateInNIsExactByTwoNPlusTheDeepestForwardPruningPlusOneAndStaysExactWithOneTable" -v
```

```
=== RUN   TestAMainSearchNodeKeepsItsStaticEvaluationInItsFrameAndNoneInCheck
--- PASS: TestAMainSearchNodeKeepsItsStaticEvaluationInItsFrameAndNoneInCheck (0.00s)
=== RUN   TestMateInNIsExactByTwoNPlusTheDeepestForwardPruningPlusOneAndStaysExactWithOneTable
--- PASS: TestMateInNIsExactByTwoNPlusTheDeepestForwardPruningPlusOneAndStaysExactWithOneTable (2.81s)
=== RUN   TestReverseFutilityMarginsAreAHundredPerPlyUpToDepthSixAndNeverPruneBeyond
--- PASS: TestReverseFutilityMarginsAreAHundredPerPlyUpToDepthSixAndNeverPruneBeyond (0.00s)
=== RUN   TestReverseFutilityReturnsBetaWithoutSearchingAMoveOrStoringAnEntry
--- PASS: TestReverseFutilityReturnsBetaWithoutSearchingAMoveOrStoringAnEntry (0.00s)
PASS
```

`TestReverseFutilityPrunesOnlyWhenEveryConditionHolds`, [reversefutility_test.go:33](https://github.com/SuzerainY/stone-chess-go/blob/08949bc16b2e7420b505bc2f6b6edf7044fbb32f/internal/search/reversefutility_test.go#L33), has one row per condition of section 4, each with the boundary on both sides. It is worth reading.

**Find it in today's code.** Find the rule that returns beta when the static evaluation clears it by a margin. What is the margin per ply, and the deepest depth it prunes at?

## 8. Check your understanding

1. A zero-window node at depth 4 has beta = −50 and a static evaluation of 380. White has a queen and pawns. Is it pruned? And at depth 5?
2. The same node, but the side to move is in check. Why is it never pruned, and where in the code is that decided?
3. Why is RFP off when the side to move has only its king and pawns?
4. RFP returns beta, not the evaluation. A pruned node also stores nothing in the table. What would go wrong if it stored "lower bound 380" at depth 4?

### Answers

1. At depth 4: 380 − 400 = −20, at least −50, so it is pruned and returns −50. At depth 5: 380 − 500 = −120, below −50, so the moves are searched.
2. `assess` puts `noEval`, −`Infinity`, in the frame, and −`Infinity` minus any margin is below every beta. A side in check has few moves and may be losing outright, so its evaluation is no floor.
3. RFP assumes that having the move is worth something, so the side to move can at least keep its evaluation. In a pawn ending, the obligation to move can lose: zugzwang. Lesson 12 shows the same guard on the null move.
4. The 380 was never searched, only evaluated. Stored as a searched result at depth 4, it would answer later visits to this position at depth 4 or less as if a search had proved it, and the table would spread a guess as a fact. Returning beta and storing nothing keeps the guess local.

**Next:** [lesson 12](12-null-move-and-zugzwang.md), null move and zugzwang: if I could pass and still be winning, must I search?
