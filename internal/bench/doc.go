// Package bench runs the fixed benchmark whose node count fingerprints the
// engine's search.
//
// Run searches 48 positions, each with a label, to Depth 5 with one Searcher,
// on one thread, with no node or time limit, and sums the nodes. The set is
// our own (roadmap Phase 2): openings and middlegames of every common
// structure, tactics, promotions, mates and endings from pawn races to KBNK,
// all checked for legality and against Stockfish's perft at depths 1 and 2.
// An untimed search never reads the clock, so the count is the same on every
// run and every machine. One Searcher is reused, because a search keeps
// nothing from the one before: the principal variation is reset when a search
// starts and there is no table yet. A test checks that a fresh Searcher per
// position gives the same count. From Phase 4, the transposition table and
// histories must be cleared per position for this to hold.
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
