# Lesson 16: How we know it works

**The question:** how do we check a search that's allowed to be wrong?

Written at commit `08949bc`. Every code link opens the code as it was at that commit, so the links and the quoted code always agree. The search may have changed since: to find a function in today's code, search for its name.

## 1. Two kinds of correct

Lessons 1 to 10 changed how much work the search does, and, apart from the transposition table, never its answer. The table can change it, because an entry may hold a deeper search's score and its key leaves out the game's history (lesson 7). That is easy to check: turn the table off and compare the answer with plain alpha-beta's.

From lesson 11 on, the search is allowed to be wrong. Reverse futility pruning, the null move, LMR, LMP and SEE pruning each bet that something doesn't matter, and lessons 11 to 14 showed real positions where the bet loses. A pruning rule is "correct" if Stone wins more games with it than without it, which no single position can show.

So Stone is checked by five instruments. Each answers a different question, and each is blind to something the others see:

| Instrument | Its question | It catches | It can't see |
|---|---|---|---|
| **Tests** | Does each rule do exactly what it says? | A rule that acts where it shouldn't; a broken contract | Whether the rule is worth anything |
| **Bench count** | Did the search change at all? | A refactor that changed the tree | Time management; whether a change is good |
| **`searchstats`** | Where and how often does each rule act? | A rule that never fires, or fires at the wrong depth | Elo |
| **Suites** | Does it still find known answers? | A rule that hides mates, or a lost fix | Every position not in the suite |
| **SPRT** | Does it win more games? | The net effect of a change in play | Why; effects smaller than a few Elo |

## 2. Tests: exact contracts for an inexact search

A test needs an exact answer, and a search that prunes doesn't give one. The tests get around that in two ways.

**Turn the risk off, and compare with an oracle.** An **oracle** is a slower, simpler program whose answer is known to be right. `withoutPruning`, [pvs_test.go:19-25](https://github.com/SuzerainY/stone-chess-go/blob/08949bc16b2e7420b505bc2f6b6edf7044fbb32f/internal/search/pvs_test.go#L19-L25), turns off every rule that may change the answer:

```go
func withoutPruning(s *Searcher) {
	withoutTableOrNullMove(s)
	withoutReductions(s)
	withoutReverseFutility(s)
	withoutLateMoves(s)
	withoutLosingCapturesSkipped(s)
}
```

`TestPVSScoresMatchPlainAlphaBetaWithoutPruning`, [pvs_test.go:87-98](https://github.com/SuzerainY/stone-chess-go/blob/08949bc16b2e7420b505bc2f6b6edf7044fbb32f/internal/search/pvs_test.go#L87-L98), then checks that the real search, with only its exact parts left, scores every position at every depth exactly as plain alpha-beta does:

```go
func TestPVSScoresMatchPlainAlphaBetaWithoutPruning(t *testing.T) {
	leaves := NewSearcher(ignoreInfo, time.Now, testHashMB)
	for _, c := range pvsCases(t) {
		for depth := 1; depth <= c.deepest; depth++ {
			p := c.position
			got := searchWith(withoutPruning, &p, depth).result.Score
			if want := plainAlphaBeta(leaves, &p, depth, 0, -Infinity, Infinity); got != want {
				t.Fatalf("%q depth %d: PVS scores %d, plain alpha-beta %d", p.FEN(), depth, got, want)
			}
		}
	}
}
```

Each risky rule is a small function that a test can switch off, so the exact core is checked on its own. `TestScoresWithWindowsMatchPlainAlphaBetaWithoutPruning` does the same with lesson 10's aspiration windows on.

**Bound the risk.** With pruning on, the tests can't demand the exact answer, but they can demand a limit on the error. Lesson 11 derived the **mate contract**: every mate in N of the mate suite is found by depth 2N + L + 1, where L is the deepest depth at which any forward pruning acts, and once found it is kept, and no false or shorter mate is ever claimed. The limit is computed from the rules' own constants, [mate_test.go:69-73](https://github.com/SuzerainY/stone-chess-go/blob/08949bc16b2e7420b505bc2f6b6edf7044fbb32f/internal/search/mate_test.go#L69-L73):

```go
const deepestForwardPruning = max(reverseFutilityMaxDepth, lateMoveMaxDepth, losingCaptureMaxDepth)

func mateDepths(moves int) (int, int) {
	return 2*moves - 1, 2*moves + deepestForwardPruning + 1
}
```

At 08949bc, L is 6, reverse futility pruning's deepest depth, so a mate in 2 must appear by depth 11. The mate suite holds 35 mates in 1 to 3. A new pruning rule that acts deeper raises L, and so loosens the contract; that change is visible in the code and in review, never silent.

Perft for move generation and the make/unmake property tests of the board package are tests of the same exact kind, below the search.

## 3. The bench count: did anything change?

The **bench** searches 48 fixed positions to depth 9, on one thread, with no clock, and adds up the nodes. With no clock, the count is the same on every run and every machine: at 08949bc, **3,182,378**. `enter` counts each node with `s.nodes++` ([negamax.go:31-38](https://github.com/SuzerainY/stone-chess-go/blob/08949bc16b2e7420b505bc2f6b6edf7044fbb32f/internal/search/negamax.go#L31-L38)), and a test pins the total, [bench_test.go:63-82](https://github.com/SuzerainY/stone-chess-go/blob/08949bc16b2e7420b505bc2f6b6edf7044fbb32f/internal/bench/bench_test.go#L63-L82):

```go
func TestBenchCountIsTheFingerprint(t *testing.T) {
	first, errFirst := Run(search.DefaultHashMB)
	second, errSecond := Run(search.DefaultHashMB)
	if errFirst != nil || errSecond != nil {
		t.Fatal(errFirst, errSecond)
	}
	if first.Nodes != fingerprint || second.Nodes != fingerprint {
		t.Fatalf("bench counts %d and %d nodes, want %d on every run and machine",
			first.Nodes, second.Nodes, fingerprint)
	}
	fresh := freshSearcherResult(t)
	if fresh.Nodes != fingerprint {
		t.Fatalf("a fresh Searcher per position counts %d nodes, want the reused Searcher's %d",
			fresh.Nodes, fingerprint)
	}
	if !sameCounts(&fresh, &first) || !sameCounts(&first, &second) {
		t.Fatal("the cutoff, second-search, reduction, pruning or widening counts differ between runs or " +
			"from a fresh Searcher per position")
	}
}
```

`fingerprint` is the constant 3,182,378 ([bench_test.go:12](https://github.com/SuzerainY/stone-chess-go/blob/08949bc16b2e7420b505bc2f6b6edf7044fbb32f/internal/bench/bench_test.go#L12)). Every commit on `main` since the bench was added carries a `Bench:` line, and CI checks that it matches.

The count is a **fingerprint**: it says nothing about strength, only whether the search changed. That is what makes it useful:

- A refactor or a speed-up must leave it unchanged. If it moves by even one node, the change did something its author didn't intend.
- A change that alters it changes play, so it needs games, an SPRT, before it can merge (CONTRIBUTING.md, section 4).

The bench has one large blind spot, and it is the subject of lesson 15. With no clock, a change to time management leaves the count alone. So CI treats `limits.go`, `timecontrol.go` and `searcher.go` as **bench-blind**: a change there needs the same SPRT as a changed count, or a `Play unchanged:` line with a reason that review checks against the diff.

**Since then (2026-12-27, [#290](https://github.com/SuzerainY/stone-chess-go/pull/290)):** CI treats eight files in `internal/search/` as bench-blind, not three. The bench searches to a fixed depth, with no clock, from a fresh table, and reaches few mates and fewer draws by rule. So it can't see how the clock is spent, how the table fills and ages over a game, when its scores may be trusted near the fifty-move limit or in a repeated position, or how mate scores are kept and checked. CONTRIBUTING.md section 4 lists each file and what the bench misses in it. The clock is no longer the only blind spot. [#289](https://github.com/SuzerainY/stone-chess-go/pull/289) is an example: it changed when a timed search stops on a mate (lesson 15), left the bench count unchanged, and still needed an SPRT.

## 4. `searchstats`: where the rules act

The bench also sums counters that the search keeps as it goes: beta cutoffs by the position and kind of the move that cut, second searches, reductions, prunings by depth, and window widenings. For example, `Cutoffs`, [cutoffs.go:16-20](https://github.com/SuzerainY/stone-chess-go/blob/08949bc16b2e7420b505bc2f6b6edf7044fbb32f/internal/search/cutoffs.go#L16-L20):

```go
type Cutoffs [NumCutoffKinds][CutoffSlots]uint64

func (c *Cutoffs) count(p *board.Position, order *moveOrder, cut int) {
	c[cutoffKind(p, order, cut)][min(cut, CutoffSlots-1)]++
}
```

and each pruned node, `s.prunings.ReverseFutility[depth]++` in `negamax` ([negamax.go:21-24](https://github.com/SuzerainY/stone-chess-go/blob/08949bc16b2e7420b505bc2f6b6edf7044fbb32f/internal/search/negamax.go#L21-L24)). They are as deterministic as the node count, so one run of each build is enough to compare two builds. `go run ./cmd/searchstats` prints them; part of the report at 08949bc:

```
bench: 3182378 nodes, 399347 beta cutoffs in the main search
second searches: 4529, 0.14% per node, 691 failing low
reductions: 352809 moves reduced, 4262 verified at full depth, 1425 failing high, 0.40% of those reduced
reverse futility: 328276 nodes pruned, 10.32% of nodes, by depth 1: 248129, 2: 62697, 3: 14177, 4: 2588, 5: 547, 6: 138
late moves: 3663755 quiet moves skipped, 115.13% per node, by depth 1: 2712758, 2: 646986, 3: 243124, 4: 60887
losing captures: 161819 skipped, 5.08% per node, by depth 1: 137541, 2: 17033, 3: 5512, 4: 1733
aspiration windows: 233 depths, 16 searched again, 6.87% of those depths, 7 failing low, 9 failing high, 0 both, 3 opened below, 3 opened above
```

These numbers answer questions no game can. Does a rule fire at every depth it should? (Reverse futility acts at depths 1 to 6, and the bench's depth 9 is chosen to be at least 3 more than that, so every rule acts over its whole range.) How often is LMR's bet wrong? (0.40% of reduced moves fail high again at full depth.) Is move ordering good enough to trust LMR? (Lesson 13 used the cutoff table: 81.65% of all cutoffs come from the first move.) A change that makes a rule silently stop firing shows here at once, though the bench count would only say "changed".

## 5. Suites: known answers

A **suite** is a list of positions with a known right answer. Stone has two:

- **The mate suite**, inside the tests: 35 mates in 1 to 3, held to the mate contract of section 2. It is a gate: breaking it blocks a merge.
- **The regression suite**, `internal/regression/testdata/suite.epd`: 38 positions from Stone's own games where it made a real mistake, each with the move to find or the move to avoid. The `regression` tool runs each at 5,000,000 nodes after `ucinewgame`. At 08949bc it solves 29 of 38.

The regression suite is **information only**: never a gate, and nothing is tuned against it. Its rate moves both ways for good changes. Measured at 5M nodes in each PR: 22/38 before LMP, 27/38 with it, 25/38 after SEE pruning, and 29/38 after aspiration windows. SEE pruning cost two solutions and still passed its SPRT. A change that helps in 38 positions and loses in thousands of games is a bad change, so the suite is read for what it explains, not for its score.

## 6. SPRT: does it win?

Only games measure strength. An **SPRT** (sequential probability ratio test) plays pairs of games between the new build and the old one, each opening once with each colour, and after every pair updates the **LLR** (log-likelihood ratio): how much more the results so far favour one hypothesis than the other. For a **gainer**, the hypotheses are "the change is worth 0 nElo" and "it is worth 10". The test stops when the LLR reaches +2.94 (pass) or −2.94 (fail), which keeps both kinds of error near 5%. **nElo**, normalised Elo, scales the Elo difference by how much the results vary, so it is less affected by the draw rate than plain Elo.

Stone's tests are at 8+0.08 (STC) and stop at a cap of 8,000 games. A gainer that reaches the cap with its LLR above 0 also passes. SEE pruning, PR #147, is the course's example:

```
STC: +8.22 ± 7.61 nElo, LLR 2.13 (-2.94, 2.94) [0.00, 10.00], 8000 games, 8+0.08
```

It passed at the cap. The ± is a 95% interval: the gain was somewhere between about +0.6 and +15.8 nElo.

The cap is a deliberate choice. CONTRIBUTING.md says that showing a true +3 nElo is above 0 takes about 36,000 STC games, a day of the test machine, so "most changes that small are rejected by design". The SPRT is the only instrument that measures what matters, and it is also the bluntest: it says nothing about why, and it can't see a single position.

The SPRT compares Stone with Stone. The **gauntlet**, games against other engines with known ratings, puts Stone on the CCRL scale; lesson 17 uses its results.

## 7. A finding of this course: the stale note

Lesson 12 ran the rook ending `8/8/p1p5/1p5p/1P5p/8/PPP2K1p/4R1rk w - - 0 1`, where White mates in 10 after 1.Rf1. The roadmap, at the commit this lesson was written at, says of it:

> where the null move and LMP together hide a mate in 10 that either one alone still finds.

That was true when LMP was added, at 891a5ee (PR #145). It isn't true now. Searching up to 30 million nodes with one rule turned off at a time:

| Commit | LMP off | Null move off |
|---|---|---|
| 891a5ee, LMP | mate in 10 at depth 19, 2.06M nodes | mate at depth 22, 12.9M nodes |
| 83ba33f, SEE pruning | no mate | mate at depth 22, 10.3M nodes |
| 08949bc, this lesson | no mate (depth 61) | mate at depth 19, 3.3M nodes |

These are one-off runs made while this course was reviewed, and no test reproduces them. The "LMP off" runs at 891a5ee and 83ba33f and both runs at 08949bc were each made twice, independently, with the same results. Since SEE pruning, turning off LMP alone no longer finds the mate; the null move is the rule that hides it. Which of SEE pruning's skipped captures makes the difference hasn't been traced.

Now ask which instrument should have caught it when SEE pruning merged:

- **The tests** passed: the mate suite holds mates in 1 to 3, and this is a mate in 10, deliberately outside the contract ("that is shown for the suite only", the roadmap says).
- **The bench count** changed, as it was supposed to. A changed count says only "something changed".
- **`searchstats`** showed losing captures being skipped, as intended.
- **The suites** don't contain this position.
- **The SPRT** passed. One position in a pawn-and-rook ending is invisible in 8,000 games.

Every instrument did its job, and none of them looks at a sentence in a document. The lesson for the team: **a claim about one position is either a test or a dated observation.** If it must stay true, it belongs in a test, which fails when it stops being true. If it is only information, it names the commit it was measured at, so a reader knows it may have aged. The roadmap sentence was corrected in its own docs change, #181, and now names the commits its figures come from.

### What to ignore for now

| Topic | Where |
|---|---|
| `scripts/nps-ab.sh`, the speed comparison for changes that keep the bench count | CONTRIBUTING.md, section 4 |
| The LTC guard, the longer-time-control check after an STC | CONTRIBUTING.md, section 4 |
| Gauntlets and the CCRL estimates | lesson 17 and the roadmap |

## 8. Try it

Build Stone from the repository root, as in [AGENTS.md](../../../AGENTS.md): `go build -o stone ./cmd/stone` (`stone.exe` on Windows).

1. The fingerprint. Run `./stone bench`:

```
3182378 nodes 2974706 nps
```

The nodes are the same on every machine; the nps was this machine's.

2. The counters: `go run ./cmd/searchstats`, and find the lines of section 4.

3. The exact tests and the mate contract:

```
go test ./internal/search ./internal/bench -run "TestMateInNIsExactByTwoNPlusTheDeepestForwardPruningPlusOneAndStaysExactWithOneTable|TestPVSScoresMatchPlainAlphaBetaWithoutPruning|TestScoresWithWindowsMatchPlainAlphaBetaWithoutPruning|TestBenchCountIsTheFingerprint" -v
```

```
--- PASS: TestScoresWithWindowsMatchPlainAlphaBetaWithoutPruning (3.89s)
--- PASS: TestMateInNIsExactByTwoNPlusTheDeepestForwardPruningPlusOneAndStaysExactWithOneTable (4.60s)
--- PASS: TestPVSScoresMatchPlainAlphaBetaWithoutPruning (3.81s)
PASS
ok  	github.com/SuzerainY/stone-chess-go/internal/search	12.744s
--- PASS: TestBenchCountIsTheFingerprint (4.73s)
PASS
ok  	github.com/SuzerainY/stone-chess-go/internal/bench	5.106s
```

(The `=== RUN` lines are left out.)

4. The regression suite. Build the tool with `go build -o regression ./cmd/regression`, then run `./regression -engine ./stone internal/regression/testdata/suite.epd`. It takes about a minute. The last line:

```
Suite: 29/38 (open 5/6, tac 10/13, ks 4/5, pos 3/4, pass 3/4, end 3/5, fifty 1/1), depth 14-33, median 18
```

5. The rook ending, with every rule on. In `./stone`:

```
ucinewgame
position fen 8/8/p1p5/1p5p/1P5p/8/PPP2K1p/4R1rk w - - 0 1
go nodes 30000000
```

Stone plays 1.Rf1, the right move, but never sees the mate: its last depth, 44, scores +259 centipawns at 28,214,258 nodes.

**Find it in today's code.** Find `fingerprint` in the bench tests: what is the bench count today? Is the rook ending now in a test, or does the roadmap's sentence about it name the commit it was measured at?

## 9. Check your understanding

1. A refactor is meant to change nothing, but the bench count moves by 12 nodes. What does that tell you, and what doesn't it tell you?
2. A change touches only `timecontrol.go`, and the bench count is unchanged. Can it merge without games?
3. Lesson 10's Win at Chess #1 is a mate in 2 that Stone finds only at depth 11; with LMR off, it finds it at depth 8. If it were added to the mate suite, would the contract test pass? What would that say about LMR?
4. A gainer SPRT stops at the 8,000-game cap with LLR 0.4 and +5.1 ± 7.6 nElo. Did it pass? Does that prove the change gains?
5. After a change, `searchstats` shows no late quiet moves skipped at depth 4. Which other instrument would have told you, and how clearly?

### Answers

1. The search now explores a different tree, so the change is not a pure refactor: something changed play, perhaps by accident. It doesn't tell you whether the change is better or worse; only games can. Either find the change in behaviour or test it with an SPRT.
2. No. The bench has no clock, so it can't see time management. CI treats the file as bench-blind and asks for the SPRT a changed count needs, or a `Play unchanged:` line with a reason that review checks.
3. Searched on a fresh table, yes, exactly at the limit: 2 × 2 + 6 + 1 = 11. The test shares one table across the suite, so in the suite it could differ. Passing says only that LMR's delay stays within the contract; it says nothing about whether three extra plies on this position cost games. That is the SPRT's question, and LMR's answer was +190 nElo.
4. Yes: a gainer passes at the cap when its LLR is above 0. It doesn't prove a gain: the interval runs from about −2.5 to +12.7 nElo. The rule accepts that risk, because small gains cost more games than the project can play.
5. The SPRT might show a small loss after thousands of games, and would not say why. The bench count would only say "changed". `searchstats` names the rule and the depth.

**Next:** [lesson 17](17-what-we-dont-have-yet.md), what we don't have yet: what comes next, and why in that order?
