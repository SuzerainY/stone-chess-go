// Package positiontypes names the types of a chess position, reading only the
// board: the pieces and the side to move. It is a tool package: the engine
// never imports it, and nothing that makes or selects training data reads it.
// It imports only internal/board and internal/chess, so a program that names
// types carries no evaluation or search.
// Each tag's definition is in docs/position-types.md, and the code follows
// those words.
//
// A Tag is a bit in a Set, and Tagger.Of sets every tag that holds. The
// definitions table gives each tag its name, its family and one small
// predicate over features, which Of computes once a position. A Tagger is
// reused across positions so that Of allocates nothing: the predicates are
// called through the table, which would otherwise move features to the heap
// on every call.
//
// Every predicate decides through an evidence recorder: each number it
// compares goes through within, atLeast, atMost or exactly with the limits it
// must meet, or through lessOther or apart when it compares the two sides'
// counts, so that both counts are kept; each set of squares that matters goes
// through mark, each attacker through attack, and each yes or no through
// holds. In Of the recorder is off and only the answer is kept.
// Prove turns it on and keeps, for each type that holds, what was recorded:
// a shared part, then a part for each side or each piece that made the type
// hold, with the parts of a side or piece that failed dropped. A reason
// therefore never comes from a second copy of a rule, and Prove's types are
// always Of's. So that every instance is recorded, eitherSide and bothSides
// evaluate both sides, and a rule over pieces looks at every piece rather
// than stopping at the first that holds.
//
// NearMiss finds the boards the paper shows as near misses. Where Of does
// not tag a type, it evaluates the type's own predicate again with one
// clause relaxed by one step, from the relaxations table: a measure's lower
// limit lowered or its upper limit raised, or, for king-in-center, the facts
// that no corner holds an own rook taken as holding. Only the comparison is
// relaxed; the recorder keeps the rule's limits, so the proof shows the
// value just outside them. A type with no entry is relaxed by nothing, so it
// has no near miss. A safe-checks near miss also needs exactly three
// checking moves, so that one check lands on an attacked square; countMoves
// counts checks beside safe checks for it, which changes no answer. Of and
// Prove run with the zero relaxation, which relaxes nothing. A relaxation
// names its clauses as a mask over measures, and lessOther and apart are
// relaxed like within.
//
// Stepped gives Of's set and, for each row of the steps table, whether the
// row's type holds with one end of one clause moved by a signed number of
// units: positive loosens the limit, negative tightens it. Section 4 of the
// paper counts how each share moves with its limits. Opposite-majorities'
// step moves both wings, because the rule states one number for the two. An
// edge between two neighbors of phase or men is two rows, one a neighbor, so
// both move together. Each row keeps the rule's words, the limit now and
// after the step, and whether the stepped rule still describes the same
// type and why, so the program that counts prints them. Steps the paper strikes are not in the table. Stepped
// reads the features once, evaluates every row with the recorder off, and
// leaves nothing relaxed, so Of's answers do not change.
//
// Answer reads one FEN for the position-types program: it ignores the
// castling field, which no type reads, so that Chess960 FENs are read too,
// and marks a position whose side to move is in check as not covered. Its
// error is the reason the FEN could not be read, without the copy of the
// line that ParseFEN quotes, since that copy has no castling field.
// AnswerLines answers every line of its input in order, as text or as JSON,
// one answer a line, blank lines included, and counts the lines that are not
// FENs without stopping at them. WriteCorpusAnswers writes answers.tsv, the
// types of every corpus position; testdata/answers.tsv.sha256 pins its hash,
// which a new list version updates, and the release checks each build's
// output against the same pin.
//
// Families make the rules testable. Phase, men and material are exhaustive:
// exactly one tag of each holds. The imbalances and the ending types are
// exclusive: at most one of each holds, and Excludes tells whether two tags
// are of one such family and so never hold together. Phase, men, material
// and queens-off are context, and Set.Specific drops them.
//
// Every tag is color-blind: a position and its color flip, with the side to
// move flipped too, have the same Set. No tag reads castling rights, the en
// passant square, the clocks or the history, so the legal moves that
// few-moves and safe-checks count leave out castling and en passant
// captures: they are the moves of the same board with that state cleared.
// A position is tagged only when its side to move is not in check.
//
// One tag has the rule of a startkinds predicate: kings-opposite-wings is
// OppositeWings, written here again so that this package needs no
// evaluation, and startkinds' tests pin that the two agree. locked-center
// and thin-shield have rules of their own and are not LockedCentre and
// ThinShield, which mark the Locked and Attacking starts and keep older
// rules. Neither locked rule contains the other, and ThinShield holds
// wherever thin-shield does, as startkinds' tests check. The imbalance tags
// share their patterns with netdata's recipes where both define one, and a
// netdata test pins that they agree; imb-exchange is wider than netdata's
// exchange-for-a-pawn and imb-piece-for-pawns is new. Neither startkinds nor
// netdata reads this package outside its tests.
//
// Version names the list, as MAJOR.MINOR.PATCH, and Fingerprint hashes what
// the tags say over a fixed corpus in two parts. The first is 100,000
// positions, not in check, of a walk from the start position that plays a
// move drawn from the sorted legal moves, so that a change to move
// generation's order changes nothing, and starts again after 400 plies or
// when no move is left: long enough for random play to reach every phase
// band. The second is corpus.txt.gz, embedded, one line a position with only
// its pieces and side to move: a real sample of a training set, then for
// each tag drawn its members and non-members, as internal/training/tagcorpus
// draws them. It is only ever appended to, so every released version can
// still be hashed over the lines it had. Each tag's fingerprint is the
// SHA-256 of its name, its bit, the corpus length and its yes-or-no column
// over the corpus; the list's is the SHA-256 of those in bit order. Tests pin
// the list's fingerprint and each tag's count on the walk, so a change to any
// tag's answers there fails until Version and the pins move with it.
//
// From 1.0.0, testdata/versions.txt holds an entry for each released
// version: the corpus length, the SHA-256 of those lines as the unzipped
// file holds them, the games they were drawn from, and each tag's bit, name,
// fingerprint and member count over the walk and those lines, and whether it
// is context. Its tests require the last entry to be Version and to match the
// table and the corpus now, the corpus to hold no line past it, every
// released bit to keep its name, Version to be exactly the bump the change
// demands, and every tag to have at least 50 members, or all the training
// set held, and 50 non-members. A tag moving into or out of the context set
// is MAJOR, because it changes what an untagged position is, though no
// fingerprint moves.
package positiontypes
