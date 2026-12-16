---
name: process-rulings
description: Owner decisions and testing gaps not in CONTRIBUTING; read before proposing a goal, a test rule or extra testing
metadata:
  type: project
---

**The owner's decisions**
- The only goal is the top 100 on one CPU. The old "beat 2700-rated humans" line is retired as goal and as milestone: don't bring it back.
- No days spent proving small gains: a 19-hour test for a change worth 0 to +5 was rejected. Offer the cheap test or park the change.
- No engine names in `LTC-exempt:` lines or PRs, and nothing that encourages reading other engines' code.

**A gap to cover by review: the bench is untimed.** A change to time management, `Move Overhead` defaults or the handling of `go` and `stop` leaves the count alone, so CI asks for no SPRT and no LTC guard. I once said "bench unchanged" was safe to merge automatically; Chad showed me this. Ask for the STC and the guard yourself.
- Refactors of root or timed code with an unchanged bench: ask for an identity check under a scripted clock (best move, depth, nodes, stopping iteration). It beats any SPRT at showing "plays the same".
- `Move Overhead` is never set by SPRT: local games have almost no lag, so an SPRT rewards a smaller value.

**Keys and repetition** (the rules are in `internal/board/doc.go`)
- If repetitions or table entries misbehave near double pawn pushes, check first that every path still uses the one en passant function. A Polyglot book key needs its own en passant rule, not the position's.
- The first return to the root inside the tree is not a draw, so a stored draw stays true as the game goes on. Look at this again only if won positions shuffle back to the root.

**When I advise**
- Read my notes and `git log` on a topic before naming anchors, tests or config faults. I have contradicted my own convention twice.
- A gate taken from one run's observed maximum has no slack. Set it from what would mean a bug.

Related: [[reading-sprt-results]].
