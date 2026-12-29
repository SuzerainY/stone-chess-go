// Package positiontags names the types of a chess position, reading only the
// board: the pieces and the side to move. It is a tool package: the engine
// never imports it, and nothing that makes or selects training data reads it.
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
// One tag is exactly a startkinds predicate: kings-opposite-wings is
// OppositeWings. locked-center and thin-shield have rules of their own and
// are not LockedCentre and ThinShield, which mark the Locked and Attacking
// starts and keep older rules. Neither locked rule holds wherever the other
// does, and ThinShield holds wherever thin-shield does. The imbalance tags
// share their patterns with netdata's recipes where both define one, and a
// netdata test pins that they agree; imb-exchange is wider than netdata's
// exchange-for-a-pawn and imb-piece-for-pawns is new. Neither startkinds nor
// netdata changes for this package.
//
// Version names the list, as MAJOR.MINOR.PATCH, and Fingerprint hashes what
// the tags say over a fixed corpus: 100,000 positions, not in check, of a
// walk from the start position that plays a move drawn from the sorted legal
// moves, so that a change to move generation's order changes nothing, and
// starts again after 400 plies or when no move is left: long enough for
// random play to reach every phase band. Each tag's fingerprint is the
// SHA-256 of its name, its bit, the corpus length and its yes-or-no column
// over the corpus; the list's is the SHA-256 of those in bit order. Tests pin
// the list's fingerprint and each tag's count on the walk, so a change to any
// tag's answers there, including one made through a startkinds predicate,
// fails until Version and the pins move with it.
package positiontags
