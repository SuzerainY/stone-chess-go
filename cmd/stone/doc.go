// Stone is a UCI chess engine.
//
// Without arguments it speaks UCI on stdin and stdout. With arguments it runs
// them as a single UCI command and exits, so "stone bench" runs the benchmark.
//
// default.pgo in this directory is the CPU profile that go build uses for
// profile-guided optimisation of every stone build. "make pgo" regenerates it
// from the bench (internal/bench) and cleans it with cmd/pgoclean, so it names
// no directory of the machine that recorded it.
package main
