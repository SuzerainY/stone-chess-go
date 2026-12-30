// Package typeexamples draws the boards of the position types paper from a
// training set's positions in record order, reading the boards only, as the
// draw rules of the list's edition fix them before anything is drawn. It is
// a tool package: the engine never imports it.
//
// Every board has a seed of its own, made from a text that names its role
// and type, and a position's key is tagcorpus's key of that seed and the
// position's record index. A position qualifies for a member board when its
// type fires, for a second board when its type fires in the branch it
// needs, and for a near miss when Tagger.NearMiss holds. A game is a game
// number with its branches, and is represented by its qualifying position
// with the smallest key. A board's candidates are the Slots games whose
// representatives have the smallest keys, in key order, and a pool keeps
// only those. A key is computed first, and a position is proved, or its near
// miss evaluated, only when its key could still enter the pool; the tests
// check that this gives the draw evaluating every position gives.
//
// A board takes the candidate with the fewest instances, then the fewest
// other types, context aside, then the smallest key. An instance is a
// proof part of one side, pawn or knight; a proof with no such part is one
// instance. A candidate that fires once therefore wins whenever there is
// one, and a board whose choice has more than one instance is marked as a
// fallback. A rule that needs both sides, such as kings-uncastled, has two
// instances wherever it fires, so its boards are always marked.
//
// A second board shows a type in the branch its member board does not. Both
// branches are pooled under the second board's one seed, and Boards takes
// the one the member's choice is not in; a member in both branches is an
// error. Each branch is read from a proof part: for king-in-center whether
// the king is on its start square, for thin-shield whether it is on the c-
// or f-file, and for backward-pawn whether the pawn, the part's first
// squares, is on its relative 2nd rank.
//
// Boards replays every candidate's game from the start to its ply and
// requires the FEN the draw saw. WriteExamples writes the chosen boards in
// the website's format, a member's or second board's proof exactly as the
// position-types program prints it, and a near miss's relaxed proof reduced
// to its squares as its candidate field, left out where it marks none.
// WriteDraw writes every candidate of every board, and the games and
// positions that more than one chosen board shows.
package typeexamples
