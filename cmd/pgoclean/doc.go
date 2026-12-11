// Pgoclean writes a copy of a CPU profile without the directories of its
// absolute paths, for the PGO profile that "make pgo" commits.
//
// "pgoclean <in.pprof> <out.pgo>" reads the profile in, cleans it with
// pgoclean.Clean and writes it to out, replacing any file there. It writes
// nothing if the input doesn't parse.
package main
