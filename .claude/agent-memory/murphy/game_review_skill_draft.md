---
name: game-review-skill-draft
description: My 2026-12-07 draft of the game-review skill (definitions of contradiction and correct budget) plus chad's v1 computability limits - apply when the skill lands
metadata:
  type: project
---

Draft written 2026-12-07; the full text is kept below (the scratchpad copy may be cleared). It holds triggers,
privacy, bug scan, batch checklist, classification order (bug > time > opening > search > eval), pattern rule,
report template and finding flow. Thresholds are in [[review-process-judgments]].

**My definitions (as sent to chad):**
- Contradiction (bug): oracle mate-in-N with 2N-1 <= Stone's reported depth and no mate score from Stone, or a mate
  Stone reports that the oracle refutes; same-depth replay with fresh hash gives another move or >10 cp different
  score; 0.00 with no rule draw reachable in the PV, or non-zero in a position already drawn by rule; illegal or
  null move, crash, time loss with >1 s left, hard-limit overrun.
- Correct budget (time): clock/30 + 0.75*inc - Move Overhead, min 50 ms, max clock/4, in nodes via bot-host bench
  NPS. Time class if Stone spent < half of it and finds the move at the full budget, or spent > 3x and then erred
  within 10 moves with < 10% of its starting clock.

**Chad's check against review v1 (2026-12-07), to fold into the skill when it lands:**
1. "Time loss with >1 s left" and "hard-limit overrun" need lichess-bot's DEBUG log: a later PR. Until then the
   bug scan checks them only from termination and clocks where visible.
2. PGN clocks have 1 s resolution, too coarse for "spent under half the budget": classify the time class by
   hand (with judgment) until the log is parsed.
3. "Fresh hash" replay equals a plain replay until Phase 4 adds a TT; from Phase 4 replay after `ucinewgame`.
4. "0.00 with no rule draw reachable" also catches genuine exact-zero evals: treat it as a prompt to look, not an
   automatic bug.

**Why:** the skill must state what v1 can and cannot compute, or reviews will misclassify time and draw cases.
**How to apply:** when the skill PR is drafted, mark items 1-2 as manual until the log PR, and word item 4 as
"investigate". Related: [[review-process-judgments]], [[release-v010-review]].

## Full draft SKILL.md (commands are placeholders until cmd/gamereview exists)

````markdown
---
name: game-review
description: Review Stone's Lichess games. Use after a bot session (bug scan), for a weekly or 50-game batch review, or when asked to review, analyse or look at Stone's games, losses or a game ID.
---

# Game review

Live games find bugs, time and lag problems, opening holes and test positions. They never measure whether a
change added Elo: only SPRT does (roadmap P6). Never state an Elo gain from live results.

## When to run what

| Trigger | Run |
|---|---|
| A bot session has ended | Bug scan (below) on that session's games |
| A week has passed, or 50 new games, whichever comes later | Batch review (below) |
| A specific game ID is named | Batch review steps 2-5 on that game only; no pattern claims from one game |
| A new release has been deployed | Bug scan after each of the first sessions, for 48 hours |

## Privacy

- Refer to games by Lichess game ID only. Never write a username, account name or real name: not the
  opponent's, not the owner's, not a bot's. Opponent strength is a number plus "bot" or "human".
- The tool never outputs player names. If a PGN header, log line or note contains one, leave it out.
- PGNs and reports are not committed. Only EPD lines (FEN + game ID + ply) and Go tests reach the repository.

## The reference engine

The reference ("oracle") is passed by path, like fastchess: `<ORACLE PATH PLACEHOLDER>`. This skill and the
repository never name it. It must be at least 800 Elo stronger than Stone. If it is not configured, do the bug
scan only and say that the batch review needs it.

## 1. Bug scan (after every session, no oracle needed)

Command: `<GAMEREVIEW SCAN COMMAND PLACEHOLDER>`

Check each game for:
- [ ] Termination: any loss on time, abort, disconnect, illegal move, crash or engine restart.
- [ ] Any `bestmove 0000` while a legal move existed.
- [ ] Clock: any move that used more than the hard limit, or a time loss with more than 1 s on the clock.
- [ ] Lag: clock drop minus reported search time. Report median, p90, p99 and max; flag p99 above Move Overhead.
- [ ] Depth collapse: depth 4 or less with more than 10 s on the clock.
- [ ] Draws: every threefold, 50-move or stalemate result where Stone's last eval was +1.5 or better for Stone.
- [ ] Result log: W/D/L by colour and time control; rating before and after.

Any hit is a **bug candidate**: reproduce it (section 3, bug test) the same day. A single confirmed bug is acted on.

## 2. Batch review

Command: `<GAMEREVIEW BATCH COMMAND PLACEHOLDER>` (writes moves.tsv and summary.tsv)

Per game, the tool computes for every ply: FEN, clock, time spent, Stone's eval and depth, the oracle's eval
and best move (1M nodes), centipawn loss and win% loss. Win% = 50 + 50 * (2 / (1 + exp(-0.00368208 * cp)) - 1),
from the mover's side.

Flag a Stone move when any of these hold:
- [ ] **Mistake:** win% loss of 10 or more. **Blunder:** 20 or more. Skip the move when the oracle has |eval|
      above 400 cp (or a mate) both before and after it: the game was already decided.
- [ ] **Eval blindness:** |Stone eval - oracle eval| of 150 cp or more on 3 or more consecutive Stone moves.
      Record the first move of the run.
- [ ] **Opening:** the oracle has Stone at -70 cp or worse at or before move 12.
- [ ] **Time:** see the time class below; also every move made with under 10% of the starting clock left.
- [ ] **Conversion:** the oracle had Stone at +300 cp or better for 10 consecutive Stone moves and the game was
      not won. **Save:** the oracle had Stone at -300 cp or worse for 10 moves and Stone did not lose.
- [ ] **Draw rules:** every threefold, 50-move and stalemate ending, with the oracle eval 10 plies before it.

Recheck every flagged move with the oracle at 10M nodes, multipv 2. Drop the flag if the deep run reverses it.

Per batch, summarise:
- [ ] Score by colour, time control and opponent type, with the 95% error bar in Elo.
- [ ] Opening table: Stone's first 6 moves by colour, games, score, mean oracle eval at move 12.
- [ ] Time: mean and minimum clock at moves 20, 40 and 60; depth by game phase; lag percentiles.
- [ ] Conversions and saves, with game IDs.
- [ ] Draws by type, and how many were drawn from a winning position.
- [ ] Flags per class (section 3) and per 100 Stone moves.

## 3. Classify each flagged move

Replay the position in Stone with `ucinewgame` first, single thread, the bot's Hash size.
Command: `<UCI CLIENT REPLAY COMMAND PLACEHOLDER>`. Apply the tests in this order; the first that matches wins.

1. **bug:** a contradiction (definition below), or the bug-scan hit reproduces.
2. **time:** Stone spent less than half the correct budget (definition below), and Stone given the correct budget
   finds a move the oracle scores within 5 win% of its best.
3. **opening:** at or before move 12, and the oracle's preferred line wins no material within 6 plies.
4. **search:** Stone at 10x the nodes it used finds a move the oracle scores within 5 win% of its best.
5. **eval:** Stone at 10x the nodes still prefers its move, or its score stays 150 cp or more from the oracle's.

**Contradiction** (bug class). Any of:
- Stone's score is inconsistent with a fact its own depth must have seen: the oracle shows a mate in N for either
  side with 2N - 1 <= Stone's reported depth, and Stone reported no mate score; or Stone reported a mate the
  oracle refutes.
- The same position, replayed with the same depth and a fresh hash, gives a different best move or a score
  more than 10 cp different, without any other engine change (search must be deterministic single-threaded).
- A draw score (0.00) in a position where no repetition, 50-move draw, stalemate or insufficient material is
  possible within the PV; or a non-zero score in a position already drawn by rule.
- An illegal or null move, a crash, a time loss with more than 1 s left, or more than the hard limit used.

**Correct budget** (time class). The time a sensible manager spends on this move:
`clock / 30 + 0.75 * increment - Move Overhead`, at least 50 ms, and never more than a quarter of the clock.
Convert it to nodes with Stone's NPS on the bot host from the latest bench. Stone also falls into the time class
when it spent more than 3 times the correct budget and then made a mistake within the next 10 moves with under
10% of its starting clock.

## 4. When a pattern counts

- A confirmed **bug** counts after one game.
- Any other class counts only when it shows in **3 or more games against different opponents, in a batch of at
  least 30 games**. Fewer is an anecdote: record it, do not act on it.
- Never claim a pattern is fixed from live games. The fix is proven by SPRT; live games only show whether the
  pattern still appears.

## 5. Report template

```
# Game review: <batch id> (<first date> to <last date>)
Engine: Stone <version>, bench <nodes>.  Oracle: configured, <nodes> nodes per ply.
Games: <n> (<bots>/<humans>), time controls: <list>.
Score: +<w> =<d> -<l> (<pct>%, <elo> ±<err> Elo vs the pool; not a measure of any change)
By colour: White <score>, Black <score>.

## Bugs (act now)
| Game | Ply | FEN | What happened | Reproduced | Repro command |

## Flags
| Game | Ply | FEN | Played | Oracle best | Win% loss | Stone eval / Oracle eval | Depth / time | Class |

## Patterns (3+ games, different opponents)
- <class>: <description>, games <ids>. Hypothesis: <what would fix it>. Phase: <roadmap phase>.

## Anecdotes (fewer than 3 games)
- <one line each, with game IDs>

## Openings
| Colour | Line | Games | Score | Mean oracle eval at move 12 |

## Time and lag
Clock at moves 20/40/60: <...>. Lag median/p90/p99/max: <...> ms (Move Overhead <...>). Depth collapses: <n>.

## Conversions and draws
Won positions not won: <ids>. Saves: <ids>. Draws by type: <...>.

## EPD candidates
<FEN> bm <move>; id "lichess:<gameid> ply <n>"; c0 "<class>"; c1 "oracle <cp> at <nodes>";
```

## 6. Where findings go

- **Bugs** go to Chad with the FEN, the game ID, the ply and the replay command. The fix PR adds a Go test that
  reproduces the bug from that FEN. Bug tests are gates.
- **EPD candidates** go to Chad for the regression suite (roadmap P6). Keep a position only if all hold: it is
  Stone's real error, confirmed by the 10M-node recheck; the oracle's best move leads its second by at least
  100 cp (or `am` with the played move losing at least 100 cp more than every alternative); it is not in check
  with one legal reply; at most 2 per game. Tag it tactical (search class) or judgement (eval class). The suite's
  solve rate is information only: never a gate, never tuned against.
- **Patterns** go to Angela as a hypothesis: the pattern, the games, the proposed change, its roadmap phase, an
  Elo estimate labelled as an estimate, and the SPRT that would prove it.
- **Opening holes** go to Angela as a pattern; they become book or search work, never hand-patched moves.
- Lasting judgments (what held up, what didn't) go into Murphy's memory, with game IDs only.
````
