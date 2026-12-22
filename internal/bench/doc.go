// Package bench runs the fixed benchmark whose node count fingerprints the
// engine's search.
//
// Run searches 49 positions, each with a label, to Depth 9 with one Searcher,
// on one thread, with no node or time limit, and sums the nodes. The set is
// our own (roadmap Phase 2): openings and middlegames of every common
// structure, tactics, promotions, mates and endings from pawn races to KBNK,
// all checked for legality and against Stockfish's perft at depths 1 and 2.
// One rook ending starts at halfmove clock 60, so the bench searches nodes
// at clocks past 40, where the search's fifty-move scale begins
// (search.FiftyMoveKnee), and a test fails if no position starts past it.
// About 4,800 nodes lie past it, up to clock 70: the ending's main search
// reaches 69, and quiescence goes further only through quiet evasions, since
// its other moves reset the clock. No node reaches 90, where the table and
// the pruning rules stop trusting the clock.
// An untimed search never reads the clock, so the count is the same on every
// run and every machine.
//
// Depth is at least 3 more than the deepest depth at which a pruning rule acts,
// now 6, for reverse futility pruning. Every rule then acts over its whole
// range at least two plies below the root, in more than one iteration, so the
// count, the profile and the speed figures see all of it. A test reads the
// rules' depths from Result.Prunings and fails when Depth is too small.
//
// Run takes the size of the transposition table in MB. The count is the
// fingerprint only at search.DefaultHashMB, the default of the UCI Hash
// option; another size can change it, and serves to measure speed with a
// table larger than the cache (CONTRIBUTING.md, section 4). One Searcher is
// reused, and its table is cleared before each position, so a search keeps
// nothing from the one before: the principal variation is reset when a search
// starts. A test checks that a fresh Searcher per position gives the same
// count, so a cleared table must search exactly like a new one. Histories,
// when they come, are cleared with the table.
//
// Result also sums each search's beta cutoffs (search.Cutoffs), second
// searches (search.Researches), reductions (search.Reductions), prunings
// (search.Prunings) and window widenings (search.Widenings) for the searchstats tool; String leaves them out, so the
// bench line is unchanged. They are deterministic like the nodes, and the
// fingerprint test checks that two runs and a fresh Searcher per position
// agree on them.
//
// Search changes alter the node count; refactors and speed-ups do not. Every
// commit on main records it in a "Bench:" line that CI checks, and OpenBench
// reads the same "<nodes> nodes <nps> nps" line, so TestString pins its format.
// A test pins the count itself, so a change that alters it must update the
// test and the Bench line together.
//
// BenchmarkRun is the workload of every PGO profile, so a profile weights code
// the way the bench does. record_profile in scripts/worktree-build.sh records
// its CPU profile, for "make pgo" and cmd/stone/default.pgo, and for each side
// the match scripts build with a fresh profile. A commit without it can't be
// profiled.
package bench
