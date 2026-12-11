// Regression runs the regression position suite against a Stone binary.
//
// "regression -engine <stone binary> <suite.epd>" searches every entry at
// a fixed 5,000,000 nodes after "ucinewgame", and prints a tab-separated row
// per entry, with the depth the engine reached, and the "Suite:" summary
// line with the range and median of the depths. The committed suite is
// internal/regression/testdata/suite.epd. The solve rate is information only,
// so the exit status is 0 whatever it is; it is 1 only when the suite or the
// engine fails. Interrupting it stops the engine. Everything else is in
// internal/regression.
package main
