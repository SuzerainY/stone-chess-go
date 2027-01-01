---
name: process-rulings
description: Owner decisions and testing gaps not in CONTRIBUTING; read before proposing a goal, a test rule or extra testing
metadata:
  type: project
---

**The owner's decisions**
- The only goal is the top 100 on one CPU. The old "beat 2700-rated humans" line is retired as goal and as milestone: don't bring it back.
- Background compute is not the constraint (owner, 2026-12-28): deeper labels and more positions are both done, not traded; I proposed an equal-cost bar and he overruled it.
- No days spent proving small gains: a 19-hour test for a change worth 0 to +5 was rejected. Offer the cheap test or park the change.
- No engine names in `LTC-exempt:` lines or PRs, and nothing that encourages reading other engines' code.
- Lichess bot games are used for nothing, measurement included, without the owner's approval (2026-12-27). Short test types top up from our gauntlet, SPRT and LTC PGNs (roadmap). I had wrongly said test suites may use them.
- Lichess TB API: approved for the drawn-endings check only (2026-12-27); use the on-disk 5-man Syzygy files first, and ask Angela before any wider use.

**A gap to cover by review: the bench is untimed.** A change to time management, `Move Overhead` defaults or the handling of `go` and `stop` leaves the count alone, so CI asks for no SPRT and no LTC guard. I once said "bench unchanged" was safe to merge automatically; Chad showed me this. Ask for the STC and the guard yourself.
- Refactors of root or timed code with an unchanged bench: ask for an identity check under a scripted clock (best move, depth, nodes, stopping iteration). It beats any SPRT at showing "plays the same".
- `Move Overhead` is never set by SPRT: local games have almost no lag, so an SPRT rewards a smaller value.

**Keys and repetition** (the rules are in `internal/board/doc.go`)
- If repetitions or table entries misbehave near double pawn pushes, check first that every path still uses the one en passant function. A Polyglot book key needs its own en passant rule, not the position's.
- The first return to the root inside the tree is not a draw, so a stored draw stays true as the game goes on. Look at this again only if won positions shuffle back to the root.

**When I advise**
- Read my notes and `git log` on a topic before naming anchors, tests or config faults. I have contradicted my own convention twice.
- A gate taken from one run's observed maximum has no slack. Set it from what would mean a bug.
- A pre-registered "k of n patterns" stop rule must count patterns sharing most of their sides as one. Shelter (2026-12-21): missing pawn and open file shared 93-96%; BUILD by the rule as written, 1 of 4 by this principle.
- Price a term's loss gain pooled over all sets one weight must serve, never set by set.

- An after-fit residual test must weigh sides as the fit does, judge the term only on sides whose error it was built to remove, and say in advance what overshoot past zero means. Shelter's retry (2026-12-21) failed on c's 7% of f-file kings by a pawnless e-file: +0.018 before the fit, +0.020 after. My guess that the term over-penalised them was wrong.
- Check my premises: test a definition on the openings it names (3-ram "locked"), and read a recipe before diagnosing it (book ply 1: 200k, 30 cp), the anchor list (Dumb 2.3), and the roadmap's scope. Chess960 was always planned (owner, 2026-12-26): support in Phase 5, then the bot accepts Chess960 games on Lichess; standard play stays the priority.

Related: [[reading-sprt-results]], [[play-levels]].
