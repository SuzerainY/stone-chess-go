# Lesson 17: What we don't have yet

**The question:** what comes next, and why in that order?

Written at commit `08949bc`, and following the [roadmap](../../roadmap.md) as it stood there. The roadmap changes as work lands and results arrive: read it for today's plan. This lesson quotes no code, because most of what it describes doesn't exist yet.

## 1. Where Stone stands

Stone's goal is the top 100 of the CCRL Blitz and 40/15 rating lists on one CPU: at least **3550** on the Blitz list and **3480** on 40/15. `v0.3.0`, released at the end of Phase 4, is estimated at **2491 ± 17** CCRL Blitz by our own **gauntlet**: 2,000 games against five other engines with known ratings. That is an estimate on the CCRL scale, not a CCRL rating. About 1,060 Elo remain.

The roadmap's phases, from [section 3](../../roadmap.md#3-phased-plan):

| Phase | Theme | Expected CCRL Blitz |
|---|---|---|
| 4 | Search core | ~2300–2500; measured 2491 ± 17 (`v0.3.0`) |
| 5 | Evaluation, first NNUE, dedicated bot host | ~2550–2700 with the tuned HCE (`v1.0.0`); ~2650–2850 with the first NNUE (`v2.0.0`) |
| 6 | Strength scaling | ≥ 3000 on the way, exit about 3200 |
| 7 | Production on Lichess | Lichess rating stable and free of time losses |
| 8 | Top 100 on CCRL | ≥ 3550 CCRL Blitz and ≥ 3480 CCRL 40/15 on one CPU (`v3.0.0`) |

The roadmap's own summary of Phase 4 explains the order that follows: `v0.3.0` "got there mostly by search, on a hand-written evaluation whose values were set by rule and never tuned, so the evaluation is now the weaker half." Lessons 1 to 16 are the strong half. An **HCE** is a hand-crafted evaluation, like Stone's today; an **NNUE** is an evaluation computed by a small neural network, updated cheaply as moves are made and unmade.

## 2. What was tried and left out

A plan is also a list of things that didn't work. Each of these was built, measured against a bar fixed in advance, and left out of the engine:

| Idea | What it would do | Why it isn't in the engine |
|---|---|---|
| **Futility pruning** | Skip quiet moves at nodes far below alpha (lesson 11) | It had to cut the time to depth 10 on the bench positions by 4% before it could play games. It cut 3.72%. |
| **Check extension** | Search the replies to a check one ply deeper | +3.96 ± 7.61 nElo over the cap's 8,000 games: short of passing. It also searched 36% more nodes to reach depth 8. |
| **A time floor without increment** | Never think less than a minimum on a low clock (lesson 15) | −13.84 ± 15.23 nElo over 2,000 games at 10+0. |
| **The better move of an unfinished depth** | Play the move a cut-off depth preferred (lesson 15) | It differed in only 18 of 1,000 positions, too rarely to show a gain. |
| **An iteration predictor** | Skip a depth predicted to pass the hard limit | A depth starts only before half the soft limit, so it would hardly ever act. |

None of them is banned, but each may return only as a **changed idea**, and for three of them the roadmap names when:

- futility pruning with the first net, with margins reasoned afresh for the net's score scale and the same 4% check;
- the check extension in Phase 5, with LMR allowed to reduce late quiet moves that give check;
- the iteration predictor once Phase 5's log of depths shows that it pays.

Re-running the same test until it passes doesn't count. That rule is what makes a "no" a result.

## 3. Phase 5: the search items

Most of Phase 5 is the evaluation: a tuned HCE first, then the first net. But it has search work too, in an order the roadmap fixes:

1. **A staged move picker**, the first search change. Today a node generates and scores all its moves before searching the first. A staged picker tries the table's move and the captures first, and generates and scores the quiet moves only if none of those cuts off. It changes the bench count, because the searches below the captures now update the history table before the quiet moves are scored, so it needs its own SPRT.
2. **Losing captures after the quiet moves.** Today every capture is searched before every quiet move (lesson 6), including captures that lose material by SEE (lesson 4). After this change, those come last. LMP's stated reason for counting only quiet moves (lesson 14) stops being true, and the PR rewords it. Before any game, the mate suite must pass, because a sacrifice that mates would now be searched late.
3. **Continuation history.** Lesson 8's history scores a quiet move by its own success. Continuation history also scores it by the piece and square of the moves one and two plies before it: a reply that worked against *this* move. It is estimated at +15 to +35 Elo, the largest search item left in the phase, and it doesn't depend on the evaluation, so it is tested while the tuner is being written.

In the evaluation's own list, three search items wait their turn:

- **"Improving":** pruning and reductions that depend on whether the side to move's static evaluation has risen since its last move.
- **The check extension's changed idea**, from section 2.
- **A null-move verification search**, considered, not promised. Lesson 12's rook ending, and lesson 16's finding that the null move is the rule hiding its mate, are the reason to look. It is built only if an audit shows that null-move cuts are clearly worse where the side that passes has exactly one piece besides king and pawns, and kept only if it converts at least 5 more of about 60 won endings from Stone's own games.

After the first net's data run, **MultiPV**, for analysis in a GUI or on the website: several best lines at once. It adds no Elo, so it waits whenever it competes with the net for time.

After the first net, **time that follows the search** (lesson 15's "Find it"): the soft limit shrinks while the best move stays the same from depth to depth, and grows when it changes or the score drops. It waits for the net because it reads Stone's scores, and the net changes how they move.

**Why the evaluation first?** Because the search's margins are in centipawns of one evaluation. Lesson 11's 100 × depth and lesson 10's windows of 30 and 120 were set for today's scores. A new evaluation with a different scale changes what every margin means, so the roadmap fixes the tuner's centipawn scale before the first fit, and says that "RFP's margins and futility pruning wait for the net".

## 4. Phases 6 to 8

**Phase 6, strength scaling**, about 3200 at its exit:

- bigger nets, with king input buckets, output buckets and a larger first layer, and more and better self-play data;
- AVX2 inference, with a plain fallback, so the net runs several values per instruction;
- **singular extensions with multicut**: search the table's move deeper when every other move is clearly worse, and cut at once when several moves beat beta;
- **capture history**, the history idea for captures, and **correction histories**, which learn how far the static evaluation tends to be off in similar positions and correct it;
- **SPSA tuning** through OpenBench: many search constants tuned together by playing games.

**Phase 7, production on Lichess:**

- **Syzygy** endgame tablebases, read by code written in Go;
- **pondering**, thinking on the opponent's time;
- **Lazy SMP**, several threads sharing one transposition table, for Lichess rapid. It adds nothing to the one-CPU goal, and the bench, the tests and every SPRT stay on one thread;
- our own opening book, and the move overhead tuned per time control.

**Phase 8, top 100:**

- larger nets and pure speed work, including assembly kernels;
- "the rest of the modern search additions: multiple extensions, history pruning, node-based time management, and broad SPSA tuning";
- testing capacity of several times today's machine, because "gains near 3500 are a few Elo per change, so SPRT bounds narrow and each test needs many more games".

Two refinements in the roadmap's list of search techniques, internal iterative reductions and razoring, have no phase yet.

## 5. Why that order

Four reasons recur through the roadmap:

1. **Fix the weaker half first.** Phase 4's gains came mostly from search, so the evaluation is now the weaker half. A better evaluation improves every search decision at once.
2. **Build what others depend on first.** The staged picker gives move ordering its stages; losing captures and continuation history fit into them. The net sets the score scale that margins and time management read.
3. **Measure only what you can measure.** An STC capped at 8,000 games can't see a 3-Elo gain (lesson 16). Phase 8, where gains are a few Elo each, brings testing capacity of several times today's machine, and from Phase 6 SPSA tunes many constants at once instead of one SPRT each.
4. **One CPU first.** Lazy SMP, MultiPV and playing Chess960 help the bot or its users, not the rating list, so they wait. Chess960 *starting positions* are another matter: Phase 5 tests them as training data for the net, and keeps them only if games of standard chess show that they help.

## 6. How the pieces fit together

Here is one move, from `go` to `bestmove`, with the lesson for each step:

1. `go` arrives. The clock starts, and `Search` sets a soft and a hard limit from the clock, the increment and the material (**15**).
2. **Iterative deepening** searches depth 1, 2, 3 and so on, each depth's best line leading the next (**5**). From depth 5 the root is searched with an **aspiration window** around the last score (**10**).
3. At each depth, **`root`** orders the legal moves: the best line's move, the table's move, captures by value (**6**), then quiet moves by killers and history (**8**).
4. The **move loop** searches the first move with the full window and the rest with a zero window, re-searching only a move that beats alpha (**9**). Late quiet moves are searched less deeply (**13**), and near the leaves some are skipped outright, along with captures that lose too much (**14**, using SEE from **4**).
5. At each position below the root, **`negamax`** tries the cheap exits first: a repetition or the fifty-move rule (**2**), a **transposition table** hit (**7**), a static evaluation far above beta (**11**), a null move that still fails high (**12**). Only then does it search its own moves.
6. At depth 0, **quiescence** plays out captures until the position is calm, and the **evaluation** scores it (**3**). Checkmate and stalemate have their own scores (**2**).
7. Scores travel back up, negated at each level, and alpha-beta discards everything that can't change the result (**1**).
8. **`complete`** reports the finished depth. Stone goes deeper unless the move is decided or half the soft limit has passed; the hard limit can abandon a depth at any point, and the last complete depth's move is played (**15**).

Around all of it sit the instruments of lesson 16: tests that hold the exact core to plain alpha-beta and the pruning to the mate contract, a bench count that notices any change, counters that show where each rule acts, suites of known answers, and games that decide whether a change stays.

Lessons 1 to 10 make the search faster without changing its answer, apart from the transposition table, which can return a score from a deeper search or from another path to the same position (lesson 7). Lessons 11 to 14 are bets: they make it faster still, by accepting that it is sometimes wrong. Every bet stays only because games showed that the depth it buys is worth more than the positions it misjudges. What comes next follows the same rule. A better evaluation makes every bet better informed; continuation history and the later histories make move ordering, and so every reduction and skip that trusts it, more precise. And each idea, from the staged picker to the last Phase 8 refinement, has to pass the same tests as the ones in this course.

### What to ignore for now

| Topic | Where |
|---|---|
| How the first net's training data is generated and filtered | roadmap, Phase 5 |
| Releases, version numbers and Stone Classic | roadmap, Phase 5, and CONTRIBUTING.md |
| The bot's host and operations | roadmap, P7 and P9 |

## 7. Try it

Build Stone from the repository root, as in [AGENTS.md](../../../AGENTS.md): `go build -o stone ./cmd/stone` (`stone.exe` on Windows), then start `./stone` and type `uci`:

```
id name Stone (devel)
id author the Stone Chess authors
option name Hash type spin default 16 min 1 max 32768
option name Move Overhead type spin default 100 min 0 max 5000
uciok
```

Two options. There is no `MultiPV`, `Threads`, `Ponder` or `SyzygyPath` yet: each arrives in the phase named above. (The `id name` line shows the version Go stamps from git, so yours may differ.)

**Find it in today's code.** Open the roadmap and find the current phase. Then look for the Phase 5 search items in `internal/search`: is there a continuation history table, or a move picker that generates quiet moves only after the captures? Does `./stone`'s `uci` reply list a `MultiPV` option?

## 8. Check your understanding

1. Futility pruning missed its gate by 0.28 percentage points. Why isn't it simply re-measured with more runs, or retried with new margins on today's evaluation?
2. Why can continuation history be tested while the HCE tuner is still being written, when RFP's margins must wait for the net?
3. Why does moving losing captures after the quiet moves need the mate suite before any game?
4. Lazy SMP may gain a lot of strength on a machine with many cores. Why does it come in Phase 7, not Phase 6?
5. Name two constants from lessons 10 to 14 that are measured in centipawns of the evaluation.

### Answers

1. The roadmap fixed the bar before the measurement, and says that new margins on this evaluation, more pairs of runs or a rerun don't count as a changed idea. Re-measuring until a test passes would make the bar meaningless. The idea may return once, with the first net and margins reasoned for its scale.
2. Continuation history only reorders quiet moves; it reads no score, so a new evaluation doesn't change what it means. RFP's margin is a number of centipawns, which means something different once the evaluation's scale changes.
3. A sacrifice that mates is often a losing capture by SEE. Searched after the quiet moves, it is reached only once every quiet move has been tried, so the mate may appear at a later depth. The mate suite checks that every mate in 1 to 3 is still found within the contract.
4. The goal is measured on one CPU, where Lazy SMP adds nothing. It helps the Lichess bot in rapid, which is Phase 7's work.
5. Reverse futility's margin of 100 × depth (lesson 11), and the aspiration windows' ±30 and 120 (lesson 10).

This is the last lesson of the course. To go further, read the [roadmap](../../roadmap.md) and the code: every function quoted here can be found by name in today's `internal/search`.
