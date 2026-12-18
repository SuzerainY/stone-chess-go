// Package chess defines the values every other package builds on: squares,
// files, ranks, colours, pieces, bitboards, the directions a bitboard can be
// shifted in, moves, the attack tables of every piece, and SplitMix, the
// splitmix64 generator behind every table built from a fixed seed.
//
// NumberedSplitMix gives item n of a run its own stream, a pure function of
// the run's seed and n, so items can be made in any order and by any number
// of workers. Below maps one output onto 0 to n-1 by the high half of a
// 128-bit product, which is as even as a modulo and needs no division.
//
// Squares are numbered rank by rank from a1 = 0 to h8 = 63, so bit n of a
// Bitboard is square n, the file is the low three bits and the rank the next
// three. White is 0 and Black is 1, so tables indexed by colour have two
// entries and the other colour is c^1. A Piece packs its type above its colour
// bit, which makes the twelve pieces the dense range 0 to 11 for tables indexed
// by piece.
//
// Values are made only from the declared constants and the constructors. A
// value outside its declared range is never produced, so methods do not check
// for one.
//
// NoSquare (64), NoPieceType (6) and NoPiece (12) are sentinels one past the
// last real value. A table indexed by square or piece has an entry for its
// sentinel, usually zero or empty, so a lookup with a sentinel needs no guard.
// NoSquare prints as "-", and the piece sentinels print as ".". NoPiece packs
// NoPieceType above a zero colour bit, so its Type is NoPieceType and every
// accessor of every Piece returns a printable value. The colour bit of
// NoPiece has no meaning.
//
// Shift drops every bit that would leave the board. Nothing wraps from one
// edge of the board to the other, so a shifted bitboard needs no edge mask.
//
// Attack tables indexed by square have one entry for every value a Square can
// hold, not only the 64 squares, so a lookup needs no bounds check. The
// entries past h8 are empty, and only the first 64 are ever read, so the
// extra entries cost memory but not cache.
//
// Rook and bishop attacks use fancy magic bitboards: one shared table, with
// a slice per square sized to the subsets of its blocker mask. The magic
// factors are stored as data, because searching for them at startup costs
// about 180 ms on every engine start. A test reruns the search from a fixed
// splitmix64 seed and requires it to find exactly the stored factors. The
// table size is a power of two, and the lookup index is masked to it so the
// lookup needs no bounds check.
//
// Between gives the squares strictly between two squares on a shared rank,
// file or diagonal. Line gives the whole line through them, edge to edge,
// including both squares. Both are 0 for squares that share no line, and for
// a square paired with itself. They are 64 by 64 tables, indexed with the
// square masked to 6 bits so the lookup needs no bounds check. A lookup costs
// about 0.5 ns, against 2.5 ns to compute Between from magic attacks.
//
// A Move is 16 bits: the from square in bits 0-5, the to square in bits 6-11,
// the kind in bits 12-13 and, for a promotion, the promoted piece in bits
// 14-15, counted from the knight. The promoted piece is always a knight,
// bishop, rook or queen, and the promotion bits are zero for every other
// kind. A castling move is the king taking its own rook: from the king's
// square to the rook's, so every castle has a distinct encoding even when the
// king already stands on its destination, as it can in Chess960. String is
// the one UCI text of a move for every caller. It writes a castle as the
// king's destination, as standard UCI does (e1g1, e8c8): the g file when the
// rook is on the king's h side, the c file when it is on the a side.
package chess
