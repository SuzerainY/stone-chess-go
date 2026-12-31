// Package typecounts counts the position types of a training set's
// positions, reading the boards only, for section 4 of the position types
// paper. It is a tool package: the engine never imports it.
//
// Counts keeps, over every position it is given, how many positions hold
// each type and how many hold each pair of types. A pair's overlap is the
// positions holding both over the positions holding the rarer of the two,
// and its lift is how many times more often the pair holds than if the two
// types were independent. The pair table's cut-off was fixed in writing
// before anything was counted (Murphy, 2026-12-30): an overlap of at least
// one half and at least MinShared shared positions, leaving out pairs of
// one family where at most one type holds, since those never hold
// together. The cut-off is decided on the counts themselves, so no rounding
// moves a pair across it. Every pair, printed or not, is in the full table.
//
// Counts also keeps, for each row of positiontypes' steps table, how many
// positions the row's type holds with that one limit moved, and the steps
// file sets it beside the count at the published limit, which is the type's
// own count, so a step's change is read off one line. A row the paper does
// not count is written too, marked so, with its reason.
//
// Every file gives raw counts and the total beside each share, so that
// anyone can recompute the share or an interval of their own choosing. No
// interval is computed here, and nothing is sampled: every position given
// is counted.
package typecounts
