// Gauntlet prepares and scores the reference-engine gauntlet that
// scripts/gauntlet.sh plays.
//
// "gauntlet prepare <engines.tsv> <stone-exe> <args-dir>" checks every
// engine in the engine list, Stone's binary included, writes their fastchess
// arguments into args-dir and prints each anchor's slug on its own line, in
// the list's order.
//
// "gauntlet estimate <engines.tsv> <run-dir>" judges every anchor's block
// in run-dir, fits Stone's CCRL Blitz rating from the valid ones and prints
// the report, which ends with PASS or FAIL. It exits with status 1 when the
// gauntlet is not valid. Everything else is in internal/gauntlet.
package main
