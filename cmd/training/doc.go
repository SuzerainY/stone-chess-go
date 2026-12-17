// Training makes the data that Stone's nets are trained on, one job per
// subcommand.
//
// "training book -out <dir> [-lines 500000] [-seed 1] [-margin 50]
// [-first-ply-nodes 200000] [-first-ply-window 30] [-workers n]" makes the
// opening book described in internal/training/openings and writes it to <dir>,
// which it creates if needed: the lines as UCI moves, the same lines as PGN,
// their final positions as EPD, and SHA256SUMS with the hash of each. After
// each round it logs how many drafts it has accepted and why it turned the
// others down. The same code, lines and recipe give the same files on every
// machine and with any number of workers.
//
// "training book-check [-workers n] <dir>" first compares the files in <dir>
// with SHA256SUMS. It then checks the book, writes its statistics to stdout
// and fails if the book breaks one of its rules.
//
// -workers defaults to the number of logical CPUs.
package main
