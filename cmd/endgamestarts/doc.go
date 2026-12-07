// Endgamestarts writes seeded, legal KRK or KQK starting positions, one FEN
// per line, for the conversion test in roadmap Phase 2.
//
// "endgamestarts -ending krk|kqk [-n 50] [-seed 1]" writes n starts from
// endgamestarts.Generate to stdout. Every line is a full six-field FEN with
// the halfmove clock at 0, so the clock never depends on how a reader fills in
// fields an EPD line leaves out. -n is 1 to endgamestarts.MaxStarts. A fixed
// default seed makes the output reproducible without arguments.
package main
