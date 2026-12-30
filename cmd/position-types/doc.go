// Command position-types names the position types of chess positions, as
// Stone's training tools name them, and with -proof gives the reason for
// each. The types, their rules and their versions are in
// docs/position-types.md.
//
//	position-types [-proof] [-json] < FENs, one a line
//	position-types -list
//	position-types -answers
//
// It reads FENs from standard input, one a line, and answers every line in
// order. The answers name the list's version and fingerprint: in text, on a
// first line of their own, "position types <version> <fingerprint>"; in
// JSON, in every answer.
//
// In text, an answer is the line as read, then one indented line a type, in
// the list's order. With -proof, each type's line goes on with its reason:
// each number the rule measured, with the limits it had to meet; for a
// number that compares the sides, each side's count, as in "points: white
// 31, black 32; difference 1 (at most 1)"; the squares that made it hold, by
// role, with the files that must be empty written as "c-file"; each attacker
// with the squares it attacks, as in "knight f5 attacks e3 g3"; the facts it
// checked; and checks as moves, as in "queen d5-d3". The phase and material
// types also give the scale their count uses. A rule that holds for several
// pieces or for both sides gives one part each, after its side, and parts are
// separated by " | ". With -json each answer is one line of JSON holding the
// same: the fen, the list, the fingerprint, and the types, each with its
// name, whether it is a context type and, with -proof, its proof. In JSON a
// number that compares the sides has "white" and "black", and "of" names the
// side whose count less the other's is its value; without "of" the value is
// the difference either way. An attacker has "piece" and "from", and a move
// has "piece", "from", "to" and, when it promotes, "promotion".
//
// The castling field is ignored, because no type reads it, so a Chess960
// FEN such as one with "HAha" is read too. A position whose side to move is
// in check is not covered by the list: its answer says so and names no type.
// A line that is not a FEN, a blank line included, is answered with the
// reason it could not be read, so there is always one answer a line, and
// the lines after it are still read; the program then exits with status 1.
// The reason quotes no copy of the line, which the answer already gives.
// With -list it writes the list as JSON: each type's bit, name, family and
// whether it is a context type, under the list's version and fingerprint.
// With -answers it writes answers.tsv: under a header naming the list's
// version and fingerprint, each position of the list's corpus as a complete
// FEN, whose castling, en passant and clock fields are filler, then a tab and
// its types. Each release publishes it, so that another implementation can be
// checked against it, and checks that every build writes it exactly.
//
// The reasons come from the same code that decides the types, which records
// what it measured as it decides, so -proof never changes an answer.
package main
