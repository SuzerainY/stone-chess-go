// Gauntlet prepares the reference-engine gauntlet that scripts/gauntlet.sh
// plays.
//
// "gauntlet prepare <engines.tsv> <stone-exe> <args-dir>" checks every
// engine in the engine list, Stone's binary included, writes their fastchess
// arguments into args-dir and prints each anchor's slug on its own line, in
// the list's order. Everything else is in internal/gauntlet.
package main
